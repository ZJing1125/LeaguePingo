package source

import (
	"context"
	"os"
	"testing"
)

func TestComputeQuantileStats(t *testing.T) {
	if computeQuantileStats(nil) != nil {
		t.Fatal("empty slice should return nil")
	}
	stats := computeQuantileStats([]float64{30, 40, 50, 60, 70, 80, 90})
	if stats["n"] != 7 || stats["min"] != 30 || stats["p50"] != 60 || stats["max"] != 90 || stats["mean"] != 60 {
		t.Fatalf("unexpected quantile stats: %+v", stats)
	}
}

func TestLiveHorseScoreQuantiles(t *testing.T) {
	if os.Getenv("LEAGUEPINGO_LIVE_SCORE_SAMPLE") != "1" {
		t.Skip("opt in with LEAGUEPINGO_LIVE_SCORE_SAMPLE=1 on an idle logged-in CN client")
	}
	raw, err := SampleHorseScoreQuantiles(context.Background(), 60)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("HORSE_SCORE_QUANTILES %s", string(raw))
}
