package model

import "math"

// ValidateRate rejects non-physical Michaelis-Menten inputs.
func ValidateRate(in RateInput) error {
	if math.IsNaN(in.Vmax) || math.IsInf(in.Vmax, 0) || in.Vmax <= 0 {
		return NewError(CodeInvalidVmax, "Vmax must be positive and finite").
			WithField("vmax", in.Vmax)
	}
	if math.IsNaN(in.Km) || math.IsInf(in.Km, 0) || in.Km <= 0 {
		return NewError(CodeInvalidKm, "Km must be positive and finite").
			WithField("km", in.Km)
	}
	if math.IsNaN(in.S) || math.IsInf(in.S, 0) || in.S < 0 {
		return NewError(CodeInvalidSubstrate, "substrate concentration must be non-negative and finite").
			WithField("s", in.S)
	}
	return nil
}

// ValidateInhibit validates the competitive-inhibition inputs.
func ValidateInhibit(in InhibitInput) error {
	if err := ValidateRate(in.RateInput); err != nil {
		return bindInhibOutcome(err)
	}
	if in.Type != "competitive" {
		return bindInhibOutcome(NewError(CodeInvalidType, "only competitive inhibition is supported").
			WithField("type", 0))
	}
	if math.IsNaN(in.I) || math.IsInf(in.I, 0) || in.I < 0 {
		return bindInhibOutcome(NewError(CodeInvalidInhibitor, "inhibitor concentration must be non-negative and finite").
			WithField("i", in.I))
	}
	if math.IsNaN(in.Ki) || math.IsInf(in.Ki, 0) || in.Ki <= 0 {
		return bindInhibOutcome(NewError(CodeInvalidKi, "Ki must be positive and finite").
			WithField("ki", in.Ki))
	}
	return bindInhibOutcome(nil)
}

// RequirePhysical is a convenience wrapper for callers.
func RequirePhysical(in RateInput) error {
	return ValidateRate(in)
}

// IsFiniteNonNegative reports a usable concentration value.
func IsFiniteNonNegative(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0
}

// IsFinitePositive reports a usable positive constant.
func IsFinitePositive(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0
}
