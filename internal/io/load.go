package io

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"michaelis-mm/internal/model"
)

// RateRequest is the JSON shape accepted by the rate endpoint and CLI.
type RateRequest struct {
	Vmax  *float64 `json:"vmax"`
	Km    *float64 `json:"km"`
	S     *float64 `json:"s"`
	Label string   `json:"label,omitempty"`
}

// InhibitRequest is the JSON shape accepted by the inhibit endpoint.
type InhibitRequest struct {
	Vmax  *float64 `json:"vmax"`
	Km    *float64 `json:"km"`
	S     *float64 `json:"s"`
	I     *float64 `json:"i"`
	Ki    *float64 `json:"ki"`
	Type  string   `json:"type"`
	Label string   `json:"label,omitempty"`
}

// ToInput converts a validated rate request into a model input.
func (r RateRequest) ToInput() (model.RateInput, error) {
	req := []struct {
		name  string
		value *float64
	}{
		{"vmax", r.Vmax},
		{"km", r.Km},
		{"s", r.S},
	}
	var in model.RateInput
	for _, f := range req {
		if f.value == nil {
			return in, model.MissingField(f.name)
		}
	}
	in = model.NewRateInput(*r.Vmax, *r.Km, *r.S)
	in.Label = r.Label
	return in, nil
}

// ToInput converts a validated inhibit request into a model input.
func (r InhibitRequest) ToInput() (model.InhibitInput, error) {
	rateReq := RateRequest{
		Vmax:  r.Vmax,
		Km:    r.Km,
		S:     r.S,
		Label: r.Label,
	}
	rate, err := rateReq.ToInput()
	if err != nil {
		return model.InhibitInput{}, err
	}
	fields := []struct {
		name  string
		value *float64
	}{
		{"i", r.I},
		{"ki", r.Ki},
	}
	for _, f := range fields {
		if f.value == nil {
			return model.InhibitInput{}, model.MissingField(f.name)
		}
	}
	return model.InhibitInput{
		RateInput: rate,
		I:         *r.I,
		Ki:        *r.Ki,
		Type:      r.Type,
	}, nil
}

// DecodeRateRequest reads and converts a rate JSON body.
func DecodeRateRequest(r io.Reader) (model.RateInput, error) {
	var req RateRequest
	if err := json.NewDecoder(r).Decode(&req); err != nil {
		return model.RateInput{}, model.NewError(model.CodeInvalidJSON, err.Error())
	}
	return req.ToInput()
}

// DecodeInhibitRequest reads and converts an inhibit JSON body.
func DecodeInhibitRequest(r io.Reader) (model.InhibitInput, error) {
	var req InhibitRequest
	if err := json.NewDecoder(r).Decode(&req); err != nil {
		return model.InhibitInput{}, model.NewError(model.CodeInvalidJSON, err.Error())
	}
	return req.ToInput()
}

// LoadRateFile reads a rate request from disk.
func LoadRateFile(path string) (model.RateInput, error) {
	f, err := os.Open(path)
	if err != nil {
		return model.RateInput{}, err
	}
	defer f.Close()
	return DecodeRateRequest(f)
}

// LoadInhibitFile reads an inhibit request from disk.
func LoadInhibitFile(path string) (model.InhibitInput, error) {
	f, err := os.Open(path)
	if err != nil {
		return model.InhibitInput{}, err
	}
	defer f.Close()
	return DecodeInhibitRequest(f)
}

// ExamplePath returns the bundled hexokinase example.
func ExamplePath() string {
	return "example/hexokinase.json"
}

// DescribeInput formats the plain rate inputs.
func DescribeInput(in model.RateInput) string {
	return fmt.Sprintf("Vmax=%g Km=%g S=%g", in.Vmax, in.Km, in.S)
}
