package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func AnalyzeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// For JSON API, we might expect JSON body, but sticking to FormValue for simplicity or consistency if frontend sends FormData.
	// Let's assume frontend sends JSON or FormData. Nuxt useFetch usually sends JSON if body is object.
	// But let's support FormValue for minimal change, OR switch to JSON decoding.
	// Let's implement JSON decoding for cleaner API.

	var req struct {
		Resume  string `json:"resume"`
		JobDesc string `json:"job_desc"`
	}

	// Try parsing as JSON first
	contentType := r.Header.Get("Content-Type")
	if contentType == "application/json" {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}
	} else {
		// Fallback to FormValue (legacy support or if using FormData)
		req.Resume = r.FormValue("resume")
		req.JobDesc = r.FormValue("job_desc")
	}

	if req.Resume == "" || req.JobDesc == "" {
		http.Error(w, "Missing resume or job description", http.StatusBadRequest)
		return
	}

	// Call Gemini
	result, err := AnalyzeResume(req.Resume, req.JobDesc)
	if err != nil {
		log.Printf("Analysis Error: %v\n", err)
		http.Error(w, fmt.Sprintf("Analysis Failed: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func OptimizeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Resume  string `json:"resume"`
		JobDesc string `json:"job_desc"`
	}

	contentType := r.Header.Get("Content-Type")
	if contentType == "application/json" {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}
	} else {
		req.Resume = r.FormValue("resume")
		req.JobDesc = r.FormValue("job_desc")
	}

	if req.Resume == "" || req.JobDesc == "" {
		http.Error(w, "Missing resume or job description", http.StatusBadRequest)
		return
	}

	optimizedResume, err := GenerateOptimizedResume(req.Resume, req.JobDesc)
	if err != nil {
		log.Printf("Optimization Error: %v\n", err)
		http.Error(w, "Failed to generate optimized resume", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"optimized_resume": optimizedResume,
	})
}
