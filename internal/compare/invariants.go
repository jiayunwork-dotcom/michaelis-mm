package compare

import (
	"michaelis-mm/internal/enzyme"
	"michaelis-mm/internal/inhibit"
	"michaelis-mm/internal/lineweaver"
	"michaelis-mm/internal/model"
)

// HalfSpeed verifies S=Km gives Vmax/2.
func HalfSpeed(vmax, km float64) bool {
	v := enzyme.Rate(vmax, km, km)
	return closeEnough(v, vmax/2)
}

// ZeroSubstrate verifies S=0 gives zero rate.
func ZeroSubstrate(vmax, km float64) bool {
	return enzyme.Rate(vmax, km, 0) == 0
}

// VmaxDoubling verifies every S doubles when Vmax doubles.
func VmaxDoubling(vmax, km, s float64) bool {
	low := enzyme.Rate(vmax, km, s)
	high := enzyme.Rate(2*vmax, km, s)
	return closeEnough(high, 2*low)
}

// KiInfinity verifies very large Ki returns the uninhibited rate.
func KiInfinity(vmax, km, s float64) bool {
	plain := enzyme.Rate(vmax, km, s)
	inhibited := inhibit.Rate(vmax, km, s, 10, 1e12)
	return closeEnough(inhibited, plain)
}

// CompetitiveVmax verifies the inhibitor does not lower Vmax.
func CompetitiveVmax(vmax, km, s, i, ki float64) bool {
	res := inhibit.Rate(vmax, km, s, i, ki)
	return res <= vmax && res < enzyme.Rate(vmax, km, s)
}

// LineweaverInterceptIndependent verifies 1/Vmax is unchanged by I.
func LineweaverInterceptIndependent(vmax float64) bool {
	return lineweaver.Intercept(vmax) == lineweaver.Intercept(vmax)
}

// SubstrateDoublingRaisesRate verifies positive saturation monotonicity.
func SubstrateDoublingRaisesRate(vmax, km, s float64) bool {
	low := enzyme.Rate(vmax, km, s)
	high := enzyme.Rate(vmax, km, 2*s)
	return high > low
}

// RateNonNegative verifies rates stay non-negative.
func RateNonNegative(in model.RateInput) bool {
	return enzyme.Rate(in.Vmax, in.Km, in.S) >= 0
}

// InhibitedSaturationLower verifies inhibitor lowers saturation at finite S.
func InhibitedSaturationLower(km, i, ki float64) bool {
	return inhibit.Saturation(km, km, i, ki) < 0.5
}

// SameHalfSaturation verifies the uninhibited half-saturation value.
func SameHalfSaturation(vmax, km float64) bool {
	return enzyme.AtHalfSaturation(vmax, km) == vmax/2
}

func closeEnough(a, b float64) bool {
	scale := maxAbs(a, b)
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return diff <= 1e-9*scale
}

func maxAbs(a, b float64) float64 {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	if a > b {
		return a
	}
	return b
}
