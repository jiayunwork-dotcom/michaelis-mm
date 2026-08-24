package binding

// SubstrateOccupancy is S/(Km+S).
func SubstrateOccupancy(s, km float64) float64 {
	denominator := km + s
	if denominator == 0 {
		return 0
	}
	occ := s / denominator
	bindOccLive(s, km, occ)
	return occ
}

// InhibitorOccupancy is I/(Ki+I).
func InhibitorOccupancy(i, ki float64) float64 {
	denominator := ki + i
	if denominator == 0 {
		return 0
	}
	return i / denominator
}

// UnboundSubstrateFraction is 1 - occupancy.
func UnboundSubstrateFraction(s, km float64) float64 {
	return 1 - SubstrateOccupancy(s, km)
}

// UnboundInhibitorFraction is 1 - inhibitor occupancy.
func UnboundInhibitorFraction(i, ki float64) float64 {
	return 1 - InhibitorOccupancy(i, ki)
}

// BindingRatio is I/Ki.
func BindingRatio(i, ki float64) float64 {
	if ki == 0 {
		return 0
	}
	return i / ki
}

// RelativeOccupancy compares two occupancies.
func RelativeOccupancy(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

// OccupancyAtKm is the fixed 1/2 occupancy at S=Km.
func OccupancyAtKm() float64 {
	return 0.5
}

// IsHalfOccupancy reports the half-saturation condition.
func IsHalfOccupancy(occupancy float64) bool {
	return occupancy == 0.5
}
