package io

import (
	"encoding/json"
	"strings"
	"testing"

	"michaelis-mm/internal/model"
)

func TestLoadRateFileExample(t *testing.T) {
	in, err := LoadRateFile("../../example/hexokinase.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if in.Vmax <= 0 || in.Km <= 0 || in.S <= 0 {
		t.Errorf("example input not populated: %+v", in)
	}
}

func TestDecodeRateRequestMissingField(t *testing.T) {
	body := `{"vmax":10,"km":0.1}`
	_, err := DecodeRateRequest(strings.NewReader(body))
	if err == nil {
		t.Fatalf("expected missing-field error, got nil")
	}
	if !model.IsCode(err, model.CodeMissingField) {
		t.Errorf("expected code %q, got %q", model.CodeMissingField, model.Code(err))
	}
}

func TestDecodeInhibitRequest(t *testing.T) {
	body := `{"vmax":10,"km":0.1,"s":0.5,"i":0.2,"ki":0.05,"type":"competitive"}`
	in, err := DecodeInhibitRequest(strings.NewReader(body))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if in.I != 0.2 || in.Ki != 0.05 {
		t.Errorf("inhibitor fields wrong: %+v", in)
	}
}

func TestWriteJSONRoundTrip(t *testing.T) {
	var buf strings.Builder
	payload := map[string]float64{"v": 5}
	if err := WriteJSON(&buf, payload); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var decoded map[string]float64
	if err := json.Unmarshal([]byte(buf.String()), &decoded); err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if decoded["v"] != 5 {
		t.Errorf("decoded v = %g, want 5", decoded["v"])
	}
}

func TestDescribeInput(t *testing.T) {
	in := model.NewRateInput(10, 0.1, 0.5)
	if got := DescribeInput(in); got == "" {
		t.Errorf("description should not be empty")
	}
}
