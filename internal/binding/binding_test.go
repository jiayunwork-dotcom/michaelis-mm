package binding

import (
	"math"
	"testing"
)

func TestSubstrateOccupancyAtKm(t *testing.T) {
	got := SubstrateOccupancy(0.1, 0.1)
	if math.Abs(got-0.5) > 1e-12 {
		t.Errorf("occupancy = %g, want 0.5", got)
	}
}

func TestHalfSaturationWithInhibitor(t *testing.T) {
	got := HalfSaturationWithInhibitor(0.1, 0.2, 0.05)
	want := 0.1 * (1 + 0.2/0.05)
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("half saturation = %g, want %g", got, want)
	}
}

func TestSaturationLiftPositive(t *testing.T) {
	if got := SaturationLift(0.5, 0.1); got != 0.4 {
		t.Errorf("lift = %g, want 0.4", got)
	}
}

func TestVmaxIndependentOfInhibitor(t *testing.T) {
	if !VmaxIndependentOfInhibitor(10, 10) {
		t.Errorf("Vmax values unexpectedly differ")
	}
}

func TestKmAppMonotonic(t *testing.T) {
	if !KmAppMonotonic(0.5, 0.1) {
		t.Errorf("Km_app should rise under inhibition")
	}
}

func TestInhibitorOccupancy(t *testing.T) {
	got := InhibitorOccupancy(0.2, 0.05)
	want := 0.2 / 0.25
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("occupancy = %g, want %g", got, want)
	}
}
