package api

import (
	stdio "io"

	ioio "michaelis-mm/internal/io"
	"michaelis-mm/internal/model"
)

// DecodeRateBody reads one rate request from an HTTP body.
func DecodeRateBody(r stdio.Reader) (model.RateInput, error) {
	return ioio.DecodeRateRequest(r)
}

// DecodeInhibitBody reads one inhibit request from an HTTP body.
func DecodeInhibitBody(r stdio.Reader) (model.InhibitInput, error) {
	return ioio.DecodeInhibitRequest(r)
}

// LimitBody caps request bodies at a defensible size.
func LimitBody(r stdio.Reader, max int64) stdio.Reader {
	return stdio.LimitReader(r, max)
}

// MaxBodySize is the accepted JSON request ceiling.
const MaxBodySize = 1 << 20
