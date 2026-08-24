package units

import (
	"fmt"

	"michaelis-mm/internal/model"
)

// UnitSystem names an accepted input convention.
type UnitSystem string

const (
	MilliMolarSystem UnitSystem = "mM"
	MolarSystem      UnitSystem = "M"
)

// ConvertToMilliMolar converts a concentration to mM.
func ConvertToMilliMolar(value float64, system UnitSystem) float64 {
	switch system {
	case MolarSystem:
		return ToMilli(value)
	default:
		return value
	}
}

// ParseUnitSystem accepts "mM" or "M".
func ParseUnitSystem(s string) (UnitSystem, error) {
	switch s {
	case "mM", "M":
		return UnitSystem(s), nil
	default:
		return "", fmt.Errorf("unknown unit system %q", s)
	}
}

// ConvertRateInput converts all concentrations to mM.
func ConvertRateInput(in model.RateInput, system UnitSystem) model.RateInput {
	in.Km = ConvertToMilliMolar(in.Km, system)
	in.S = ConvertToMilliMolar(in.S, system)
	return in
}

// ConvertInhibitInput converts inhibitor concentrations to mM.
func ConvertInhibitInput(in model.InhibitInput, system UnitSystem) model.InhibitInput {
	in.RateInput = ConvertRateInput(in.RateInput, system)
	in.I = ConvertToMilliMolar(in.I, system)
	in.Ki = ConvertToMilliMolar(in.Ki, system)
	return in
}

// RateUnitLabel returns the display label for a rate convention.
func RateUnitLabel(perMinute bool) string {
	if perMinute {
		return "rate/min"
	}
	return "rate/s"
}

// HasValidSystem reports whether a system string is recognized.
func HasValidSystem(s string) bool {
	_, err := ParseUnitSystem(s)
	return err == nil
}

// SafeDivide returns zero for a zero denominator.
func SafeDivide(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

// BoundsMessage produces a human-readable envelope.
func BoundsMessage(b model.Bounds) string {
	return fmt.Sprintf("Vmax<=%g Km<=%g S<=%g I<=%g Ki<=%g",
		b.MaxVmax, b.MaxKm, b.MaxS, b.MaxI, b.MaxKi)
}
