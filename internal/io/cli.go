package io

import (
	"io"

	"michaelis-mm/internal/kinetics"
	"michaelis-mm/internal/model"
	"michaelis-mm/internal/report"
)

// RunRate computes a rate case from a JSON file.
func RunRate(path string, table bool, out io.Writer) error {
	in, err := LoadRateFile(path)
	if err != nil {
		return err
	}
	res, err := kinetics.ComputeRate(in)
	if err != nil {
		return err
	}
	summary := report.BuildRate(res)
	if table {
		return WriteRateTable(out, summary)
	}
	return WriteRateOutput(out, summary)
}

// RunInhibit computes an inhibition case from a JSON file.
func RunInhibit(path string, table bool, out io.Writer) error {
	in, err := LoadInhibitFile(path)
	if err != nil {
		return err
	}
	res, err := kinetics.ComputeInhibited(in)
	if err != nil {
		return err
	}
	summary := report.BuildInhibit(res)
	if table {
		return WriteInhibitTable(out, summary)
	}
	return WriteInhibitOutput(out, summary)
}

// BuildInputFromValues constructs a rate input from CLI flag values.
func BuildInputFromValues(vmax, km, s float64) (model.RateInput, error) {
	in := model.NewRateInput(vmax, km, s)
	if err := model.ValidateRate(in); err != nil {
		return model.RateInput{}, err
	}
	return in, nil
}

// BuildInhibitFromValues constructs an inhibit input from CLI flag values.
func BuildInhibitFromValues(vmax, km, s, i, ki float64) (model.InhibitInput, error) {
	in := model.InhibitInput{
		RateInput: model.NewRateInput(vmax, km, s),
		I:         i,
		Ki:        ki,
		Type:      "competitive",
	}
	if err := model.ValidateInhibit(in); err != nil {
		return model.InhibitInput{}, err
	}
	return in, nil
}
