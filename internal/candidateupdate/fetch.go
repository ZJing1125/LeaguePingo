package candidateupdate

import (
	"bytes"
	"context"
	"errors"
	"io"
	"time"
)

func (d *Downloader) Fetch(ctx context.Context, p Plan, outputParent string) (Result, error) {
	if err := validatePlan(p); err != nil {
		return Result{}, err
	}
	if len(d.bases) == 0 || d.client == nil {
		return Result{}, ErrSource
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	staged, err := newStage(outputParent, p.Target)
	if err != nil {
		return Result{}, err
	}
	defer staged.close()
	base := openBase(ctx, p.Base)
	if base != nil {
		defer base.file.Close()
	}
	b := &budget{remaining: 2*p.Target.Artifact.Bytes + 2*p.Target.Blockmap.Bytes + 2}
	var result Result
	for _, origin := range d.bases {
		if err := staged.reset(); err != nil {
			return Result{}, err
		}
		result, err = d.fetchFrom(ctx, origin, p.Target, base, b, staged)
		if err == nil {
			break
		}
		if !errors.Is(err, ErrNetwork) {
			return Result{}, err
		}
	}
	if err != nil {
		return Result{}, err
	}
	if _, err := staged.file.Seek(0, io.SeekStart); err != nil {
		return Result{}, ErrStage
	}
	if err := verifyReader(ctx, staged.file, p.Target.Artifact); err != nil {
		return Result{}, err
	}
	result.Requests = b.requests
	result.TransferredBytes = b.read
	result.File = staged.finalPath()
	if err := staged.publish(result); err != nil {
		return Result{}, err
	}
	return result, nil
}
func (d *Downloader) fetchFrom(ctx context.Context, origin string, m Manifest, base *verifiedBase, b *budget, s *stage) (Result, error) {
	result := Result{Commit: m.Commit, Mode: "full"}
	prefix := origin + m.Commit + "/"
	var compressed bytes.Buffer
	if err := d.transfer(ctx, prefix+MapName, m.Blockmap, nil, b, &compressed); err != nil {
		return result, err
	}
	if err := verifyReader(ctx, bytes.NewReader(compressed.Bytes()), m.Blockmap); err != nil {
		return result, err
	}
	next, err := parseMap(compressed.Bytes(), m.Artifact.Bytes)
	if err != nil {
		return result, err
	}
	if base != nil && !b.fullFallback {
		ops, reused := operations(base.blocks, next)
		requests := 0
		for _, op := range ops {
			if !op.Copy {
				requests++
			}
		}
		if reused > 0 && requests+b.requests < maxRequests {
			result.Mode = "differential"
			result.ReusedBytes = reused
			err = d.reconstruct(ctx, prefix+ArtifactName, m.Artifact, base, ops, b, s)
			if err == nil {
				return result, nil
			}
			if !errors.Is(err, ErrRangeUnsupported) {
				return result, err
			}
			b.fullFallback = true
			if s.reset() != nil {
				return result, ErrStage
			}
			result.Mode = "full-range-fallback"
			result.ReusedBytes = 0
		}
	}
	err = d.transfer(ctx, prefix+ArtifactName, m.Artifact, nil, b, s)
	return result, err
}
func (d *Downloader) reconstruct(ctx context.Context, raw string, a Artifact, base *verifiedBase, ops []operation, b *budget, out io.Writer) error {
	for _, op := range ops {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if op.Copy {
			read := contextReader{ctx, io.NewSectionReader(base.file, op.From, op.Bytes)}
			if count, err := io.CopyBuffer(out, read, make([]byte, 65536)); err != nil || count != op.Bytes {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				if errors.Is(err, ErrStage) {
					return ErrStage
				}
				return ErrIntegrity
			}
		} else {
			if err := d.transfer(ctx, raw, a, &op, b, out); err != nil {
				return err
			}
		}
	}
	return nil
}
