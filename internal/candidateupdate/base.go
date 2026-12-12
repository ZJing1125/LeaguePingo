package candidateupdate

import (
	"bytes"
	"context"
	"io"
	"os"
)

type verifiedBase struct {
	file   *os.File
	blocks blockFile
}

func openBase(ctx context.Context, base *Base) *verifiedBase {
	if base == nil {
		return nil
	}
	file, err := plainFile(base.ArtifactPath)
	if err != nil {
		return nil
	}
	success := false
	defer func() {
		if !success {
			file.Close()
		}
	}()
	if verifyReader(ctx, file, base.Manifest.Artifact) != nil {
		return nil
	}
	mapFile, err := plainFile(base.MapPath)
	if err != nil {
		return nil
	}
	defer mapFile.Close()
	raw, err := io.ReadAll(io.LimitReader(mapFile, MaxMapBytes+1))
	if err != nil || int64(len(raw)) > MaxMapBytes || verifyReader(ctx, bytes.NewReader(raw), base.Manifest.Blockmap) != nil {
		return nil
	}
	blocks, err := parseMap(raw, base.Manifest.Artifact.Bytes)
	if err != nil {
		return nil
	}
	success = true
	return &verifiedBase{file, blocks}
}
