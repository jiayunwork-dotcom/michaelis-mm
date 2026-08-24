package compare

import (
	"testing"
)

func TestHalfSpeedInvariant(t *testing.T) {
	if !HalfSpeed(10, 0.1) {
		t.Errorf("S=Km should give Vmax/2")
	}
}

func TestZeroSubstrateInvariant(t *testing.T) {
	if !ZeroSubstrate(10, 0.1) {
		t.Errorf("S=0 should give zero rate")
	}
}

func TestVmaxDoublingInvariant(t *testing.T) {
	if !VmaxDoubling(10, 0.1, 0.5) {
		t.Errorf("doubling Vmax should double every rate")
	}
}

func TestKiInfinityInvariant(t *testing.T) {
	if !KiInfinity(10, 0.1, 0.5) {
		t.Errorf("infinite Ki should match uninhibited rate")
	}
}

func TestCompetitiveVmaxInvariant(t *testing.T) {
	if !CompetitiveVmax(10, 0.1, 0.5, 0.2, 0.05) {
		t.Errorf("competitive inhibition should lower rate but not Vmax")
	}
}

func TestLineweaverInterceptInvariant(t *testing.T) {
	if !LineweaverInterceptIndependent(10) {
		t.Errorf("double-reciprocal intercept should stay 1/Vmax")
	}
}

func TestSubstrateDoublingRaisesRate(t *testing.T) {
	if !SubstrateDoublingRaisesRate(10, 0.1, 0.5) {
		t.Errorf("doubling substrate should raise rate")
	}
}

func TestMatchScale(t *testing.T) {
	c := ScaleCase{InputMultiplier: 2, OutputMultiplier: 2}
	if !MatchScale(c, 2) {
		t.Errorf("Vmax scaling case should match")
	}
}
