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

func OptimizeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	resume := r.FormValue("resume")
	jobDesc := r.FormValue("job_desc")

	if resume == "" || jobDesc == "" {
		http.Error(w, "Missing resume or job description", http.StatusBadRequest)
		return
	}

	optimizedResume, err := GenerateOptimizedResume(resume, jobDesc)
	if err != nil {
		fmt.Printf("Optimization Error: %v\n", err)
		http.Error(w, "Failed to generate optimized resume", http.StatusInternalServerError)
		return
	}

	// Return just the HTML fragment for the optimized resume
	html := fmt.Sprintf(`
    <div class="bg-slate-50 rounded-xl p-6 border border-slate-200 animate-fade-in-up">
        <h3 class="text-lg font-semibold text-slate-800 mb-4 flex items-center">
            <svg class="w-5 h-5 mr-2 text-indigo-500" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"></path></svg>
            Optimized Resume Version
        </h3>
        <div class="bg-white p-4 rounded-lg border border-slate-200 text-slate-700 whitespace-pre-wrap font-mono text-sm leading-relaxed">%s</div>
    </div>`, optimizedResume)

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}
