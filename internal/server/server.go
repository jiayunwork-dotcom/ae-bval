package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"ae-bval/internal/ae"
	"ae-bval/internal/grfit"
)

type Config struct {
	Addr string
}

func ListenAndServe(cfg Config) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/fit", handleFit)
	mux.HandleFunc("/api/compare", handleCompare)
	mux.HandleFunc("/health", handleHealth)
	return http.ListenAndServe(cfg.Addr, mux)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

type fitRequest struct {
	Method string `json:"method"`
}

func handleFit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("read body: %v", err))
		return
	}

	eventSet, err := ae.ReadEventSet(bytes.NewReader(body))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("parse events: %v", err))
		return
	}
	if err := eventSet.RequireFitReady(); err != nil {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("validation: %v", err))
		return
	}

	method := r.URL.Query().Get("method")
	params := grfit.DefaultParams()
	if method == "lsq" {
		params = params.WithMethod(grfit.MethodLSQ)
	}

	result, err := grfit.Fit(eventSet, params)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("fit: %v", err))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result.ToMap())
}

func handleCompare(w http.ResponseWriter, r *http.Request) {
	if err := abortCompareContext(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("read body: %v", err))
		return
	}

	var req struct {
		A json.RawMessage `json:"a"`
		B json.RawMessage `json:"b"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid JSON: %v", err))
		return
	}

	setA, err := ae.ReadEventSet(bytes.NewReader(req.A))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("parse set a: %v", err))
		return
	}
	setB, err := ae.ReadEventSet(bytes.NewReader(req.B))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("parse set b: %v", err))
		return
	}

	params := grfit.DefaultParams()
	resA, err := grfit.Fit(setA, params)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("fit a: %v", err))
		return
	}
	resB, err := grfit.Fit(setB, params)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("fit b: %v", err))
		return
	}

	diff := grfit.Compare(resA, resB)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"a":         resA.ToMap(),
		"b":         resB.ToMap(),
		"direction": diff.Direction(),
		"delta_b":   diff.DeltaB,
	})
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
