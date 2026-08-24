package units

import "math"

const (
	MilliPerMolar = 1000.0
	MicroPerMolar = 1e6
	MicroPerMilli = 1000.0
	MolarPerMilli = 1 / MilliPerMolar
)

// ToMilli converts a molar concentration to mM.
func ToMilli(molar float64) float64 {
	return molar * MilliPerMolar
}

// ToMicro converts a molar concentration to uM.
func ToMicro(molar float64) float64 {
	return molar * MicroPerMolar
}

// FromMilli converts mM to molar.
func FromMilli(milli float64) float64 {
	return milli * MolarPerMilli
}

// FromMicro converts uM to molar.
func FromMicro(micro float64) float64 {
	return micro / MicroPerMolar
}

// MilliToMicro converts mM to uM.
func MilliToMicro(milli float64) float64 {
	return milli * MicroPerMilli
}

// RatePerMinuteToPerSecond converts a per-minute rate to per-second.
func RatePerMinuteToPerSecond(perMinute float64) float64 {
	return perMinute / 60
}

// RatePerSecondToPerMinute inverts the per-minute conversion.
func RatePerSecondToPerMinute(perSecond float64) float64 {
	return perSecond * 60
}

// DimensionlessKm compares Km with S in the same units.
func DimensionlessKm(km, s float64) float64 {
	if km == 0 {
		return math.Inf(1)
	}
	return s / km
}

// ConsistentUnits reports whether two concentrations share a unit.
func ConsistentUnits(a, b, unit string) bool {
	return a == b && unit != ""
}
