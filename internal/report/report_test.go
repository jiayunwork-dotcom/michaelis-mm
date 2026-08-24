package report

import (
	"testing"

	"michaelis-mm/internal/model"
)

func TestBuildRateSummary(t *testing.T) {
	res := model.RateResult{V: 5, Saturation: 0.5, S: 0.1, Km: 0.1, Vmax: 10}
	s := BuildRate(res)
	if s.V != 5 || s.Saturation != 0.5 || s.Vmax != 10 {
		t.Errorf("summary fields wrong: %+v", s)
	}
}

func TestBuildInhibitSummary(t *testing.T) {
	res := model.InhibitResult{V: 3, Saturation: 0.3, KmApp: 0.3, VmaxApp: 10}
	s := BuildInhibit(res)
	if s.V != 3 || s.KmApp != 0.3 || s.VmaxApp != 10 {
		t.Errorf("summary fields wrong: %+v", s)
	}
}

func TestFormatNumber(t *testing.T) {
	if got := FormatNumber(0.1); got != "0.1" {
		t.Errorf("format = %q, want 0.1", got)
	}
}

func TestLabelFallback(t *testing.T) {
	if got := Label(""); got != "untitled" {
		t.Errorf("label = %q, want untitled", got)
	}
}
