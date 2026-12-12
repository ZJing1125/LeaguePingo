package releaseversion

import "testing"

func TestSharedReleaseOrdering(t *testing.T) {
	for _, pair := range [][2]string{{"0.2.0", "0.2.0-dev"}, {"0.2.0-dev.10", "0.2.0-dev.2"}, {"1.0.0", "0.99.99"}} {
		if !Newer(pair[0], pair[1]) || Newer(pair[1], pair[0]) {
			t.Fatal("release ordering changed")
		}
	}
	for _, raw := range []string{"", "1.2", "01.2.3", "1.2.3-01", "1.2.3-"} {
		if Valid(raw) {
			t.Fatal("invalid version accepted")
		}
	}
	if Newer("0.2.0+metadata", "0.2.0+other") {
		t.Fatal("metadata changed precedence")
	}
}
