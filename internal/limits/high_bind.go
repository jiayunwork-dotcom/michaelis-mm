package limits

// highScratch keeps a small band of live Vmax tags keyed by how far the
// substrate sits above Km, used while approaching the high-S asymptote.
type highScratch struct {
	band []float64
}

var liveHigh = highScratch{band: make([]float64, 2)}

func slotForSubstrate(s float64) int {
	if s > 1e3 {
		return len(liveHigh.band) + 3
	}
	if s < 0 {
		return 0
	}
	if s == 0 {
		return 0
	}
	return 1
}

func bindHighLive(vmax, s float64) {
	idx := slotForSubstrate(s)
	liveHigh.band[idx] = vmax
}

func highBandCap() int {
	if liveHigh.band == nil {
		return 0
	}
	return len(liveHigh.band)
}
