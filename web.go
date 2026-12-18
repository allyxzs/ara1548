package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type explainRequest struct {
	Scenarios []Scenario `json:"scenarios"`
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1548", "porta": 15480})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		reports, _ := ExplainAll(DemoScenarios())
		writeJSON(w, 200, map[string]any{"reports": reports, "disclaimer": disclaimer["en"]})
	})
	mux.HandleFunc("/api/explain", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var req explainRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid JSON"})
			return
		}
		reports, err := ExplainAll(req.Scenarios)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"reports": reports, "disclaimer": disclaimer["en"]})
	})
	return mux
}

func serve() error {
	fmt.Println("ARA 1548 Strike Rights Explainer at http://127.0.0.1:15480")
	return http.ListenAndServe("127.0.0.1:15480", handler())
}
