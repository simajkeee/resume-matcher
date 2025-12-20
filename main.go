package main

import (
	"log"
	"net/http"
)

func main() {
	// Static file serving (if needed later for assets, currently using CDN)
	// fs := http.FileServer(http.Dir("./static"))
	// http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", HomeHandler)
	http.HandleFunc("/analyze", AnalyzeHandler)
	http.HandleFunc("/optimize", OptimizeHandler)

	log.Println("Server executing on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
