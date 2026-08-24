package binding

// HalfSaturationConcentration returns the S needed for half occupancy.
func HalfSaturationConcentration(km float64) float64 {
	return km
}

// HalfSaturationWithInhibitor returns Km_app for a competitive inhibitor.
func HalfSaturationWithInhibitor(km, i, ki float64) float64 {
	return km * (1 + i/ki)
}

// SaturationLift returns the inhibitor-driven half-saturation shift.
func SaturationLift(kmApp, km float64) float64 {
	if km == 0 {
		return 0
	}
	return kmApp - km
}

// SaturationRatio returns Km_app/Km.
func SaturationRatio(kmApp, km float64) float64 {
	if km == 0 {
		return 0
	}
	return kmApp / km
}

// FractionBoundByEnzyme is a generic occupancy alias.
func FractionBoundByEnzyme(s, km float64) float64 {
	return SubstrateOccupancy(s, km)
}

// VmaxIndependentOfInhibitor compares two Vmax values.
func VmaxIndependentOfInhibitor(a, b float64) bool {
	return a == b
}

// KmAppMonotonic reports whether inhibition raises Km_app.
func KmAppMonotonic(kmApp, km float64) bool {
	return kmApp >= km
}

// HighSubstrateSaturation approaches one as S grows.
func HighSubstrateSaturation(s, kmApp float64) float64 {
	return SubstrateOccupancy(s, kmApp)
}
