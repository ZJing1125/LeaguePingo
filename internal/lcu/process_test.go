package lcu

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"leaguepingo/internal/processstats"
)

func TestClientProcessPinsOnlyVerifiedClientMetadata(t *testing.T) {
	for _, tc := range []struct {
		name string
		born uint64
		err  error
		ok   bool
	}{
		{"LeagueClient.exe", 100, nil, true}, {"leagueclientux.EXE", 101, nil, true}, {"other.exe", 100, nil, false}, {"LeagueClient.exe", 0, nil, false}, {"LeagueClient.exe", 100, errors.New("denied"), false},
	} {
		p := pinClientProcess(42, func(pid uint32) (processstats.Identity, error) {
			if pid != 42 {
				t.Fatal("wrong process")
			}
			return processstats.Identity{Created: tc.born, Name: tc.name}, tc.err
		})
		if (p.pid == 42 && p.created == tc.born) != tc.ok {
			t.Fatal("unverified process selected")
		}
	}
	if p := pinClientProcess(0, func(uint32) (processstats.Identity, error) {
		t.Fatal("probed missing PID")
		return processstats.Identity{}, nil
	}); p.pid != 0 {
		t.Fatal("missing target")
	}
}

func TestLockfileProcessMetadataStaysPrivate(t *testing.T) {
	c, err := ParseLockfile("LeagueClient:321123:54321:synthetic:https")
	if err != nil || c.pid != 321123 {
		t.Fatal("lost lockfile process identity")
	}
	data, err := json.Marshal(c)
	if err != nil || strings.Contains(string(data), "321123") || strings.Contains(strings.ToLower(string(data)), "pid") {
		t.Fatal("process metadata became public")
	}
	for _, pid := range []string{"0", "-1", "4294967296", "invalid"} {
		if _, err := ParseLockfile("LeagueClient:" + pid + ":54321:synthetic:https"); err == nil {
			t.Fatal("invalid PID accepted")
		}
	}
	client := &Client{process: clientProcess{42, 100}}
	if p, b := client.NativeProcess(); p != 42 || b != 100 {
		t.Fatal("immutable process accessor")
	}
}
