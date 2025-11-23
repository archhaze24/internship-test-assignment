package handler

import (
	"encoding/json"
	"net/http"

	"internship-test-assignment/internal/domain"
)

type CreatePRRequest struct {
	PullRequestID   string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID        string `json:"author_id"`
}

type MergePRRequest struct {
	PullRequestID string `json:"pull_request_id"`
}

type ReassignReviewerRequest struct {
	PullRequestID string `json:"pull_request_id"`
	OldUserID     string `json:"old_user_id"`
}

func (h *Handler) CreatePullRequest(w http.ResponseWriter, r *http.Request) {
	var req CreatePRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, domain.ErrorNotFound, "invalid request body")
		return
	}

	if req.PullRequestID == "" || req.PullRequestName == "" || req.AuthorID == "" {
		h.writeError(w, http.StatusBadRequest, domain.ErrorNotFound, "missing required fields")
		return
	}

	pr, err := h.pullRequestService.CreatePullRequest(req.PullRequestID, req.PullRequestName, req.AuthorID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeJSON(w, http.StatusCreated, map[string]interface{}{
		"pr": pr,
	})
}

func (h *Handler) MergePullRequest(w http.ResponseWriter, r *http.Request) {
	var req MergePRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, domain.ErrorNotFound, "invalid request body")
		return
	}

	if req.PullRequestID == "" {
		h.writeError(w, http.StatusBadRequest, domain.ErrorNotFound, "missing pull_request_id")
		return
	}

	pr, err := h.pullRequestService.MergePullRequest(req.PullRequestID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"pr": pr,
	})
}

func (h *Handler) ReassignReviewer(w http.ResponseWriter, r *http.Request) {
	var req ReassignReviewerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, domain.ErrorNotFound, "invalid request body")
		return
	}

	if req.PullRequestID == "" || req.OldUserID == "" {
		h.writeError(w, http.StatusBadRequest, domain.ErrorNotFound, "missing required fields")
		return
	}

	pr, newReviewerID, err := h.pullRequestService.ReassignReviewer(req.PullRequestID, req.OldUserID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"pr":          pr,
		"replaced_by": newReviewerID,
	})
}
