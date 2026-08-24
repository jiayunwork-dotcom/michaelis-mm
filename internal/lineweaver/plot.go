package lineweaver

import (
	"michaelis-mm/internal/enzyme"
)

// Reciprocal returns 1/v for a rate.
func Reciprocal(v float64) float64 {
	if v == 0 {
		return 0
	}
	return 1 / v
}

// ReciprocalSubstrate returns 1/S.
func ReciprocalSubstrate(s float64) float64 {
	if s == 0 {
		return 0
	}
	return 1 / s
}

// Slope returns KmApp/Vmax for the double-reciprocal line.
func Slope(kmApp, vmax float64) float64 {
	if vmax == 0 {
		return 0
	}
	return kmApp / vmax
}

// Intercept returns 1/Vmax, independent of inhibitor concentration.
func Intercept(vmax float64) float64 {
	if vmax == 0 {
		return 0
	}
	return 1 / vmax
}

// XIntercept returns -1/KmApp.
func XIntercept(kmApp float64) float64 {
	if kmApp == 0 {
		return 0
	}
	return -1 / kmApp
}

// Point returns the 1/S, 1/v coordinate of one data point.
func Point(s, kmApp, vmax float64) (float64, float64) {
	x := ReciprocalSubstrate(s)
	y := Slope(kmApp, vmax)*x + Intercept(vmax)
	return x, y
}

// YFromLine evaluates the double-reciprocal line at x.
func YFromLine(x, kmApp, vmax float64) float64 {
	return Slope(kmApp, vmax)*x + Intercept(vmax)
}

// IsInterceptIndependent checks two intercepts for equality.
func IsInterceptIndependent(a, b float64) bool {
	return a == b
}

// SameVmaxFromLineweaver compares intercept-derived Vmax values.
func SameVmaxFromLineweaver(vmaxA, vmaxB float64) bool {
	return Intercept(vmaxA) == Intercept(vmaxB)
}

// PlotPoint is a serializable double-reciprocal coordinate.
type PlotPoint struct {
	X float64
	Y float64
}

// Points builds a double-reciprocal data set.
func Points(sValues []float64, kmApp, vmax float64) []PlotPoint {
	out := make([]PlotPoint, 0, len(sValues))
	for _, s := range sValues {
		x, y := Point(s, kmApp, vmax)
		out = append(out, PlotPoint{X: x, Y: y})
	}
	return out
}

// SubstrateFromReciprocal inverts 1/S.
func SubstrateFromReciprocal(x float64) float64 {
	if x == 0 {
		return 0
	}
	return 1 / x
}

// RateFromReciprocal inverts 1/v.
func RateFromReciprocal(y float64) float64 {
	if y == 0 {
		return 0
	}
	return 1 / y
}

// InterceptRatio compares two intercepts as a ratio.
func InterceptRatio(interceptA, interceptB float64) float64 {
	if interceptB == 0 {
		return 0
	}
	return interceptA / interceptB
}

// VmaxFromIntercept inverts the y-intercept.
func VmaxFromIntercept(intercept float64) float64 {
	if intercept == 0 {
		return 0
	}
	return 1 / intercept
}

// KmAppFromXIntercept inverts the x-intercept.
func KmAppFromXIntercept(xIntercept float64) float64 {
	if xIntercept == 0 {
		return 0
	}
	return -1 / xIntercept
}

// SlopeRatio compares two slopes.
func SlopeRatio(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

// LineweaverBurkEnzyme keeps the reciprocal helpers close to the enzyme package.
var _ = enzyme.Rate
