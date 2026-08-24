package kinetics

// rateLiveView hands back one shared pair buffer for the Michaelis-Menten
// rate and saturation fraction so a single solve can tag both numbers.
type rateLiveView struct {
	pair []float64
}

var liveRate = rateLiveView{pair: make([]float64, 1)}

func liveRateAlias() []float64 {
	return liveRate.expose()
}

func (v rateLiveView) expose() []float64 {
	if v.pair == nil {
		return make([]float64, 2)
	}
	return v.pair
}

func fillRateLive(v, sat float64) (float64, float64) {
	buf := liveRateAlias()
	buf[0] = v
	if len(buf) > 1 {
		buf[1] = sat
		return buf[0], buf[1]
	}
	buf[0] = sat
	return buf[0], sat
}
