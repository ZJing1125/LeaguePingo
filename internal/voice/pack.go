package voice

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"time"
)

type audioPack struct {
	dir  string
	play func(context.Context, []byte, time.Duration) (started bool, err error)
}

// A local pack never supplies text, file paths, commands or a network URL.
// Only exact, digest-matched PCM clips can enter the native player.
func (p audioPack) clip(style, key string, volume int) ([]byte, time.Duration) {
	root, err := os.OpenRoot(p.dir)
	if err != nil {
		return nil, 0
	}
	defer root.Close()
	read := func(name string, limit int64) []byte {
		file, err := root.Open(name)
		if err != nil {
			return nil
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
			return nil
		}
		data, err := io.ReadAll(io.LimitReader(file, limit+1))
		if err != nil || int64(len(data)) > limit {
			return nil
		}
		return data
	}
	var m struct {
		Version int
		Locale  string
		Clips   map[string]map[string]string
	}
	if json.Unmarshal(read("manifest.json", 64<<10), &m) != nil || m.Version != 1 || m.Locale != "zh-CN" {
		return nil, 0
	}
	digest := m.Clips[style][key]
	if len(digest) != 64 {
		return nil, 0
	}
	b := read(filepath.Join(style, key+".wav"), 44+4*48000)
	sum := sha256.Sum256(b)
	if len(b) <= 44 || len(b)%2 != 0 || hex.EncodeToString(sum[:]) != digest {
		return nil, 0
	}
	le := binary.LittleEndian
	if string(b[:4]) != "RIFF" || int(le.Uint32(b[4:])) != len(b)-8 || string(b[8:16]) != "WAVEfmt " ||
		le.Uint32(b[16:]) != 16 || le.Uint16(b[20:]) != 1 || le.Uint16(b[22:]) != 1 ||
		le.Uint32(b[24:]) != 24000 || le.Uint32(b[28:]) != 48000 || le.Uint16(b[32:]) != 2 ||
		le.Uint16(b[34:]) != 16 || string(b[36:40]) != "data" || int(le.Uint32(b[40:])) != len(b)-44 {
		return nil, 0
	}
	for i := 44; i < len(b); i += 2 {
		le.PutUint16(b[i:], uint16(int(int16(le.Uint16(b[i:])))*volume/100))
	}
	return b, time.Duration(len(b)-44) * time.Second / 48000
}
