package handlers

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"unicode/utf8"

	"github.com/google/uuid"

	hModels "resume-matcher/internal/handlers/models"
	"resume-matcher/internal/llm"
	"resume-matcher/internal/logger"
	"resume-matcher/internal/middleware"
	"resume-matcher/internal/models"
)

type ResumeHandler struct {
	userRepo    models.UserRepository
	paymentRepo models.PaymentRepository
}

func NewResumeHandler(userRepo models.UserRepository, paymentRepo models.PaymentRepository) *ResumeHandler {
	return &ResumeHandler{
		userRepo:    userRepo,
		paymentRepo: paymentRepo,
	}
}

const (
	maxResumeLength  = 50000
	maxJobDescLength = 30000
)

func validateInputLengths(w http.ResponseWriter, r *http.Request, resume, jobDesc string) bool {
	resumeLen := utf8.RuneCountInString(resume)
	jobDescLen := utf8.RuneCountInString(jobDesc)

	if resumeLen > maxResumeLength {
		slog.WarnContext(r.Context(), "resume_exceeds_max_length",
			slog.Int("length", resumeLen),
			slog.Int("max_length", maxResumeLength),
		)
		http.Error(w, fmt.Sprintf("Resume exceeds maximum length of %d characters", maxResumeLength), http.StatusBadRequest)
		return false
	}
	if jobDescLen > maxJobDescLength {
		slog.WarnContext(r.Context(), "job_desc_exceeds_max_length",
			slog.Int("length", jobDescLen),
			slog.Int("max_length", maxJobDescLength),
		)
		http.Error(w, fmt.Sprintf("Job description exceeds maximum length of %d characters", maxJobDescLength), http.StatusBadRequest)
		return false
	}
	return true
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
	}

	if req.Resume == "" || req.JobDesc == "" {
		http.Error(w, "Missing resume or job description", http.StatusBadRequest)
		return
	}

	if !validateInputLengths(w, r, req.Resume, req.JobDesc) {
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
	var req hModels.OptimizeRequest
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

	if !validateInputLengths(w, r, req.Resume, req.JobDesc) {
		return
	}

	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Deduct Credit
	success, newBalance, err := h.userRepo.DeductCredit(userID)
	if err != nil {
		logger.Error(r.Context(), "credit_deduction_error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	if !success {
		slog.WarnContext(r.Context(), "insufficient_credits", slog.String("user_id", userID.String()))
		http.Error(w, "Insufficient credits. Please top up to continue.", http.StatusPaymentRequired)
		return
	}

	// Create operation ID for audit trail
	operationID := uuid.New().String()

	// Log credit usage
	h.paymentRepo.CreateCreditTransaction(
		userID,
		-1,
		"usage",
		operationID,
		"Resume optimization",
		int(newBalance),
	)

	slog.InfoContext(r.Context(), "resume_optimization_started",
		slog.String("user_id", userID.String()),
		slog.String("operation_id", operationID),
	)

	optimizedResume, err := llm.GenerateOptimizedResume(req.Resume, req.JobDesc, req.MissingKeywords)
	if err != nil {
		logger.Error(r.Context(), "resume_optimization_failed", err)

		// Refund credit on LLM failure
		refundBalance, refundErr := h.userRepo.RefundCredit(userID)
		if refundErr != nil {
			logger.Error(r.Context(), "credit_refund_failed", refundErr)
		} else {
			// Log the refund
			h.paymentRepo.CreateCreditTransaction(
				userID,
				1,
				"refund",
				operationID,
				fmt.Sprintf("Refund for failed optimization %s", operationID),
				int(refundBalance),
			)
			slog.InfoContext(r.Context(), "credit_refunded",
				slog.String("user_id", userID.String()),
				slog.String("operation_id", operationID),
			)
		}

		http.Error(w, "Failed to generate optimized resume", http.StatusInternalServerError)
		return
	}

	slog.InfoContext(r.Context(), "resume_optimization_success",
		slog.String("operation_id", operationID),
	)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"optimized_resume": optimizedResume,
	})
}
