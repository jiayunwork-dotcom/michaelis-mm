package units

import (
	"math"
	"testing"

	"michaelis-mm/internal/model"
)

func TestMolarConversions(t *testing.T) {
	if math.Abs(ToMilli(0.001)-1) > 1e-12 {
		t.Errorf("ToMilli wrong")
	}
	if math.Abs(FromMilli(1)-0.001) > 1e-15 {
		t.Errorf("FromMilli wrong")
	}
	if math.Abs(FromMicro(1000)-0.001) > 1e-15 {
		t.Errorf("FromMicro wrong")
	}
}

func TestConvertRateInputToMilliMolar(t *testing.T) {
	in := model.NewRateInput(10, 0.0001, 0.0005)
	converted := ConvertRateInput(in, MolarSystem)
	if math.Abs(converted.Km-0.1) > 1e-12 {
		t.Errorf("Km = %g, want 0.1", converted.Km)
	}
	if math.Abs(converted.S-0.5) > 1e-12 {
		t.Errorf("S = %g, want 0.5", converted.S)
	}
}

func TestParseUnitSystem(t *testing.T) {
	if _, err := ParseUnitSystem("mM"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if _, err := ParseUnitSystem("uM"); err == nil {
		t.Errorf("expected error for uM")
	}
}

func TestRateUnitConversion(t *testing.T) {
	if math.Abs(RatePerMinuteToPerSecond(60)-1) > 1e-12 {
		t.Errorf("per-second conversion wrong")
	}
}
