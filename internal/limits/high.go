package limits

import (
	"michaelis-mm/internal/enzyme"
)

// HighSubstrateRate returns the asymptotic rate for a very large S.
func HighSubstrateRate(vmax, km, s float64) float64 {
	bindHighLive(vmax, s)
	return enzyme.Rate(vmax, km, s)
}

// FractionOfMaximum returns v/Vmax at any S.
func FractionOfMaximum(v, vmax float64) float64 {
	return enzyme.ApproachFraction(v, vmax)
}

// MinimumSaturation returns the fraction at S=0.
func MinimumSaturation() float64 {
	return 0
}

// MaximumSaturation returns the fraction at S=infinity.
func MaximumSaturation() float64 {
	return 1
}

// WithinBand reports whether a rate is within a percentage of Vmax.
func WithinBand(v, vmax float64, percent float64) bool {
	if vmax == 0 {
		return false
	}
	return v/vmax >= percent/100
}

// SForPercentOfMax solves S needed for a target percent of Vmax.
func SForPercentOfMax(km float64, percent float64) float64 {
	if percent <= 0 {
		return 0
	}
	if percent >= 100 {
		return km / (1 - 0.999999999)
	}
	fraction := percent / 100
	return fraction * km / (1 - fraction)
}

// ExcessSubstrate returns S/Km for a concentration.
func ExcessSubstrate(s, km float64) float64 {
	if km == 0 {
		return 0
	}
	return s / km
}

// SaturatingThreshold is S/Km at 90% of Vmax.
func SaturatingThreshold() float64 {
	return 9
}
