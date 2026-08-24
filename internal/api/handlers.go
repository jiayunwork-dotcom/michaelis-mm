package api

import (
	"net/http"

	"michaelis-mm/internal/kinetics"
	"michaelis-mm/internal/report"
)

// HandleRate computes the Michaelis-Menten rate for POST /api/rate.
func HandleRate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	in, err := DecodeRateBody(LimitBody(r.Body, MaxBodySize))
	if err != nil {
		writeError(w, err)
		return
	}
	res, err := kinetics.ComputeRate(in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report.BuildRate(res))
}

// HandleInhibit computes the competitive-inhibition rate for POST /api/inhibit.
func HandleInhibit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	in, err := DecodeInhibitBody(LimitBody(r.Body, MaxBodySize))
	if err != nil {
		writeError(w, err)
		return
	}
	res, err := kinetics.ComputeInhibited(in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report.BuildInhibit(res))
}

// HandleHealth reports that the service is running.
func HandleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"name":   "michaelis-mm",
	})
}

// HandleRoot describes the available enzyme-kinetics endpoints.
func HandleRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"service": "michaelis-mm",
		"endpoints": []string{
			"POST /api/rate",
			"POST /api/inhibit",
		},
	})
}

// NewRoutes registers every public route.
func NewRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", HandleRoot)
	mux.HandleFunc("/health", HandleHealth)
	mux.HandleFunc("/api/rate", HandleRate)
	mux.HandleFunc("/api/inhibit", HandleInhibit)
}
