package livegame

import "testing"

func TestSwiftplayScope(t *testing.T) {
	for _, tc := range []struct {
		queue, mapID int
		game, want   string
	}{
		{480, 11, "CLASSIC", "rift"}, {480, 11, "SWIFTPLAY", "rift"},
		{490, 11, "CLASSIC", "rift"}, {490, 11, "SWIFTPLAY", "other"},
		{480, 12, "SWIFTPLAY", "other"}, {480, 0, "SWIFTPLAY", "other"},
		{480, 11, "", "other"}, {480, 11, "ARAM", "other"},
		{420, 11, "CLASSIC", "rift"}, {440, 11, "CLASSIC", "rift"},
		{2400, 12, "ARAM", "hextech_aram"}, {2400, 11, "SWIFTPLAY", "other"},
	} {
		if got := mode(tc.mapID, tc.game, tc.queue); got != tc.want {
			t.Errorf("%+v got %q", tc, got)
		}
	}
}
