package handler

import (
	"encoding/json"
	"net/http"

	"internship-test-assignment/internal/domain"
)

func (h *Handler) AddTeam(w http.ResponseWriter, r *http.Request) {
	var team domain.Team
	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		h.writeError(w, http.StatusBadRequest, domain.ErrorNotFound, "invalid request body")
		return
	}

	if team.TeamName == "" {
		h.writeError(w, http.StatusBadRequest, domain.ErrorNotFound, "missing team_name")
		return
	}

	result, err := h.teamService.AddTeam(&team)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeJSON(w, http.StatusCreated, map[string]interface{}{
		"team": result,
	})
}

func (h *Handler) GetTeam(w http.ResponseWriter, r *http.Request) {
	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		h.writeError(w, http.StatusBadRequest, domain.ErrorNotFound, "missing team_name parameter")
		return
	}

	team, err := h.teamService.GetTeam(teamName)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, team)
}
