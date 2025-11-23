package service

import (
	"database/sql"
	"errors"
	"fmt"

	"internship-test-assignment/internal/domain"
	"internship-test-assignment/internal/repository"
)

type UserService struct {
	repo *repository.Repository
}

func NewUserService(repo *repository.Repository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) SetUserActive(userID string, isActive bool) (*domain.User, error) {
	if err := s.repo.SetUserActive(userID, isActive); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, &ServiceError{Code: domain.ErrorNotFound, Message: "user not found"}
		}
		return nil, fmt.Errorf("failed to set user active status: %w", err)
	}

	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &ServiceError{Code: domain.ErrorNotFound, Message: "user not found"}
		}
		return nil, fmt.Errorf("failed to get updated user: %w", err)
	}

	return user, nil
}

func (s *UserService) GetUserReviews(userID string) ([]domain.PullRequestShort, error) {
	_, err := s.repo.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &ServiceError{Code: domain.ErrorNotFound, Message: "user not found"}
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	prs, err := s.repo.GetPRsByReviewer(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PRs by reviewer: %w", err)
	}

	return prs, nil
}
