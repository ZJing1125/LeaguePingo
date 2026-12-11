package main

import "testing"

func TestOnlyExplicitActionsWithoutAlternatePaths(t *testing.T) {
	if value, err := arguments([]string{"inspect"}); err != nil || value != "" {
		t.Fatal(err)
	}
	for _, args := range [][]string{nil, {"apply"}, {"inspect", "--root", "other"}, {"apply", "--force", "yes"}, {"apply", "--source-sha256", "bad"}} {
		if _, err := arguments(args); err == nil {
			t.Fatal("unsafe invocation accepted")
		}
	}
}
