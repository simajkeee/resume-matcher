package main

import (
	"fmt"
	"html/template"
	"net/http"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	// Parse the index template
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

func AnalyzeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	resume := r.FormValue("resume")
	jobDesc := r.FormValue("job_desc")

	if resume == "" || jobDesc == "" {
		// Return a nice HTMX-friendly error
		fmt.Fprint(w, `<div class="p-4 bg-yellow-50 text-yellow-800 rounded-lg">Please provide both a resume and a job description.</div>`)
		return
	}

	// Call Gemini
	result, err := AnalyzeResume(resume, jobDesc)
	if err != nil {
		// Log the full error for server-side debugging
		fmt.Printf("Analysis Error: %v\n", err)

		// Return friendly error to UI
		// If it's a key error, it will show up here which is helpful for the user setting it up.
		fmt.Fprintf(w, `<div class="p-8 text-center text-red-600 bg-red-50 rounded-xl border border-red-200">
            <h3 class="font-bold text-lg mb-2">Analysis Failed</h3>
            <p>%v</p>
        </div>`, err)
		return
	}

	// Parse the results mock template
	tmpl, err := template.ParseFiles("templates/results.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, result)
}
