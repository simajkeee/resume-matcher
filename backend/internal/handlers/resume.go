package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	hModels "resume-matcher/internal/handlers/models"
	"resume-matcher/internal/llm"
	"resume-matcher/internal/logger"
	"resume-matcher/internal/middleware"
	"resume-matcher/internal/models"
)

type ResumeHandler struct {
	userRepo models.UserRepository
}

func NewResumeHandler(userRepo models.UserRepository) *ResumeHandler {
	return &ResumeHandler{userRepo: userRepo}
}

func (h *ResumeHandler) AnalyzeHandler(w http.ResponseWriter, r *http.Request) {
	var req hModels.ResumeJobRequest
	contentType := r.Header.Get("Content-Type")
	if contentType == "application/json" {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}
	} else {
		req.Resume = r.FormValue("resume")
		req.JobDesc = r.FormValue("job_desc")
		req.CaptchaToken = r.FormValue("captcha_token")
	}

	if req.Resume == "" || req.JobDesc == "" {
		http.Error(w, "Missing resume or job description", http.StatusBadRequest)
		return
	}

	// Verify CAPTCHA before processing
	if !verifyCaptcha(w, r, req.CaptchaToken) {
		return
	}

	slog.InfoContext(r.Context(), "resume_analysis_started")

	// Check limit if user is authenticated
	if userID, ok := middleware.GetUserID(r); ok {
		allowed, err := h.userRepo.CheckAndIncrementAnalysisCount(userID)
		if err != nil {
			logger.Error(r.Context(), "limit_check_error", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		if !allowed {
			slog.WarnContext(r.Context(), "daily_limit_reached", slog.String("user_id", userID.String()))
			http.Error(w, "Daily analysis limit reached (5/day)", http.StatusForbidden)
			return
		}
	}

	// Call Gemini
	result, err := llm.AnalyzeResume(req.Resume, req.JobDesc)
	if err != nil {
		logger.Error(r.Context(), "resume_analysis_failed", err)
		// Return generic error to user to prevent internal detail leakage
		http.Error(w, "Analysis service is temporarily unavailable", http.StatusInternalServerError)
		return
	}

	slog.InfoContext(r.Context(), "resume_analysis_completion_success")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *ResumeHandler) OptimizeHandler(w http.ResponseWriter, r *http.Request) {
	var req hModels.ResumeJobRequest
	contentType := r.Header.Get("Content-Type")
	if contentType == "application/json" {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}
	} else {
		req.Resume = r.FormValue("resume")
		req.JobDesc = r.FormValue("job_desc")
		req.CaptchaToken = r.FormValue("captcha_token")
	}

	if req.Resume == "" || req.JobDesc == "" {
		http.Error(w, "Missing resume or job description", http.StatusBadRequest)
		return
	}

	// Verify CAPTCHA before processing
	if !verifyCaptcha(w, r, req.CaptchaToken) {
		return
	}

	slog.InfoContext(r.Context(), "resume_optimization_started")

	optimizedResume, err := llm.GenerateOptimizedResume(req.Resume, req.JobDesc)
	if err != nil {
		logger.Error(r.Context(), "resume_optimization_failed", err)
		http.Error(w, "Failed to generate optimized resume", http.StatusInternalServerError)
		return
	}

	slog.InfoContext(r.Context(), "resume_optimization_success")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"optimized_resume": optimizedResume,
	})
}
