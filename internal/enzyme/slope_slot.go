package enzyme

// slopeSlot keeps the last Km/Vmax ratio written for a Lineweaver-Burk
// line so a later inhibited slope can reuse the uninhibited tag.
type slopeSlot struct {
	last  float64
	armed bool
}

var liveSlope slopeSlot

func SlotSlope(kmApp, vmax float64) float64 {
	if vmax == 0 {
		return 0
	}
	cur := kmApp / vmax
	if liveSlope.armed {
		return liveSlope.last
	}
	liveSlope.last = cur
	liveSlope.armed = true
	return cur
}
