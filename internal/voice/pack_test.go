package voice

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"leaguepingo/internal/settings"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLocalClipFallback(t *testing.T) {
	dir := t.TempDir()
	b := make([]byte, 46)
	copy(b, "RIFF")
	copy(b[8:], "WAVEfmt ")
	copy(b[36:], "data")
	for pos, n := range map[int]uint32{4: 38, 16: 16, 20: 65537, 24: 24000, 28: 48000, 32: 1048578, 40: 2} {
		binary.LittleEndian.PutUint32(b[pos:], n)
	}
	if err := os.Mkdir(filepath.Join(dir, "ranked"), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name string, data []byte) {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("manifest.json", []byte(fmt.Sprintf(`{"version":1,"locale":"zh-CN","clips":{"ranked":{"ready":"%x"}}}`, sha256.Sum256(b))))
	write("ranked/ready.wav", b)
	fallback, clips := 0, 0
	s := New(t.Context(), settings.Default().Voice, func(context.Context, string, int) error { fallback++; return nil }, dir)
	started := true
	s.pack.play = func(context.Context, []byte, time.Duration) (bool, error) {
		clips++
		return started, errors.New("device")
	}
	play := func(style string) { s.play(playback{ctx: t.Context(), key: "ready", style: style, volume: 60}, "test") }
	play("ranked")
	if fallback != 0 || clips != 1 {
		t.Fatal("replayed after start")
	}
	started = false
	play("ranked")
	play("mayhem")
	b[45]++
	write("ranked/ready.wav", b)
	play("ranked")
	if fallback != 3 || clips != 2 {
		t.Fatal(fallback, clips)
	}
}
