package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"internship-test-assignment/internal/domain"
	"internship-test-assignment/internal/repository"
	"internship-test-assignment/internal/service"
)

type Handler struct {
	teamService        *service.TeamService
	userService        *service.UserService
	pullRequestService *service.PullRequestService
	statsService       *service.StatsService
	repo               repository.DBHealthChecker
	logger             *slog.Logger
}

func New(
	teamService *service.TeamService,
	userService *service.UserService,
	pullRequestService *service.PullRequestService,
	statsService *service.StatsService,
	repo repository.DBHealthChecker,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		teamService:        teamService,
		userService:        userService,
		pullRequestService: pullRequestService,
		statsService:       statsService,
		repo:               repo,
		logger:             logger,
	}
}

func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	var serviceErr *service.ServiceError
	if errors.As(err, &serviceErr) {
		statusCode := http.StatusInternalServerError
		switch serviceErr.Code {
		case domain.ErrorTeamExists:
			statusCode = http.StatusBadRequest
		case domain.ErrorPRExists:
			statusCode = http.StatusConflict
		case domain.ErrorPRMerged, domain.ErrorNotAssigned, domain.ErrorNoCandidate:
			statusCode = http.StatusConflict
		case domain.ErrorNotFound:
			statusCode = http.StatusNotFound
		}
		h.writeError(w, statusCode, serviceErr.Code, serviceErr.Message)
		return
	}

	h.logger.Error("unhandled service error", "error", err)
	h.writeError(w, http.StatusInternalServerError, domain.ErrorInternal, "internal server error")
}

// Примечание: для ошибок валидации запросов (400) используется код ErrorNotFound,
// т.к. в openapi.yml нет специального кода ошибки для валидации запросов
func (h *Handler) writeError(w http.ResponseWriter, statusCode int, code domain.ErrorCode, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	response := domain.ErrorResponse{}
	response.Error.Code = code
	response.Error.Message = message
	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error("failed to encode error response", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("internal server error"))
	}
}

func (h *Handler) writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("failed to encode JSON response", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("internal server error"))
	}
}
