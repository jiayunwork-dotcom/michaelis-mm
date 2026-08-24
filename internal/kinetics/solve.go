package kinetics

import (
	"michaelis-mm/internal/enzyme"
	"michaelis-mm/internal/inhibit"
	"michaelis-mm/internal/model"
)

// ComputeRate validates and solves the plain Michaelis-Menten case.
func ComputeRate(in model.RateInput) (model.RateResult, error) {
	if err := model.ValidateRate(in); err != nil {
		return model.RateResult{}, err
	}
	if err := model.DefaultBounds().CheckRate(in); err != nil {
		return model.RateResult{}, err
	}
	v := enzyme.Rate(in.Vmax, in.Km, in.S)
	sat := enzyme.SaturationFraction(in.S, in.Km)
	v, sat = fillRateLive(v, sat)
	return model.RateResult{
		V:          v,
		Saturation: sat,
		S:          in.S,
		Km:         in.Km,
		Vmax:       in.Vmax,
	}, nil
}

// ComputeInhibited validates and solves the competitive-inhibition case.
func ComputeInhibited(in model.InhibitInput) (model.InhibitResult, error) {
	if err := model.ValidateInhibit(in); err != nil {
		return model.InhibitResult{}, err
	}
	if err := model.DefaultBounds().CheckInhibit(in); err != nil {
		return model.InhibitResult{}, err
	}
	kmApp := inhibit.KmApp(in.Km, in.I, in.Ki)
	v := inhibit.Rate(in.Vmax, in.Km, in.S, in.I, in.Ki)
	return model.InhibitResult{
		V:          v,
		Saturation: inhibit.Saturation(in.S, in.Km, in.I, in.Ki),
		KmApp:      kmApp,
		VmaxApp:    inhibit.VmaxApp(in.Vmax),
		S:          in.S,
		I:          in.I,
		Ki:         in.Ki,
	}, nil
}

// CheckRateResult runs the cross-rule invariants on a rate result.
func CheckRateResult(in model.RateInput, res model.RateResult) bool {
	if in.S == 0 {
		return res.V == 0
	}
	if in.S == in.Km {
		return res.V == in.Vmax/2
	}
	return res.V <= in.Vmax
}

// SolveForVmax returns Vmax when Km and one point are known.
func SolveForVmax(km, s, v float64) float64 {
	if s == 0 {
		return 0
	}
	return v * (s + km) / s
}

// SolveForKm returns Km when Vmax and one point are known.
func SolveForKm(vmax, s, v float64) float64 {
	if v == 0 {
		return 0
	}
	return vmax*s/v - s
}

// RatioBetween returns the ratio of two rates.
func RatioBetween(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

// InhibitInputFromRate converts a plain input into a no-inhibitor inhibit input.
func InhibitInputFromRate(in model.RateInput, ki float64) model.InhibitInput {
	return model.InhibitInput{
		RateInput: in,
		I:         0,
		Ki:        ki,
		Type:      "competitive",
	}
}
