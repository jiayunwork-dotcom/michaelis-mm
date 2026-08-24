package model

// RateInput carries the three quantities of the Michaelis-Menten equation.
type RateInput struct {
	Vmax  float64
	Km    float64
	S     float64
	Label string
}

// InhibitInput extends RateInput with a competitive inhibitor.
type InhibitInput struct {
	RateInput
	I    float64
	Ki   float64
	Type string
}

// RateResult is the plain Michaelis-Menten output.
type RateResult struct {
	V          float64
	Saturation float64
	S          float64
	Km         float64
	Vmax       float64
}

// InhibitResult is the competitive-inhibition output.
type InhibitResult struct {
	V          float64
	Saturation float64
	KmApp      float64
	VmaxApp    float64
	S          float64
	I          float64
	Ki         float64
}

// NewRateInput builds a RateInput from the three required fields.
func NewRateInput(vmax, km, s float64) RateInput {
	return RateInput{Vmax: vmax, Km: km, S: s}
}

// WithLabel attaches a case name.
func (i RateInput) WithLabel(label string) RateInput {
	i.Label = label
	return i
}

// AsRateInput returns the embedded plain rate input.
func (i InhibitInput) AsRateInput() RateInput {
	return i.RateInput
}

// IsInhibited reports whether an inhibitor is present.
func (i InhibitInput) IsInhibited() bool {
	return i.I > 0
}

// Copy returns a shallow copy safe for downstream mutation.
func (i RateInput) Copy() RateInput {
	return i
}
