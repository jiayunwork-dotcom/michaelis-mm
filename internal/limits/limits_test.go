package limits

import (
	"math"
	"testing"
)

func TestHighSubstrateRateApproachesVmax(t *testing.T) {
	got := HighSubstrateRate(10, 0.1, 1e6)
	if math.Abs(got-10) > 1e-6 {
		t.Errorf("rate = %g, want near 10", got)
	}
}

func TestZeroSubstrateRate(t *testing.T) {
	if got := RateAtZero(10); got != 0 {
		t.Errorf("rate = %g, want 0", got)
	}
}

func TestFractionOfMaximum(t *testing.T) {
	got := FractionOfMaximum(5, 10)
	if math.Abs(got-0.5) > 1e-12 {
		t.Errorf("fraction = %g, want 0.5", got)
	}
}

func TestSForPercentOfMax(t *testing.T) {
	got := SForPercentOfMax(0.1, 50)
	if math.Abs(got-0.1) > 1e-12 {
		t.Errorf("s = %g, want 0.1", got)
	}
}

func TestWithinBand(t *testing.T) {
	if !WithinBand(9.9, 10, 99) {
		t.Errorf("99%% of Vmax should be within band")
	}
}

func TestSaturatingThreshold(t *testing.T) {
	if got := SaturatingThreshold(); got != 9 {
		t.Errorf("threshold = %g, want 9", got)
	}
}
