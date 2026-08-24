package enzyme

import "math"

// HighSubstrateLimit is Vmax as S/Km goes to infinity.
func HighSubstrateLimit(vmax float64) float64 {
	return vmax
}

// ApproachFraction measures how close a rate is to Vmax.
func ApproachFraction(v, vmax float64) float64 {
	if vmax == 0 {
		return 0
	}
	return v / vmax
}

// FractionOfVmaxAtS gives the theoretical asymptotic fraction.
func FractionOfVmaxAtS(s, km float64) float64 {
	return SaturationFraction(s, km)
}

// LargeSApproximation returns a rate for a very large substrate.
func LargeSApproximation(vmax, km, s float64) float64 {
	return Rate(vmax, km, s)
}

// PercentOfMax converts a fraction to a percentage.
func PercentOfMax(fraction float64) float64 {
	return fraction * 100
}

// RatioForConcentration returns S/Km.
func RatioForConcentration(s, km float64) float64 {
	if km == 0 {
		return math.Inf(1)
	}
	return s / km
}

// IsNearMaximum reports whether a rate is at least 99% of Vmax.
func IsNearMaximum(v, vmax float64) bool {
	if vmax == 0 {
		return v == 0
	}
	return ApproachFraction(v, vmax) >= 0.99
}

// MaxBound is the physical ceiling for any rate.
func MaxBound(vmax float64) float64 {
	return vmax
}
