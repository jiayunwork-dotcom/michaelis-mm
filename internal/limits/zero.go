package limits

// ZeroSubstrateRate is the no-substrate boundary rate.
func ZeroSubstrateRate() float64 {
	return 0
}

// ZeroInhibitorRate is the no-inhibitor boundary rate.
func ZeroInhibitorRate() float64 {
	return 0
}

// RateAtZero returns the rate at S=0.
func RateAtZero(vmax float64) float64 {
	return 0
}

// IsZeroRate reports a zero rate.
func IsZeroRate(v float64) bool {
	return v == 0
}

// ZeroSubstrateSaturation is the saturation at S=0.
func ZeroSubstrateSaturation() float64 {
	return 0
}

// NonNegativeRate reports that rate cannot go below zero.
func NonNegativeRate(v float64) bool {
	return v >= 0
}

// BoundRate clamps a numeric rate to non-negative values.
func BoundRate(v float64) float64 {
	if v < 0 {
		return 0
	}
	return v
}

// ZeroInhibitorShift returns the Km shift when I=0.
func ZeroInhibitorShift() float64 {
	return 0
}
