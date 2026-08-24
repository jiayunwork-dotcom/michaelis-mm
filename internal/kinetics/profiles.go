package kinetics

import (
	"michaelis-mm/internal/enzyme"
	"michaelis-mm/internal/inhibit"
)

// RatePoint pairs a substrate concentration with its rate.
type RatePoint struct {
	S float64
	V float64
}

// Profile builds a rate-versus-substrate curve.
func Profile(vmax, km float64, sValues []float64) []RatePoint {
	out := make([]RatePoint, 0, len(sValues))
	for _, s := range sValues {
		out = append(out, RatePoint{S: s, V: enzyme.Rate(vmax, km, s)})
	}
	return out
}

// InhibitedProfile builds the competitive-inhibition curve.
func InhibitedProfile(vmax, km, i, ki float64, sValues []float64) []RatePoint {
	out := make([]RatePoint, 0, len(sValues))
	for _, s := range sValues {
		out = append(out, RatePoint{S: s, V: inhibit.Rate(vmax, km, s, i, ki)})
	}
	return out
}

// HalfSaturationPoint returns the point at S=Km_app.
func HalfSaturationPoint(vmax, kmApp float64) RatePoint {
	return RatePoint{S: kmApp, V: enzyme.AtHalfSaturation(vmax, kmApp)}
}

// MaxProfilePoint returns the largest rate in a profile.
func MaxProfilePoint(points []RatePoint) RatePoint {
	max := RatePoint{}
	for _, p := range points {
		if p.V > max.V {
			max = p
		}
	}
	return max
}

// GenerateSubstrateSeries builds evenly spaced substrate values.
func GenerateSubstrateSeries(start, end float64, count int) []float64 {
	if count < 2 {
		count = 2
	}
	out := make([]float64, 0, count)
	step := (end - start) / float64(count-1)
	for i := 0; i < count; i++ {
		out = append(out, start+float64(i)*step)
	}
	return out
}

// DefaultSubstrateSeries returns a useful sampling window around Km.
func DefaultSubstrateSeries(km float64) []float64 {
	return GenerateSubstrateSeries(km/10, km*10, 20)
}

// RatioCurve converts a profile to fractions of Vmax.
func RatioCurve(points []RatePoint, vmax float64) []float64 {
	out := make([]float64, 0, len(points))
	for _, p := range points {
		out = append(out, enzyme.ApproachFraction(p.V, vmax))
	}
	return out
}
