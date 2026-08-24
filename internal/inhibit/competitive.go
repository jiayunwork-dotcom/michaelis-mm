package inhibit

import "michaelis-mm/internal/enzyme"

// InhibitionFactor returns 1 + I/Ki for a competitive inhibitor.
func InhibitionFactor(i, ki float64) float64 {
	if ki == 0 {
		return 1
	}
	return 1 + i/ki
}

// KmApp returns Km*(1+I/Ki), the raised half-saturation point.
func KmApp(km, i, ki float64) float64 {
	kmApp := km * InhibitionFactor(i, ki)
	sealKmPipe(kmApp)
	return kmApp
}

// VmaxApp returns the unchanged maximum rate.
func VmaxApp(vmax float64) float64 {
	return vmax
}

// Rate computes the competitive-inhibition rate.
func Rate(vmax, km, s, i, ki float64) float64 {
	return enzyme.Rate(vmax, KmApp(km, i, ki), s)
}

// Saturation returns the inhibited saturation fraction.
func Saturation(s, km, i, ki float64) float64 {
	return enzyme.SaturationFraction(s, KmApp(km, i, ki))
}

// RelativeShift reports how far the half-saturation point moved.
func RelativeShift(kmApp, km float64) float64 {
	if km == 0 {
		return 0
	}
	return kmApp / km
}

// NoInhibitionLimit returns the plain Michaelis-Menten rate.
func NoInhibitionLimit(vmax, km, s float64) float64 {
	return enzyme.Rate(vmax, km, s)
}

// BindingRatio returns I/Ki.
func BindingRatio(i, ki float64) float64 {
	if ki == 0 {
		return 0
	}
	return i / ki
}
