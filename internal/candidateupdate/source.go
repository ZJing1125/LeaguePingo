package candidateupdate

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type Downloader struct {
	bases  []string
	client *http.Client
}
type budget struct {
	remaining, read int64
	requests        int
	fullFallback    bool
}

var sourcePath = regexp.MustCompile(`^/(?:[A-Za-z0-9_.-]+/)*$`)

// New accepts only host-owned source configuration, never origins from a feed.
// There is intentionally no default/public Electron channel in this package.
func New(allowedBases []string) (*Downloader, error) {
	if len(allowedBases) == 0 || len(allowedBases) > 2 {
		return nil, ErrSource
	}
	d := &Downloader{}
	seen := map[string]bool{}
	for _, base := range allowedBases {
		u, err := url.Parse(base)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.Host != strings.ToLower(u.Host) || strings.HasSuffix(u.Hostname(), ".") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Opaque != "" || u.String() != base || strings.Contains(u.Path, "//") || u.Fragment != "" || u.RawPath != "" || !sourcePath.MatchString(u.Path) || seen[base] {
			return nil, ErrSource
		}
		for _, part := range strings.Split(u.Path, "/") {
			if part == "." || part == ".." {
				return nil, ErrSource
			}
		}
		seen[base] = true
		d.bases = append(d.bases, base)
	}
	transport := &http.Transport{Proxy: http.ProxyFromEnvironment, ForceAttemptHTTP2: true, MaxIdleConns: 4, IdleConnTimeout: 90 * time.Second, MaxConnsPerHost: 2}
	transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	transport.DialContext = (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	transport.TLSHandshakeTimeout = 10 * time.Second
	transport.ResponseHeaderTimeout = 10 * time.Second
	transport.MaxResponseHeaderBytes = 8192
	transport.DisableCompression = true
	transport.MaxIdleConnsPerHost = 2
	d.client = &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return ErrSource }}
	return d, nil
}
func (d *Downloader) Close() { d.client.CloseIdleConnections() }

type chargedReader struct {
	ctx    context.Context
	body   io.Reader
	budget *budget
}

func (r chargedReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	if r.budget.remaining <= 0 {
		return 0, ErrBudget
	}
	if int64(len(p)) > r.budget.remaining {
		p = p[:r.budget.remaining]
	}
	n, err := r.body.Read(p)
	r.budget.remaining -= int64(n)
	r.budget.read += int64(n)
	return n, err
}
func (d *Downloader) request(ctx context.Context, raw string, a Artifact, op *operation, b *budget) (*http.Response, error) {
	if b.requests >= maxRequests {
		return nil, ErrBudget
	}
	b.requests++
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, ErrSource
	}
	req.Header.Set("Accept-Encoding", "identity")
	expected := a.Bytes
	if op != nil {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", op.To, op.To+op.Bytes-1))
		expected = op.Bytes
	}
	response, err := d.client.Do(req)
	if err != nil {
		if response != nil {
			_ = response.Body.Close()
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if errors.Is(err, ErrSource) {
			return nil, ErrSource
		}
		return nil, ErrNetwork
	}
	reject := func(err error) (*http.Response, error) { _ = response.Body.Close(); return nil, err }
	if enc := response.Header.Get("Content-Encoding"); enc != "" && enc != "identity" {
		return reject(ErrResponse)
	}
	if response.StatusCode == http.StatusTooManyRequests {
		return reject(ErrRateLimited)
	}
	if response.StatusCode == http.StatusNotFound || response.StatusCode >= 500 {
		return reject(ErrNetwork)
	}
	if op != nil && response.StatusCode == http.StatusOK {
		if response.ContentLength != -1 && response.ContentLength != a.Bytes {
			return reject(ErrResponse)
		}
		return reject(ErrRangeUnsupported)
	}
	status := http.StatusOK
	if op != nil {
		status = http.StatusPartialContent
	}
	if response.StatusCode != status || response.ContentLength != -1 && response.ContentLength != expected {
		return reject(ErrResponse)
	}
	if op != nil && response.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", op.To, op.To+op.Bytes-1, a.Bytes) {
		return reject(ErrResponse)
	}
	if op == nil && response.Header.Get("Content-Range") != "" {
		return reject(ErrResponse)
	}
	return response, nil
}
func (d *Downloader) transfer(ctx context.Context, raw string, a Artifact, op *operation, b *budget, out io.Writer) error {
	response, err := d.request(ctx, raw, a, op, b)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	size := a.Bytes
	if op != nil {
		size = op.Bytes
	}
	count, err := io.CopyBuffer(out, io.LimitReader(chargedReader{ctx, response.Body, b}, size+1), make([]byte, 65536))
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(err, ErrStage) {
			return ErrStage
		}
		if errors.Is(err, ErrBudget) {
			return ErrBudget
		}
		return ErrNetwork
	}
	if count != size {
		return ErrResponse
	}
	return nil
}
