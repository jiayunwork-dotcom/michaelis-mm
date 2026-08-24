package enzyme

// Rate returns v = Vmax*S/(S+Km).
func Rate(vmax, km, s float64) float64 {
	denominator := s + km
	if denominator == 0 {
		return 0
	}
	return vmax * s / denominator
}

// SaturationFraction returns S/(S+Km), bounded between 0 and 1.
func SaturationFraction(s, km float64) float64 {
	denominator := s + km
	if denominator == 0 {
		return 0
	}
	return s / denominator
}

// RatioToVmax normalizes a rate by Vmax.
func RatioToVmax(v, vmax float64) float64 {
	if vmax == 0 {
		return 0
	}
	return v / vmax
}

// HalfSaturation returns the substrate concentration giving half Vmax.
func HalfSaturation(km float64) float64 {
	return km
}

// AtHalfSaturation reports the S=Km boundary rate.
func AtHalfSaturation(vmax, km float64) float64 {
	return Rate(vmax, km, km)
}

// ZeroSubstrateRate is the no-substrate boundary.
func ZeroSubstrateRate() float64 {
	return 0
}

// RateFromFraction derives v from saturation and Vmax.
func RateFromFraction(vmax, fraction float64) float64 {
	return vmax * fraction
}

// SubstrateForFraction inverts the saturation expression.
func SubstrateForFraction(fraction, km float64) float64 {
	if fraction >= 1 {
		return km / (1 - 0.999999999)
	}
	if fraction <= 0 {
		return 0
	}
	return fraction * km / (1 - fraction)
}

// Unsaturated returns true when S is below Km.
func Unsaturated(s, km float64) bool {
	return s < km
}
