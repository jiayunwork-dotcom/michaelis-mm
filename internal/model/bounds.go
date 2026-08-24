package model

// Bounds keeps kinetic quantities inside a defensive operating envelope.
type Bounds struct {
	MinPositive float64
	MaxVmax     float64
	MaxKm       float64
	MaxS        float64
	MaxI        float64
	MaxKi       float64
}

// DefaultBounds returns the standard defensive limits.
func DefaultBounds() Bounds {
	return Bounds{
		MinPositive: 1e-12,
		MaxVmax:     1e12,
		MaxKm:       1e6,
		MaxS:        1e6,
		MaxI:        1e6,
		MaxKi:       1e9,
	}
}

// CheckRate returns the first bound violation, if any.
func (b Bounds) CheckRate(in RateInput) error {
	if in.Vmax > b.MaxVmax {
		return NewError(CodeOutOfRange, "Vmax exceeds the supported operating bound").
			WithField("vmax", in.Vmax)
	}
	if in.Km > b.MaxKm {
		return NewError(CodeOutOfRange, "Km exceeds the supported operating bound").
			WithField("km", in.Km)
	}
	if in.S > b.MaxS {
		return NewError(CodeOutOfRange, "substrate concentration exceeds the supported operating bound").
			WithField("s", in.S)
	}
	return nil
}

// CheckInhibit returns the first inhibitor bound violation, if any.
func (b Bounds) CheckInhibit(in InhibitInput) error {
	if err := b.CheckRate(in.RateInput); err != nil {
		return err
	}
	if in.I > b.MaxI {
		return NewError(CodeOutOfRange, "inhibitor concentration exceeds the supported operating bound").
			WithField("i", in.I)
	}
	if in.Ki > b.MaxKi {
		return NewError(CodeOutOfRange, "Ki exceeds the supported operating bound").
			WithField("ki", in.Ki)
	}
	return nil
}

// Summary returns a human-readable operating envelope.
func (b Bounds) Summary() string {
	return "Vmax<=1e12 Km<=1e6 S<=1e6 I<=1e6 Ki<=1e9"
}
