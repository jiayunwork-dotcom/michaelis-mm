package io

import (
	"encoding/json"
	"io"

	"michaelis-mm/internal/model"
	"michaelis-mm/internal/report"
)

// WriteJSON encodes a value with indentation.
func WriteJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// WriteRateOutput writes a rate summary.
func WriteRateOutput(w io.Writer, s report.RateSummary) error {
	return WriteJSON(w, s)
}

// WriteInhibitOutput writes an inhibit summary.
func WriteInhibitOutput(w io.Writer, s report.InhibitSummary) error {
	return WriteJSON(w, s)
}

// WriteModelError writes a structured error body.
func WriteModelError(w io.Writer, err error) error {
	body := map[string]any{
		"error": map[string]any{
			"code":    model.Code(err),
			"message": err.Error(),
		},
	}
	return WriteJSON(w, body)
}

// WriteRateTable writes a human-readable rate table.
func WriteRateTable(w io.Writer, s report.RateSummary) error {
	t := &report.Table{}
	t.AddFloat("rate", s.V)
	t.AddFloat("saturation", s.Saturation)
	t.AddFloat("substrate (mM)", s.S)
	t.AddFloat("Km (mM)", s.Km)
	t.AddFloat("Vmax", s.Vmax)
	return t.Render(w)
}

// WriteInhibitTable writes a human-readable inhibit table.
func WriteInhibitTable(w io.Writer, s report.InhibitSummary) error {
	t := &report.Table{}
	t.AddFloat("rate", s.V)
	t.AddFloat("saturation", s.Saturation)
	t.AddFloat("Km_app (mM)", s.KmApp)
	t.AddFloat("Vmax_app", s.VmaxApp)
	t.AddFloat("substrate (mM)", s.S)
	t.AddFloat("inhibitor (mM)", s.I)
	t.AddFloat("Ki (mM)", s.Ki)
	return t.Render(w)
}
