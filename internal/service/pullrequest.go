package service

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"internship-test-assignment/internal/domain"
	"internship-test-assignment/internal/repository"
)

type PullRequestService struct {
	repo *repository.Repository
}

func NewPullRequestService(repo *repository.Repository) *PullRequestService {
	return &PullRequestService{repo: repo}
}

func (s *PullRequestService) CreatePullRequest(prID, prName, authorID string) (*domain.PullRequest, error) {
	exists, err := s.repo.PRExists(prID)
	if err != nil {
		return nil, fmt.Errorf("failed to check PR existence: %w", err)
	}
	if exists {
		return nil, &ServiceError{Code: domain.ErrorPRExists, Message: "PR id already exists"}
	}

	author, err := s.repo.GetUserByID(authorID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &ServiceError{Code: domain.ErrorNotFound, Message: "author not found"}
		}
		return nil, fmt.Errorf("failed to get author: %w", err)
	}

	candidates, err := s.repo.GetActiveUsersByTeam(author.TeamName, authorID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active users by team: %w", err)
	}

	var reviewers []string
	maxReviewers := 2
	if len(candidates) < maxReviewers {
		maxReviewers = len(candidates)
	}

	// Кандидаты уже отсортированы случайным образом через RANDOM() в SQL
	for i := 0; i < maxReviewers; i++ {
		reviewers = append(reviewers, candidates[i].UserID)
	}

	now := time.Now()
	pr := &domain.PullRequest{
		PullRequestID:     prID,
		PullRequestName:   prName,
		AuthorID:          authorID,
		Status:            domain.StatusOpen,
		AssignedReviewers: reviewers,
		CreatedAt:         &now,
	}

	if err := s.repo.CreatePR(pr); err != nil {
		return nil, fmt.Errorf("failed to create PR: %w", err)
	}

	return pr, nil
}

func (s *PullRequestService) MergePullRequest(prID string) (*domain.PullRequest, error) {
	pr, err := s.repo.GetPR(prID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &ServiceError{Code: domain.ErrorNotFound, Message: "PR not found"}
		}
		return nil, fmt.Errorf("failed to get PR: %w", err)
	}

	if pr.Status == domain.StatusMerged {
		return pr, nil
	}

	if err := s.repo.UpdatePRStatus(prID, domain.StatusMerged); err != nil {
		return nil, fmt.Errorf("failed to update PR status: %w", err)
	}

	mergedPR, err := s.repo.GetPR(prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get merged PR: %w", err)
	}

	return mergedPR, nil
}

func (s *PullRequestService) ReassignReviewer(prID, oldReviewerID string) (*domain.PullRequest, string, error) {
	pr, err := s.repo.GetPR(prID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", &ServiceError{Code: domain.ErrorNotFound, Message: "PR not found"}
		}
		return nil, "", fmt.Errorf("failed to get PR: %w", err)
	}

	if pr.Status == domain.StatusMerged {
		return nil, "", &ServiceError{Code: domain.ErrorPRMerged, Message: "cannot reassign on merged PR"}
	}

	assigned, err := s.repo.IsReviewerAssigned(prID, oldReviewerID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to check reviewer assignment: %w", err)
	}
	if !assigned {
		return nil, "", &ServiceError{Code: domain.ErrorNotAssigned, Message: "reviewer is not assigned to this PR"}
	}

	oldReviewer, err := s.repo.GetUserByID(oldReviewerID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", &ServiceError{Code: domain.ErrorNotFound, Message: "reviewer not found"}
		}
		return nil, "", fmt.Errorf("failed to get reviewer: %w", err)
	}

	// Исключаем старого ревьюера, других ревьюеров этого PR и автора
	excludeIDs := []string{oldReviewerID, pr.AuthorID}
	for _, reviewerID := range pr.AssignedReviewers {
		if reviewerID != oldReviewerID {
			excludeIDs = append(excludeIDs, reviewerID)
		}
	}

	candidates, err := s.repo.GetActiveUsersByTeamExcluding(oldReviewer.TeamName, excludeIDs)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get active users by team: %w", err)
	}

	if len(candidates) == 0 {
		return nil, "", &ServiceError{Code: domain.ErrorNoCandidate, Message: "no active replacement candidate in team"}
	}

	// Кандидаты уже отсортированы случайным образом через RANDOM() в SQL
	newReviewerID := candidates[0].UserID

	if err := s.repo.ReassignReviewer(prID, oldReviewerID, newReviewerID); err != nil {
		if errors.Is(err, repository.ErrReviewerNotAssigned) {
			return nil, "", &ServiceError{Code: domain.ErrorNotAssigned, Message: "reviewer is not assigned to this PR"}
		}
		return nil, "", fmt.Errorf("failed to reassign reviewer: %w", err)
	}

	updatedPR, err := s.repo.GetPR(prID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get updated PR: %w", err)
	}

	return updatedPR, newReviewerID, nil
}
