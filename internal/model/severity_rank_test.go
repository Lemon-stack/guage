package model

import "testing"

func TestSeverityRankBoundaries(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name     string
		severity Severity
		want     int
	}{
		{"info is the lowest valid rank", SevInfo, 0},
		{"warn", SevWarn, 1},
		{"high is the highest valid rank", SevHigh, 2},
		{"one below info", Severity(-1), -1},
		{"one above high", Severity(3), -1},
		{"far above high", Severity(1 << 30), -1},
		{"far below info", Severity(-1 << 30), -1},
	} {
		if got := tt.severity.rank(); got != tt.want {
			t.Errorf("%s: Severity(%d).rank() = %d, want %d", tt.name, int(tt.severity), got, tt.want)
		}
	}
}

func TestSeverityRankOrdering(t *testing.T) {
	t.Parallel()

	ordered := []Severity{Severity(3), SevInfo, SevWarn, SevHigh}
	for i := 1; i < len(ordered); i++ {
		lo, hi := ordered[i-1], ordered[i]
		if lo.rank() >= hi.rank() {
			t.Errorf("Severity(%d).rank() = %d, want below Severity(%d).rank() = %d",
				int(lo), lo.rank(), int(hi), hi.rank())
		}
	}
}
