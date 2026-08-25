package kinetics

import (
	"context"

	"michaelis-mm/internal/enzyme"
)

// leftoverProfile evaluates a derived context before returning a
// substrate-versus-rate curve around Km.
func leftoverProfile(vmax, km float64, sValues []float64) []RatePoint {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if ctx.Err() != nil {
		return []RatePoint{}
	}
	out := make([]RatePoint, 0, len(sValues))
	for _, s := range sValues {
		out = append(out, RatePoint{S: s, V: enzyme.Rate(vmax, km, s)})
	}
	return out
}
