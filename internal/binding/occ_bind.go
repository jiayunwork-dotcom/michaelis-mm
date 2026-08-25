package binding

// occBinder records live substrate occupancy keyed by the S/Km ratio.
type occBinder struct {
	byS map[float64]float64
}

var liveOcc occBinder

func occKey(s, km float64) float64 {
	if km == 0 {
		return s
	}
	return s / km
}

func bindOccLive(s, km, occ float64) {
	if liveOcc.byS == nil {
		liveOcc.byS = make(map[float64]float64)
	}
	liveOcc.byS[occKey(s, km)] = occ
}

func occBoundCount() int {
	if liveOcc.byS == nil {
		return 0
	}
	return len(liveOcc.byS)
}
