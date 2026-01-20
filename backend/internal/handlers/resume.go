package handlers

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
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
	user, err := h.getUserById(w, r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	userID := user.ID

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

	lastAnalysisResult, err := user.GetLastAnalysisResult()
	if err != nil {
		logger.Error(r.Context(), "unmarshal_last_analysis_result_failed", err)
	}

	if lastAnalysisResult != nil && len(lastAnalysisResult.FormResume) > 0 && len(lastAnalysisResult.FormJobDescription) > 0 {
		if h.stringsAreEqual(lastAnalysisResult.FormResume, req.Resume) &&
			h.stringsAreEqual(lastAnalysisResult.FormJobDescription, req.JobDesc) {
			slog.InfoContext(r.Context(), "resume_analysis_skipped",
				slog.String("user_id", userID.String()),
			)

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(&llm.AnalysisResult{
				Score:           lastAnalysisResult.Score,
				MissingKeywords: lastAnalysisResult.MissingKeywords,
				Suggestion:      lastAnalysisResult.AISuggestion,
			})

			return
		}
	}

	slog.InfoContext(r.Context(), "resume_analysis_started",
		slog.String("user_id", userID.String()),
	)

	if err := h.userRepo.CheckVelocityLimit(userID); err != nil {
		if velErr, ok := err.(*models.VelocityLimitError); ok {
			slog.WarnContext(r.Context(), "velocity_limit_exceeded",
				slog.String("user_id", userID.String()),
				slog.Int("wait_seconds", velErr.WaitSeconds),
			)
			http.Error(w, fmt.Sprintf("Please wait %d seconds before next action", velErr.WaitSeconds), http.StatusTooManyRequests)
			return
		}
		logger.Error(r.Context(), "velocity_check_error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if err := h.userRepo.CheckDailyCap(userID); err != nil {
		if _, ok := err.(*models.DailyCapError); ok {
			slog.WarnContext(r.Context(), "daily_cap_reached",
				slog.String("user_id", userID.String()),
			)
			http.Error(w, "Daily action limit reached (100 actions per day)", http.StatusTooManyRequests)
			return
		}
		logger.Error(r.Context(), "daily_cap_check_error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	operationID := uuid.New().String()
	creditType := "unknown"

	success, remainingFree, err := h.userRepo.ConsumeFreeCredit(userID)
	if err != nil {
		logger.Error(r.Context(), "free_credit_consumption_error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if success {
		creditType = "free"
		slog.InfoContext(r.Context(), "credit_consumed",
			slog.String("user_id", userID.String()),
			slog.String("operation_id", operationID),
			slog.String("credit_type", "free"),
			slog.Uint64("amount", 1),
			slog.Uint64("remaining_free", uint64(remainingFree)),
		)
	} else {
		success, remainingTokens, err := h.userRepo.ConsumeTokens(userID, 1)
		if err != nil {
			logger.Error(r.Context(), "token_consumption_error", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		if !success {
			slog.WarnContext(r.Context(), "insufficient_credits",
				slog.String("user_id", userID.String()),
				slog.String("operation_id", operationID),
				slog.String("operation", "resume_analysis"),
				slog.Uint64("required_tokens", 1),
				slog.Uint64("available_tokens", 0),
			)
			http.Error(w, "Insufficient credits. Please purchase tokens to continue.", http.StatusPaymentRequired)
			return
		}

		creditType = "paid"

		if err := h.paymentRepo.CreateCreditTransaction(
			userID,
			-1,
			"usage",
			operationID,
			"Resume analysis",
			int(remainingTokens),
		); err != nil {
			logger.Error(r.Context(), "create_transaction_failed", err)
		}

		slog.InfoContext(r.Context(), "credit_consumed",
			slog.String("user_id", userID.String()),
			slog.String("operation_id", operationID),
			slog.String("credit_type", "paid"),
			slog.Uint64("amount", 1),
			slog.Uint64("remaining_tokens", uint64(remainingTokens)),
		)
	}

	if err := h.userRepo.IncrementActionCount(userID); err != nil {
		logger.Error(r.Context(), "increment_action_count_error", err)
	}

	result, err := llm.AnalyzeResume(req.Resume, req.JobDesc)
	if err != nil {
		logger.Error(r.Context(), "resume_analysis_failed", err)

		if creditType == "paid" {
			refundBalance, refundErr := h.userRepo.RefundCredit(userID)
			if refundErr != nil {
				logger.Error(r.Context(), "credit_refund_failed", refundErr)
			} else {
				if err := h.paymentRepo.CreateCreditTransaction(
					userID,
					1,
					"refund",
					operationID,
					fmt.Sprintf("Refund for failed analysis %s", operationID),
					int(refundBalance),
				); err != nil {
					logger.Error(r.Context(), "create_refund_transaction_failed", err)
				}

				slog.InfoContext(r.Context(), "credit_refunded",
					slog.String("user_id", userID.String()),
					slog.String("operation_id", operationID),
					slog.Uint64("new_balance", uint64(refundBalance)),
				)
			}
		}

		http.Error(w, "Analysis service is temporarily unavailable", http.StatusInternalServerError)
		return
	}

	if lastAnalysisResult == nil {
		lastAnalysisResult = &models.LastAnalysis{
			FormResume:         req.Resume,
			FormJobDescription: req.JobDesc,
			Score:              result.Score,
			MissingKeywords:    result.MissingKeywords,
			AISuggestion:       result.Suggestion,
			ReadyToOptimize:    true,
		}
	} else {
		lastAnalysisResult.FormResume = req.Resume
		lastAnalysisResult.FormJobDescription = req.JobDesc
		lastAnalysisResult.Score = result.Score
		lastAnalysisResult.MissingKeywords = result.MissingKeywords
		lastAnalysisResult.AISuggestion = result.Suggestion
		lastAnalysisResult.ReadyToOptimize = true
	}

	err = h.userRepo.UpdateLastAnalysis(userID, lastAnalysisResult)
	if err != nil {
		logger.Error(r.Context(), "update_last_analysis_failed", err)
	}

	slog.InfoContext(r.Context(), "resume_analysis_completion_success",
		slog.String("operation_id", operationID),
		slog.String("credit_type", creditType),
	)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *ResumeHandler) OptimizeHandler(w http.ResponseWriter, r *http.Request) {
	user, err := h.getUserById(w, r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	userID := user.ID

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

	lastAnalysisResult, err := user.GetLastAnalysisResult()
	if err != nil {
		logger.Error(r.Context(), "unmarshal_last_analysis_result_failed", err)
	}

	if lastAnalysisResult != nil && !lastAnalysisResult.ReadyToOptimize {
		slog.InfoContext(r.Context(), "resume_optimization_skipped")
		http.Error(w, "Resume can't be optimized. Run the analysis.", http.StatusBadRequest)
		return
	}

	slog.InfoContext(r.Context(), "resume_optimization_started",
		slog.String("user_id", userID.String()),
	)

	if err := h.userRepo.CheckVelocityLimit(userID); err != nil {
		if velErr, ok := err.(*models.VelocityLimitError); ok {
			slog.WarnContext(r.Context(), "velocity_limit_exceeded",
				slog.String("user_id", userID.String()),
				slog.Int("wait_seconds", velErr.WaitSeconds),
			)
			http.Error(w, fmt.Sprintf("Please wait %d seconds before next action", velErr.WaitSeconds), http.StatusTooManyRequests)
			return
		}
		logger.Error(r.Context(), "velocity_check_error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if err := h.userRepo.CheckDailyCap(userID); err != nil {
		if _, ok := err.(*models.DailyCapError); ok {
			slog.WarnContext(r.Context(), "daily_cap_reached",
				slog.String("user_id", userID.String()),
			)
			http.Error(w, "Daily action limit reached (100 actions per day)", http.StatusTooManyRequests)
			return
		}
		logger.Error(r.Context(), "daily_cap_check_error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	const optimizationCost = 5

	success, remainingTokens, err := h.userRepo.ConsumeTokens(userID, optimizationCost)
	if err != nil {
		logger.Error(r.Context(), "token_consumption_error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	operationID := uuid.New().String()

	if !success {
		slog.WarnContext(r.Context(), "insufficient_tokens",
			slog.String("user_id", userID.String()),
			slog.String("operation_id", operationID),
			slog.String("operation", "resume_optimization"),
			slog.Uint64("required_tokens", optimizationCost),
			slog.Uint64("available_tokens", 0),
		)
		http.Error(w, fmt.Sprintf("Insufficient tokens. Optimization requires %d tokens. Please purchase tokens to continue.", optimizationCost), http.StatusPaymentRequired)
		return
	}

	if err := h.paymentRepo.CreateCreditTransaction(
		userID,
		-optimizationCost,
		"usage",
		operationID,
		"Resume optimization",
		int(remainingTokens),
	); err != nil {
		logger.Error(r.Context(), "create_transaction_failed", err)
	}

	slog.InfoContext(r.Context(), "tokens_consumed",
		slog.String("user_id", userID.String()),
		slog.String("operation_id", operationID),
		slog.String("credit_type", "paid"),
		slog.Uint64("amount", optimizationCost),
		slog.Uint64("remaining_tokens", uint64(remainingTokens)),
	)

	if err := h.userRepo.IncrementActionCount(userID); err != nil {
		logger.Error(r.Context(), "increment_action_count_error", err)
	}

	optimizedResume, err := llm.GenerateOptimizedResume(req.Resume, req.JobDesc, req.MissingKeywords)
	if err != nil {
		logger.Error(r.Context(), "resume_optimization_failed", err)

		refundBalance, refundErr := h.userRepo.RefundTokens(userID, optimizationCost)
		if refundErr != nil {
			logger.Error(r.Context(), "token_refund_failed", refundErr)
		} else {
			if err := h.paymentRepo.CreateCreditTransaction(
				userID,
				int(optimizationCost),
				"refund",
				operationID,
				fmt.Sprintf("Refund for failed optimization %s", operationID),
				int(refundBalance),
			); err != nil {
				logger.Error(r.Context(), "create_refund_transaction_failed", err)
			}

			slog.InfoContext(r.Context(), "tokens_refunded",
				slog.String("user_id", userID.String()),
				slog.String("operation_id", operationID),
				slog.Uint64("amount", optimizationCost),
				slog.Uint64("new_balance", uint64(refundBalance)),
			)
		}

		http.Error(w, "Failed to generate optimized resume", http.StatusInternalServerError)
		return
	}

	if lastAnalysisResult != nil {
		lastAnalysisResult.OptimizedResume = optimizedResume
		lastAnalysisResult.ReadyToOptimize = false
		err = h.userRepo.UpdateLastAnalysis(userID, lastAnalysisResult)
		if err != nil {
			logger.Error(r.Context(), "update_last_analysis_failed", err)
		}
	}

	slog.InfoContext(r.Context(), "resume_optimization_success",
		slog.String("operation_id", operationID),
	)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"optimized_resume": optimizedResume,
	})
}

func (h *ResumeHandler) stringsAreEqual(str1, str2 string) bool {
	return h.hashString(str1) == h.hashString(str2)
}

func (h *ResumeHandler) hashString(str string) string {
	hs := sha256.Sum256([]byte(str))

	return fmt.Sprintf("%x", hs)
}

func (h *ResumeHandler) getUserById(w http.ResponseWriter, r *http.Request) (*models.User, error) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return nil, errors.New("unauthorized")
	}

	user, err := h.userRepo.GetUserByID(userID)
	if err != nil {
		logger.Error(r.Context(), "get_user_by_id_error", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)

		return nil, err
	}

	return user, nil
}
