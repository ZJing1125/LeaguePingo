package guides

import "testing"

// The whole fetch budget must leave room for more than one HTTP round
// trip (8s total, 5s per request), and a guide must stop being fresh
// (6h) long before it is dropped from the cache (7d).
func TestGuideBudgets(t *testing.T) {
	if defaultFetchTimeout <= opggHTTPTimeout {
		t.Fatalf("fetch timeout %v does not exceed single HTTP timeout %v", defaultFetchTimeout, opggHTTPTimeout)
	}
	if guideCacheFreshness >= guideCacheRetention {
		t.Fatalf("cache freshness %v is not shorter than retention %v", guideCacheFreshness, guideCacheRetention)
	}
}
