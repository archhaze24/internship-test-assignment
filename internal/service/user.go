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

func (s *UserService) DeactivateTeamMembersWithReassignment(teamName string) (int64, int64, error) {
	exists, err := s.repo.TeamExists(teamName)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to check team existence: %w", err)
	}
	if !exists {
		return 0, 0, &ServiceError{Code: domain.ErrorNotFound, Message: "team not found"}
	}

	openPRs, err := s.repo.GetOpenPRsWithReviewersFromTeam(teamName)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get open PRs: %w", err)
	}

	type reassignmentInfo struct {
		prID            string
		oldReviewerID   string
		oldReviewerTeam string
	}
	reassignments := make([]reassignmentInfo, 0)

	for _, pr := range openPRs {
		// Находим ревьюверов из деактивируемой команды
		for _, reviewerID := range pr.AssignedReviewers {
			reviewer, err := s.repo.GetUserByID(reviewerID)
			if err != nil {
				continue
			}
			if reviewer.TeamName == teamName {
				reassignments = append(reassignments, reassignmentInfo{
					prID:            pr.PullRequestID,
					oldReviewerID:   reviewerID,
					oldReviewerTeam: reviewer.TeamName,
				})
			}
		}
	}

	// Выполняем переназначения для каждого ревьювера отдельно
	totalReassignments := int64(0)
	processedPRs := make(map[string]*domain.PullRequest)

	for _, reassign := range reassignments {
		// Получаем PR (кэшируем для оптимизации)
		pr, exists := processedPRs[reassign.prID]
		if !exists {
			var err error
			pr, err = s.repo.GetPR(reassign.prID)
			if err != nil {
				continue
			}
			processedPRs[reassign.prID] = pr
		}

		// Исключаем автора и других ревьюверов (но не того, кого заменяем)
		excludeIDs := []string{pr.AuthorID}
		for _, reviewerID := range pr.AssignedReviewers {
			// Исключаем только тех ревьюверов, которых не заменяем
			if reviewerID != reassign.oldReviewerID {
				excludeIDs = append(excludeIDs, reviewerID)
			}
		}

		// Находим кандидата для замены из команды ревьювера
		candidates, err := s.repo.GetActiveUsersByTeamExcluding(reassign.oldReviewerTeam, excludeIDs)
		if err != nil {
			return 0, 0, fmt.Errorf("failed to get replacement candidates: %w", err)
		}

		if len(candidates) > 0 {
			// Используем первого кандидата (уже отсортирован случайным образом)
			newReviewerID := candidates[0].UserID
			reassigned, err := s.repo.BulkReassignReviewers(reassign.prID, []string{reassign.oldReviewerID}, newReviewerID)
			if err != nil {
				return 0, 0, fmt.Errorf("failed to reassign reviewer: %w", err)
			}
			totalReassignments += reassigned
			// Обновляем кэш PR после переназначения
			pr, err = s.repo.GetPR(reassign.prID)
			if err == nil {
				processedPRs[reassign.prID] = pr
			}
		}
		// Если кандидатов нет, ревьювер остается деактивированным
	}

	deactivatedCount, err := s.repo.DeactivateTeamMembers(teamName)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to deactivate team members: %w", err)
	}

	return deactivatedCount, totalReassignments, nil
}
