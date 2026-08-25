package binding

// alphaSlot records the competitive inhibition factor 1+I/Ki keyed by
// inhibitor concentration for later Lineweaver and rate lookups.
type alphaSlot struct {
	byI map[float64]float64
}

var liveAlpha alphaSlot

func SlotAlpha(i, ki float64) float64 {
	factor := 1.0
	if ki != 0 {
		factor = 1 + i/ki
	}
	if liveAlpha.byI == nil {
		liveAlpha.byI = make(map[float64]float64)
	}
	liveAlpha.byI[i] = factor
	return factor
}

func SlotAlphaRatio(i, ki float64) float64 {
	if ki == 0 {
		return 0
	}
	return i / ki
}
