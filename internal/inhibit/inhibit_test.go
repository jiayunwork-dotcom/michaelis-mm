package inhibit

import (
	"math"
	"testing"

	"michaelis-mm/internal/enzyme"
)

func TestKmAppRaisesHalfSaturation(t *testing.T) {
	got := KmApp(0.1, 0.2, 0.05)
	want := 0.1 * (1 + 0.2/0.05)
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("Km_app = %g, want %g", got, want)
	}
}

func TestCompetitiveKeepsVmax(t *testing.T) {
	got := VmaxApp(10)
	if got != 10 {
		t.Errorf("Vmax_app = %g, want 10", got)
	}
}

func TestKiInfinityNoInhibition(t *testing.T) {
	plain := enzyme.Rate(10, 0.1, 0.5)
	inhibited := Rate(10, 0.1, 0.5, 5, 1e12)
	if math.Abs(inhibited-plain) > 1e-9 {
		t.Errorf("inhibited = %g, want %g", inhibited, plain)
	}
}

func TestInhibitorLowersRateAtFiniteSubstrate(t *testing.T) {
	plain := enzyme.Rate(10, 0.1, 0.5)
	inhibited := Rate(10, 0.1, 0.5, 0.2, 0.05)
	if inhibited >= plain {
		t.Errorf("inhibited = %g, want below %g", inhibited, plain)
	}
}

func TestAlphaFormMatchesIKForm(t *testing.T) {
	if !CompetitiveConsistency(10, 0.1, 0.5, 0.2, 0.05) {
		t.Errorf("alpha form and I/Ki form disagree")
	}
}

func TestInhibitionFactorBoundary(t *testing.T) {
	if got := InhibitionFactor(0, 0.05); got != 1 {
		t.Errorf("factor = %g, want 1", got)
	}
}
