package enzyme

import (
	"math"
	"testing"
)

func TestHalfSaturationAtKm(t *testing.T) {
	got := AtHalfSaturation(10, 0.1)
	if math.Abs(got-5) > 1e-12 {
		t.Errorf("v = %g, want 5", got)
	}
}

func TestZeroSubstrateZeroRate(t *testing.T) {
	got := Rate(10, 0.1, 0)
	if got != 0 {
		t.Errorf("v = %g, want 0", got)
	}
}

func TestHighSubstrateApproachesVmax(t *testing.T) {
	got := Rate(10, 0.1, 1e6)
	if math.Abs(got-10) > 1e-6 {
		t.Errorf("v = %g, want near 10", got)
	}
}

func TestVmaxDoublingDoublesRate(t *testing.T) {
	low := Rate(10, 0.1, 0.5)
	high := Rate(20, 0.1, 0.5)
	if math.Abs(high-2*low) > 1e-12 {
		t.Errorf("v = %g, want %g", high, 2*low)
	}
}

func TestSaturationFractionBoundary(t *testing.T) {
	if got := SaturationFraction(0.1, 0.1); math.Abs(got-0.5) > 1e-12 {
		t.Errorf("saturation = %g, want 0.5", got)
	}
}

func TestSubstrateForFractionInverts(t *testing.T) {
	s := SubstrateForFraction(0.5, 0.1)
	if math.Abs(s-0.1) > 1e-12 {
		t.Errorf("s = %g, want 0.1", s)
	}
}
