package updatecheck

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	maxBinaryBytes      = 256 << 20
	progressEmitEvery   = 150 * time.Millisecond
	downloadHeaderLimit = 30 * time.Second
)

func safeDownloadRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 5 || req.URL.Scheme != "https" {
		return errors.New("unsafe download redirect")
	}
	host := strings.ToLower(req.URL.Hostname())
	switch host {
	case cosDownloadHost, "github.com", "objects.githubusercontent.com",
		"release-assets.githubusercontent.com", "github-releases.githubusercontent.com":
		return nil
	default:
		return errors.New("download redirect host refused")
	}
}

func newDownloadClient(base *http.Client) *http.Client {
	if base != nil && base.Transport != nil {
		return &http.Client{Transport: base.Transport, CheckRedirect: safeDownloadRedirect}
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = downloadHeaderLimit
	return &http.Client{Transport: transport, CheckRedirect: safeDownloadRedirect}
}

func (c *Checker) selectInstallAsset(entry *releaseEntry) (name string, spec assetSpec, exePath string, isInstaller bool, ok bool) {
	if entry == nil {
		return "", assetSpec{}, "", false, false
	}
	if path, writable := canWriteExecutableDir(); writable {
		if s, found := entry.Files["leaguepingo.exe"]; found {
			return "leaguepingo.exe", s, path, false, true
		}
	}
	if s, found := entry.Files["leaguepingo-setup.exe"]; found {
		return "leaguepingo-setup.exe", s, "", true, true
	}
	if s, found := entry.Files["leaguepingo.exe"]; found {
		return "leaguepingo.exe", s, "", false, true
	}
	return "", assetSpec{}, "", false, false
}

// Install downloads the verified update binary, checks its exact byte length
// and SHA-256 digest, and launches the platform updater before invoking quit.
func (c *Checker) Install(ctx context.Context, quit func()) (State, error) {
	if !canSelfUpdate() {
		return c.failInstall("当前系统暂不支持应用内自动更新，请前往发布页下载"), errors.New("self-update unsupported on this platform")
	}
	entry, err := c.beginInstall()
	if err != nil {
		return c.Snapshot(), err
	}
	dlCtx, cancel := context.WithCancel(ctx)
	c.setCancel(cancel)
	defer func() {
		cancel()
		c.setCancel(nil)
	}()

	assetName, spec, exePath, isInstaller, ok := c.selectInstallAsset(entry)
	if !ok || spec.Size <= 0 || spec.Size > maxBinaryBytes {
		return c.failInstall("未找到可校验的更新包，请稍后重试"), errors.New("missing update asset")
	}
	stagedPath, err := stageFilePath(exePath, entry.Tag, assetName, isInstaller)
	if err != nil {
		return c.failInstall("无法创建更新临时文件"), err
	}
	if err := c.downloadWithFallback(dlCtx, stagedPath, spec); err != nil {
		_ = os.Remove(stagedPath)
		if errors.Is(err, context.Canceled) {
			return c.restoreAvailable(), context.Canceled
		}
		return c.failInstall(userInstallError(err)), err
	}
	c.updateState(func(s *State) { s.Status, s.Progress = "applying", 100 })
	if err := applyVerifiedFile(stagedPath, exePath, isInstaller, quit); err != nil {
		_ = os.Remove(stagedPath)
		return c.failInstall("启动更新替换失败，请稍后重试"), err
	}
	return c.Snapshot(), nil
}

func (c *Checker) beginInstall() (*releaseEntry, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.installing || c.checking {
		return nil, errors.New("update already in progress")
	}
	if c.latest == nil || c.state.Status != "available" && c.state.Status != "error" {
		return nil, errors.New("no available update")
	}
	c.installing = true
	c.state.Status = "downloading"
	c.state.DownloadedBytes = 0
	c.state.TotalBytes = c.state.AssetSize
	c.state.Progress = 0
	c.state.ErrorMessage = ""
	state := c.state
	entry := c.latest
	c.emit(state)
	return entry, nil
}

func (c *Checker) downloadWithFallback(ctx context.Context, dest string, spec assetSpec) error {
	urls := []string{spec.URL}
	if spec.FallbackURL != "" && spec.FallbackURL != spec.URL {
		urls = append(urls, spec.FallbackURL)
	}
	client := newDownloadClient(c.client)
	var lastErr error
	for _, rawURL := range urls {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !validateDownloadURL(rawURL) {
			lastErr = errors.New("untrusted download url")
			continue
		}
		if err := c.streamAndVerify(ctx, client, rawURL, dest, spec); err == nil {
			return nil
		} else {
			lastErr = err
			_ = os.Remove(dest)
			if errors.Is(err, context.Canceled) {
				return err
			}
		}
	}
	return lastErr
}

func (c *Checker) streamAndVerify(ctx context.Context, client *http.Client, rawURL, dest string, spec assetSpec) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "LeaguePingo-UpdateCheck/2")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download status %d", resp.StatusCode)
	}
	file, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o700)
	if err != nil {
		return err
	}
	hasher := sha256.New()
	written, copyErr := c.copyWithProgress(file, hasher, io.LimitReader(resp.Body, spec.Size+1), spec.Size)
	closeErr := file.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	c.updateState(func(s *State) { s.Status, s.Progress = "verifying", 100 })
	if written != spec.Size || hex.EncodeToString(hasher.Sum(nil)) != spec.SHA256 {
		return errChecksumMismatch
	}
	return nil
}

func (c *Checker) copyWithProgress(dst io.Writer, hasher io.Writer, src io.Reader, total int64) (int64, error) {
	buf := make([]byte, 64<<10)
	var written int64
	lastEmit := time.Time{}
	lastPct := -1
	for {
		n, rerr := src.Read(buf)
		if n > 0 {
			if _, werr := dst.Write(buf[:n]); werr != nil {
				return written, werr
			}
			_, _ = hasher.Write(buf[:n])
			written += int64(n)
			if written > total {
				return written, errChecksumMismatch
			}
			pct := int(written * 100 / total)
			now := c.now()
			if pct != lastPct && (pct == 100 || now.Sub(lastEmit) >= progressEmitEvery) {
				lastPct, lastEmit = pct, now
				c.updateState(func(s *State) {
					s.DownloadedBytes = written
					s.TotalBytes = total
					s.Progress = pct
				})
			}
		}
		if rerr == io.EOF {
			return written, nil
		}
		if rerr != nil {
			return written, rerr
		}
	}
}

func stageFilePath(exePath, tag, assetName string, isInstaller bool) (string, error) {
	if !isInstaller && exePath != "" {
		return exePath + ".new", nil
	}
	safeTag := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '.' || r == '-' {
			return r
		}
		return '_'
	}, tag)
	return filepath.Join(os.TempDir(), fmt.Sprintf("leaguepingo-%s-%s", safeTag, assetName)), nil
}

var errChecksumMismatch = errors.New("checksum mismatch")

func userInstallError(err error) string {
	if errors.Is(err, errChecksumMismatch) {
		return "安装包校验未通过，已自动丢弃"
	}
	return "下载更新失败，请检查网络后重试"
}
