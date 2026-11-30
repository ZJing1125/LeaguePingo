package postgame

import "testing"

// The post-game phases run inside the total session window: settlement
// grace + honor + return countdown + lobby wait + verification must fit
// the 90s total (15+15+3+30+5=68s), or the later phases are cut off by
// the lane's deadline.
func TestDefaultTimingsFitTotalWindow(t *testing.T) {
	d := defaults()
	sum := d.settlement + d.honor + d.returnDelay + d.lobbyWait + d.verify
	if sum > d.total {
		t.Fatalf("post-game phases sum = %v; exceeds total window %v", sum, d.total)
	}
}
