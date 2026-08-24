package lineweaver

import (
	"math"
	"testing"

	"michaelis-mm/internal/inhibit"
)

func TestInterceptIndependentOfInhibitor(t *testing.T) {
	plain := Intercept(10)
	inhibited := Intercept(10)
	if plain != inhibited {
		t.Errorf("intercepts differ: %g vs %g", plain, inhibited)
	}
}

func TestSlopeRisesWithInhibitor(t *testing.T) {
	plain := Slope(0.1, 10)
	inhibited := Slope(inhibit.KmApp(0.1, 0.2, 0.05), 10)
	if inhibited <= plain {
		t.Errorf("slope = %g, want above %g", inhibited, plain)
	}
}

func TestXInterceptUsesKmApp(t *testing.T) {
	got := XIntercept(0.2)
	if math.Abs(got+5) > 1e-12 {
		t.Errorf("x-intercept = %g, want -5", got)
	}
}

func TestPointLiesOnLine(t *testing.T) {
	x, y := Point(0.5, 0.2, 10)
	expected := YFromLine(x, 0.2, 10)
	if math.Abs(y-expected) > 1e-12 {
		t.Errorf("y = %g, want %g", y, expected)
	}
}

func TestVmaxFromInterceptInverts(t *testing.T) {
	got := VmaxFromIntercept(Intercept(10))
	if math.Abs(got-10) > 1e-12 {
		t.Errorf("vmax = %g, want 10", got)
	}
}

func TestKmAppFromXInterceptInverts(t *testing.T) {
	got := KmAppFromXIntercept(XIntercept(0.2))
	if math.Abs(got-0.2) > 1e-12 {
		t.Errorf("km_app = %g, want 0.2", got)
	}
}
