package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPIRateSuccess(t *testing.T) {
	mux := NewMux()
	body := `{"vmax":10,"km":0.1,"s":0.1}`
	req := httptest.NewRequest(http.MethodPost, "/api/rate", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("unexpected JSON error: %v", err)
	}
	if out["v"] == nil || out["saturation"] == nil {
		t.Errorf("response missing v or saturation: %v", out)
	}
}

func TestAPIInhibitSuccess(t *testing.T) {
	mux := NewMux()
	body := `{"vmax":10,"km":0.1,"s":0.5,"i":0.2,"ki":0.05,"type":"competitive"}`
	req := httptest.NewRequest(http.MethodPost, "/api/inhibit", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("unexpected JSON error: %v", err)
	}
	if out["km_app"] == nil || out["vmax_app"] == nil {
		t.Errorf("response missing km_app or vmax_app: %v", out)
	}
	if out["vmax_app"] != float64(10) {
		t.Errorf("vmax_app = %v, want 10", out["vmax_app"])
	}
}

func TestAPIInvalidInputErrorBody(t *testing.T) {
	mux := NewMux()
	body := `{"vmax":-1,"km":0.1,"s":0.1}`
	req := httptest.NewRequest(http.MethodPost, "/api/rate", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	var out ErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("unexpected JSON error: %v", err)
	}
	if out.Error.Code != "invalid_vmax" {
		t.Errorf("error code = %q, want invalid_vmax", out.Error.Code)
	}
}

func TestAPIInvalidTypeErrorBody(t *testing.T) {
	mux := NewMux()
	body := `{"vmax":10,"km":0.1,"s":0.5,"i":0.2,"ki":0.05,"type":"noncompetitive"}`
	req := httptest.NewRequest(http.MethodPost, "/api/inhibit", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	var out ErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("unexpected JSON error: %v", err)
	}
	if out.Error.Code != "invalid_type" {
		t.Errorf("error code = %q, want invalid_type", out.Error.Code)
	}
}

func TestAPIHealth(t *testing.T) {
	mux := NewMux()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}
