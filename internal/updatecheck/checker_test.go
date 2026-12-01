package updatecheck

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestSemanticVersionComparison(t *testing.T) {
	for _, tc := range []struct {
		candidate, current string
		newer              bool
	}{
		{"0.2.1", "0.2.0", true},
		{"0.2.0", "0.2.0-dev", true},
		{"0.2.0-beta.2", "0.2.0-beta.1", true},
		{"0.2.0-beta.1", "0.2.0", false},
		{"0.1.9", "0.2.0-dev", false},
		{"0.2.0-beta.01", "0.2.0-beta.1", false},
		{"invalid", "0.1.0", false},
	} {
		if got := newer(tc.candidate, tc.current); got != tc.newer {
			t.Fatalf("newer(%q, %q)=%v", tc.candidate, tc.current, got)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}
}
