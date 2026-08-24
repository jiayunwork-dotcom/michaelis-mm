package inhibit

// AlphaFactor returns the competitive alpha coefficient.
func AlphaFactor(i, ki float64) float64 {
	return InhibitionFactor(i, ki)
}

// EffectiveKm is an alias for KmApp.
func EffectiveKm(km, alpha float64) float64 {
	return km * alpha
}

// RateWithAlpha uses the competitive alpha form.
func RateWithAlpha(vmax, km, alpha, s float64) float64 {
	return vmax * s / (s + EffectiveKm(km, alpha))
}

// AlphaFromBinding converts I/Ki to alpha.
func AlphaFromBinding(binding float64) float64 {
	return 1 + binding
}

// BindingFromAlpha inverts AlphaFromBinding.
func BindingFromAlpha(alpha float64) float64 {
	return alpha - 1
}

// CompetitiveConsistency checks that alpha-form and I/Ki-form agree.
func CompetitiveConsistency(vmax, km, s, i, ki float64) bool {
	direct := Rate(vmax, km, s, i, ki)
	alpha := RateWithAlpha(vmax, km, AlphaFactor(i, ki), s)
	return direct == alpha
}

// HalfSubstrateWithAlpha solves S at v=Vmax/2.
func HalfSubstrateWithAlpha(km, alpha float64) float64 {
	return km * alpha
}

// AlphaBoundary is alpha when no inhibitor is present.
func AlphaBoundary() float64 {
	return 1
}

// VmaxFactor reports the Vmax multiplier implied by an inhibition mode.
func VmaxFactor(vmax, vmaxApp float64) float64 {
	if vmax == 0 {
		return 0
	}
	return vmaxApp / vmax
}
