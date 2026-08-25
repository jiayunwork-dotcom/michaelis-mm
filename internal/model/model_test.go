package model

import "testing"

func TestValidateRejectsNonPositiveVmax(t *testing.T) {
	in := NewRateInput(0, 0.1, 0.5)
	err := ValidateRate(in)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !IsCode(err, CodeInvalidVmax) {
		t.Errorf("expected code %q, got %q", CodeInvalidVmax, Code(err))
	}
}

func TestValidateRejectsNegativeSubstrate(t *testing.T) {
	in := NewRateInput(10, 0.1, -1)
	err := ValidateRate(in)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !IsCode(err, CodeInvalidSubstrate) {
		t.Errorf("expected code %q, got %q", CodeInvalidSubstrate, Code(err))
	}
}

func TestValidateInhibitRejectsBadType(t *testing.T) {
	in := InhibitInput{
		RateInput: NewRateInput(10, 0.1, 0.5),
		I:         0.2,
		Ki:        0.05,
		Type:      "noncompetitive",
	}
	err := ValidateInhibit(in)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !IsCode(err, CodeInvalidType) {
		t.Errorf("expected code %q, got %q", CodeInvalidType, Code(err))
	}
}

func TestValidateInhibitAllowsZeroInhibitor(t *testing.T) {
	in := InhibitInput{
		RateInput: NewRateInput(10, 0.1, 0.5),
		I:         0,
		Ki:        0.05,
		Type:      "competitive",
	}
	if err := ValidateInhibit(in); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestMissingField(t *testing.T) {
	err := MissingField("vmax")
	if !IsCode(err, CodeMissingField) {
		t.Errorf("expected code %q, got %q", CodeMissingField, Code(err))
	}
}

func TestBoundsRejectHugeKm(t *testing.T) {
	in := NewRateInput(10, 2e6, 0.5)
	err := DefaultBounds().CheckRate(in)
	if err == nil {
		t.Fatalf("expected bounds error, got nil")
	}
}
