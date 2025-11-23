package service

import (
	"fmt"

	"internship-test-assignment/internal/domain"
	"internship-test-assignment/internal/repository"
)

type StatsService struct {
	repo *repository.Repository
}

func NewStatsService(repo *repository.Repository) *StatsService {
	return &StatsService{repo: repo}
}

func (s *StatsService) GetStats() (*domain.StatsResponse, error) {
	userStats, err := s.repo.GetUserStats()
	if err != nil {
		return nil, fmt.Errorf("failed to get user stats: %w", err)
	}

	prStats, err := s.repo.GetPRStats()
	if err != nil {
		return nil, fmt.Errorf("failed to get PR stats: %w", err)
	}

	return &domain.StatsResponse{
		UsersStats: userStats,
		PRStats:    prStats,
	}, nil
}
