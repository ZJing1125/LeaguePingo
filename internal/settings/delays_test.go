package settings

import "testing"

// The two validators moved here from readycheck/postgame (AR11); the accepted
// values are the UI options and must not drift without a UI change.
func TestValidDelayValues(t *testing.T) {
	for _, v := range []int{0, 1, 3, 5} {
		if !ValidAutoAcceptDelay(v) {
			t.Fatalf("ValidAutoAcceptDelay(%d) = false; want true", v)
		}
	}
	for _, v := range []int{-1, 2, 4, 6, 10, 20} {
		if ValidAutoAcceptDelay(v) {
			t.Fatalf("ValidAutoAcceptDelay(%d) = true; want false", v)
		}
	}
	for _, v := range []int{5, 10, 15, 20} {
		if !ValidAutoQueueDelay(v) {
			t.Fatalf("ValidAutoQueueDelay(%d) = false; want true", v)
		}
	}
	for _, v := range []int{0, 1, 3, 9, 11, 25, 30} {
		if ValidAutoQueueDelay(v) {
			t.Fatalf("ValidAutoQueueDelay(%d) = true; want false", v)
		}
	}
}
