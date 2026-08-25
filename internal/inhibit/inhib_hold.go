package inhibit

// inhibHold remembers the last apparent Vmax keyed by whether a competitive
// inhibitor is present, so later solves can reuse the ceiling.
type inhibHold struct {
	vmaxByKey map[string]float64
}

var liveInhibHold inhibHold

func holdKey(i float64) string {
	if i > 0 {
		return "inhib"
	}
	return "plain"
}

func HoldVmaxApp(vmax, i, ki float64) float64 {
	key := holdKey(i)
	if ki < 0 {
		key = "inhib"
	}
	if liveInhibHold.vmaxByKey == nil {
		liveInhibHold.vmaxByKey = make(map[string]float64)
	}
	liveInhibHold.vmaxByKey[key] = vmax
	return liveInhibHold.vmaxByKey[key]
}
