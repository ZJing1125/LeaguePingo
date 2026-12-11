package main

import (
	"strings"
	"testing"
)

func TestOnlyExplicitActionsWithoutAlternatePaths(t *testing.T) {
	hash := strings.Repeat("a", 64)
	if value, err := arguments([]string{"apply", "--source-sha256", hash}); err != nil || value != hash {
		t.Fatal("explicit apply rejected", err)
	}
	if _, err := arguments([]string{"apply", "--source-sha256", strings.Repeat("A", 64)}); err == nil {
		t.Fatal("noncanonical digest accepted")
	}

	if value, err := arguments([]string{"inspect"}); err != nil || value != "" {
		t.Fatal(err)
	}
	for _, args := range [][]string{nil, {"apply"}, {"inspect", "--root", "other"}, {"apply", "--force", "yes"}, {"apply", "--source-sha256", "bad"}} {
		if _, err := arguments(args); err == nil {
			t.Fatal("unsafe invocation accepted")
		}
	}
}
