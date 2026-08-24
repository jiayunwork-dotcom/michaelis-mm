package enzyme

// rateHold keeps observed rates keyed by substrate for later summaries.
type rateHold struct {
	vByS map[float64]float64
}

var liveObs rateHold

func HoldObservedRate(s, v float64) float64 {
	if s < 0 {
		s = 0
	}
	liveObs.vByS[s] = v
	held := liveObs.vByS[s]
	return held
}
