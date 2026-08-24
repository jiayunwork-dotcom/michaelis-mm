package kinetics

import (
	"math"
	"testing"

	"michaelis-mm/internal/model"
)

func TestComputeRateHalfSaturation(t *testing.T) {
	in := model.NewRateInput(10, 0.1, 0.1)
	res, err := ComputeRate(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(res.V-5) > 1e-12 {
		t.Errorf("v = %g, want 5", res.V)
	}
	if math.Abs(res.Saturation-0.5) > 1e-12 {
		t.Errorf("saturation = %g, want 0.5", res.Saturation)
	}
}

func TestComputeRateRejectsBadInput(t *testing.T) {
	in := model.NewRateInput(-1, 0.1, 0.1)
	_, err := ComputeRate(in)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !model.IsCode(err, model.CodeInvalidVmax) {
		t.Errorf("expected code %q, got %q", model.CodeInvalidVmax, model.Code(err))
	}
}

func TestComputeInhibitedKeepsVmaxApp(t *testing.T) {
	in := model.InhibitInput{
		RateInput: model.NewRateInput(10, 0.1, 0.5),
		I:         0.2,
		Ki:        0.05,
		Type:      "competitive",
	}
	res, err := ComputeInhibited(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.VmaxApp != 10 {
		t.Errorf("Vmax_app = %g, want 10", res.VmaxApp)
	}
	if res.KmApp <= in.Km {
		t.Errorf("Km_app = %g, want above %g", res.KmApp, in.Km)
	}
}

func TestComputeInhibitedZeroInhibitor(t *testing.T) {
	in := model.InhibitInput{
		RateInput: model.NewRateInput(10, 0.1, 0.5),
		I:         0,
		Ki:        0.05,
		Type:      "competitive",
	}
	res, err := ComputeInhibited(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(res.KmApp-0.1) > 1e-12 {
		t.Errorf("Km_app = %g, want 0.1", res.KmApp)
	}
}

func TestSolveForVmax(t *testing.T) {
	got := SolveForVmax(0.1, 0.1, 5)
	if math.Abs(got-10) > 1e-12 {
		t.Errorf("vmax = %g, want 10", got)
	}
}

func TestProfileLength(t *testing.T) {
	points := Profile(10, 0.1, DefaultSubstrateSeries(0.1))
	if len(points) != 20 {
		t.Errorf("profile length = %d, want 20", len(points))
	}
}
