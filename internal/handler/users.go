package handler

import (
	"encoding/json"
	"net/http"

	"internship-test-assignment/internal/domain"
)

type SetUserActiveRequest struct {
	UserID   string `json:"user_id"`
	IsActive bool   `json:"is_active"`
}

func (h *Handler) SetUserActive(w http.ResponseWriter, r *http.Request) {
	var req SetUserActiveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, domain.ErrorNotFound, "invalid request body")
		return
	}

	if req.UserID == "" {
		h.writeError(w, http.StatusBadRequest, domain.ErrorNotFound, "missing user_id")
		return
	}

	user, err := h.userService.SetUserActive(req.UserID, req.IsActive)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"user": user,
	})
}

func (h *Handler) GetUserReviews(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		h.writeError(w, http.StatusBadRequest, domain.ErrorNotFound, "missing user_id parameter")
		return
	}

	prs, err := h.userService.GetUserReviews(userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"user_id":       userID,
		"pull_requests": prs,
	})
}

type DeactivateTeamRequest struct {
	TeamName string `json:"team_name"`
}

func (h *Handler) DeactivateTeamMembers(w http.ResponseWriter, r *http.Request) {
	var req DeactivateTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, domain.ErrorNotFound, "invalid request body")
		return
	}

	if req.TeamName == "" {
		h.writeError(w, http.StatusBadRequest, domain.ErrorNotFound, "missing team_name")
		return
	}

	deactivatedCount, reassignedCount, err := h.userService.DeactivateTeamMembersWithReassignment(req.TeamName)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"team_name":         req.TeamName,
		"deactivated_count": deactivatedCount,
		"reassigned_count":  reassignedCount,
	})
}
