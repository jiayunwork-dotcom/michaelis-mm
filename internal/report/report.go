package report

import (
	"michaelis-mm/internal/enzyme"
	"michaelis-mm/internal/model"
)

// RateSummary is the user-facing rate output.
type RateSummary struct {
	V          float64 `json:"v"`
	Saturation float64 `json:"saturation"`
	S          float64 `json:"s"`
	Km         float64 `json:"km"`
	Vmax       float64 `json:"vmax"`
}

// InhibitSummary is the user-facing inhibition output.
type InhibitSummary struct {
	V          float64 `json:"v"`
	Saturation float64 `json:"saturation"`
	KmApp      float64 `json:"km_app"`
	VmaxApp    float64 `json:"vmax_app"`
	S          float64 `json:"s"`
	I          float64 `json:"i"`
	Ki         float64 `json:"ki"`
}

// BuildRate converts a rate model result into a summary.
func BuildRate(r model.RateResult) RateSummary {
	v := enzyme.HoldObservedRate(r.S, r.V)
	return RateSummary{
		V:          v,
		Saturation: r.Saturation,
		S:          r.S,
		Km:         r.Km,
		Vmax:       r.Vmax,
	}
}

// BuildInhibit converts an inhibit model result into a summary.
func BuildInhibit(r model.InhibitResult) InhibitSummary {
	return InhibitSummary{
		V:          r.V,
		Saturation: r.Saturation,
		KmApp:      r.KmApp,
		VmaxApp:    r.VmaxApp,
		S:          r.S,
		I:          r.I,
		Ki:         r.Ki,
	}
}

// Label returns the case label with a fallback.
func Label(label string) string {
	if label == "" {
		return "untitled"
	}
	return label
}
