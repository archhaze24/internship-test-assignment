package service

import (
	"errors"
	"fmt"

	"internship-test-assignment/internal/domain"
	"internship-test-assignment/internal/repository"
)

type TeamService struct {
	repo *repository.Repository
}

func NewTeamService(repo *repository.Repository) *TeamService {
	return &TeamService{repo: repo}
}

func (s *TeamService) AddTeam(team *domain.Team) (*domain.Team, error) {
	err := s.repo.CreateTeamWithMembers(team)
	if err != nil {
		if errors.Is(err, repository.ErrTeamExists) {
			return nil, &ServiceError{Code: domain.ErrorTeamExists, Message: "team_name already exists"}
		}
		return nil, fmt.Errorf("failed to create team with members: %w", err)
	}

	result, err := s.repo.GetTeam(team.TeamName)
	if err != nil {
		return nil, fmt.Errorf("failed to get team: %w", err)
	}

	return result, nil
}

func (s *TeamService) GetTeam(teamName string) (*domain.Team, error) {
	exists, err := s.repo.TeamExists(teamName)
	if err != nil {
		return nil, fmt.Errorf("failed to check team existence: %w", err)
	}
	if !exists {
		return nil, &ServiceError{Code: domain.ErrorNotFound, Message: "team not found"}
	}

	team, err := s.repo.GetTeam(teamName)
	if err != nil {
		return nil, fmt.Errorf("failed to get team: %w", err)
	}

	return team, nil
}
