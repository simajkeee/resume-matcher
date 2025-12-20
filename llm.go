package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

type AnalysisResult struct {
	Score           int      `json:"score"`
	MissingKeywords []string `json:"missing_keywords"`
	Suggestion      string   `json:"suggestion"`
	OriginalResume  string   `json:"-"`
	OriginalJobDesc string   `json:"-"`
}

func AnalyzeResume(resume, jobDesc string) (*AnalysisResult, error) {
	ollamaHost := os.Getenv("OLLAMA_HOST")
	if ollamaHost == "" {
		return nil, fmt.Errorf("OLLAMA_HOST environment variable is required")
	}
	return analyzeResumeOllama(resume, jobDesc, ollamaHost)
}

func GenerateOptimizedResume(resume, jobDesc string) (string, error) {
	ollamaHost := os.Getenv("OLLAMA_HOST")
	if ollamaHost == "" {
		return "", fmt.Errorf("OLLAMA_HOST environment variable is required")
	}
	return optimizeResumeOllama(resume, jobDesc, ollamaHost)
}

// OLLAMA IMPLEMENTATION

type kv map[string]interface{}

func analyzeResumeOllama(resume, jobDesc, host string) (*AnalysisResult, error) {
	model := os.Getenv("LLM_MODEL")
	if model == "" {
		model = "llama3.2"
	}

	prompt := fmt.Sprintf(`
You are an expert ATS (Applicant Tracking System) Scanner.
Your task is to compare the RESUME against the JOB DESCRIPTION to identify CRITICAL missing keywords.

JOB DESCRIPTION:
%s

RESUME:
%s

INSTRUCTIONS:
1. Identify technical skills, tools, and qualifications present in the JOB DESCRIPTION but COMPLETELY MISSING from the RESUME.
2. Do not hallucinate. Only list missing hard skills.
3. Calculate a Match Score (0-100) based on keyword coverage.
4. Provide a 1-sentence specific advice on how to improve the resume.

Output STRICT JSON:
{
  "score": <integer>,
  "missing_keywords": [<string>, <string>],
  "suggestion": "<string>"
}
`, jobDesc, resume)

	reqBody, _ := json.Marshal(kv{
		"model":  model,
		"prompt": prompt,
		"stream": false,
		"format": "json",
		"options": kv{
			"temperature": 0.1,  // Low temperature for factual extraction
			"num_ctx":     4096, // Ensure enough context window
		},
	})

	resp, err := http.Post(fmt.Sprintf("%s/api/generate", host), "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("ollama req failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("ollama error: %s", resp.Status)
	}

	var ollamaResp struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return nil, err
	}

	// Parse JSON output
	var result AnalysisResult
	cleaned := cleanJSON(ollamaResp.Response)
	if err := json.Unmarshal([]byte(cleaned), &result); err != nil {
		log.Printf("Raw LLM Response: %s", ollamaResp.Response)
		return nil, fmt.Errorf("failed to parse analysis json: %v", err)
	}

	result.OriginalResume = resume
	result.OriginalJobDesc = jobDesc
	return &result, nil
}

func optimizeResumeOllama(resume, jobDesc, host string) (string, error) {
	model := os.Getenv("LLM_MODEL")
	if model == "" {
		model = "llama3.2"
	}

	prompt := fmt.Sprintf(`
You are an expert Resume Writer.
Rewrite the resume to better match the job description.
Incorporating missing keywords.
Output ONLY the written resume text.

RESUME:
%s

JOB DESCRIPTION:
%s
`, resume, jobDesc)

	reqBody, _ := json.Marshal(kv{
		"model":  model,
		"prompt": prompt,
		"stream": false,
	})

	resp, err := http.Post(fmt.Sprintf("%s/api/generate", host), "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var ollamaResp struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", err
	}

	return ollamaResp.Response, nil
}

func cleanJSON(input string) string {
	input = strings.TrimSpace(input)
	input = strings.TrimPrefix(input, "```json")
	input = strings.TrimPrefix(input, "```")
	input = strings.TrimSuffix(input, "```")
	return input
}
