package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"internship-test-assignment/internal/domain"

	_ "github.com/lib/pq"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrReviewerNotAssigned = errors.New("reviewer not assigned to PR")
	ErrTeamExists          = errors.New("team_name already exists")
)

// DBHealthChecker интерфейс для проверки здоровья БД
type DBHealthChecker interface {
	Ping() error
}

type Repository struct {
	db *sql.DB
}

func New(dsn string) (*Repository, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("database ping error: %w", err)
	}

	return &Repository{db: db}, nil
}

func (r *Repository) Close() error {
	return r.db.Close()
}

func (r *Repository) DB() *sql.DB {
	return r.db
}

// Ping проверяет подключение к БД
func (r *Repository) Ping() error {
	return r.db.Ping()
}

func (r *Repository) CreateTeamWithMembers(team *domain.Team) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var exists bool
	err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)", team.TeamName).Scan(&exists)
	if err != nil {
		return fmt.Errorf("failed to check team existence: %w", err)
	}
	if exists {
		return ErrTeamExists
	}

	_, err = tx.Exec("INSERT INTO teams (team_name) VALUES ($1)", team.TeamName)
	if err != nil {
		return fmt.Errorf("failed to create team: %w", err)
	}

	for _, member := range team.Members {
		_, err = tx.Exec(`
			INSERT INTO users (user_id, username, team_name, is_active)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (user_id) 
			DO UPDATE SET 
				username = EXCLUDED.username,
				team_name = EXCLUDED.team_name,
				is_active = EXCLUDED.is_active,
				updated_at = CURRENT_TIMESTAMP
		`, member.UserID, member.Username, team.TeamName, member.IsActive)
		if err != nil {
			return fmt.Errorf("failed to create or update user %s: %w", member.UserID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *Repository) TeamExists(teamName string) (bool, error) {
	var exists bool
	err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)", teamName).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check team existence: %w", err)
	}
	return exists, nil
}

func (r *Repository) GetTeam(teamName string) (*domain.Team, error) {
	rows, err := r.db.Query(`
		SELECT user_id, username, is_active
		FROM users
		WHERE team_name = $1
		ORDER BY user_id
	`, teamName)
	if err != nil {
		return nil, fmt.Errorf("failed to get team members: %w", err)
	}
	defer rows.Close()

	var members []domain.TeamMember
	for rows.Next() {
		var member domain.TeamMember
		if err := rows.Scan(&member.UserID, &member.Username, &member.IsActive); err != nil {
			return nil, fmt.Errorf("failed to scan team member: %w", err)
		}
		members = append(members, member)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating team members: %w", err)
	}

	return &domain.Team{
		TeamName: teamName,
		Members:  members,
	}, nil
}

func (r *Repository) CreateOrUpdateUser(user *domain.User) error {
	_, err := r.db.Exec(`
		INSERT INTO users (user_id, username, team_name, is_active)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) 
		DO UPDATE SET 
			username = EXCLUDED.username,
			team_name = EXCLUDED.team_name,
			is_active = EXCLUDED.is_active,
			updated_at = CURRENT_TIMESTAMP
	`, user.UserID, user.Username, user.TeamName, user.IsActive)
	if err != nil {
		return fmt.Errorf("failed to create or update user: %w", err)
	}
	return nil
}

func (r *Repository) GetUserByID(userID string) (*domain.User, error) {
	var user domain.User
	err := r.db.QueryRow(`
		SELECT user_id, username, team_name, is_active
		FROM users
		WHERE user_id = $1
	`, userID).Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

func (r *Repository) SetUserActive(userID string, isActive bool) error {
	result, err := r.db.Exec(`
		UPDATE users
		SET is_active = $1, updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $2
	`, isActive, userID)
	if err != nil {
		return fmt.Errorf("failed to update user active status: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *Repository) GetActiveUsersByTeam(teamName string, excludeUserID string) ([]domain.User, error) {
	rows, err := r.db.Query(`
		SELECT user_id, username, team_name, is_active
		FROM users
		WHERE team_name = $1 AND is_active = true AND user_id != $2
		ORDER BY RANDOM()
	`, teamName, excludeUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active users by team: %w", err)
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating users: %w", err)
	}

	return users, nil
}

func (r *Repository) GetActiveUsersByTeamExcluding(teamName string, excludeUserIDs []string) ([]domain.User, error) {
	if len(excludeUserIDs) == 0 {
		return r.GetActiveUsersByTeam(teamName, "")
	}

	query := `
		SELECT user_id, username, team_name, is_active
		FROM users
		WHERE team_name = $1 AND is_active = true`

	args := []interface{}{teamName}
	argIndex := 2

	for _, excludeID := range excludeUserIDs {
		query += fmt.Sprintf(" AND user_id != $%d", argIndex)
		args = append(args, excludeID)
		argIndex++
	}

	query += " ORDER BY RANDOM()"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get active users by team excluding: %w", err)
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating users: %w", err)
	}

	return users, nil
}

func (r *Repository) CreatePR(pr *domain.PullRequest) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	now := time.Now()
	_, err = tx.Exec(`
		INSERT INTO pull_requests (pull_request_id, pull_request_name, author_id, status, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, pr.PullRequestID, pr.PullRequestName, pr.AuthorID, pr.Status, now)
	if err != nil {
		return fmt.Errorf("failed to create PR: %w", err)
	}

	for _, reviewerID := range pr.AssignedReviewers {
		_, err = tx.Exec(`
			INSERT INTO pr_reviewers (pull_request_id, reviewer_id)
			VALUES ($1, $2)
		`, pr.PullRequestID, reviewerID)
		if err != nil {
			return fmt.Errorf("failed to assign reviewer: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *Repository) PRExists(prID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM pull_requests WHERE pull_request_id = $1)", prID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check PR existence: %w", err)
	}
	return exists, nil
}

func (r *Repository) GetPR(prID string) (*domain.PullRequest, error) {
	var pr domain.PullRequest
	var createdAt, mergedAt sql.NullTime

	err := r.db.QueryRow(`
		SELECT pull_request_id, pull_request_name, author_id, status, created_at, merged_at
		FROM pull_requests
		WHERE pull_request_id = $1
	`, prID).Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status, &createdAt, &mergedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get PR: %w", err)
	}

	if createdAt.Valid {
		pr.CreatedAt = &createdAt.Time
	}
	if mergedAt.Valid {
		pr.MergedAt = &mergedAt.Time
	}

	rows, err := r.db.Query(`
		SELECT reviewer_id
		FROM pr_reviewers
		WHERE pull_request_id = $1
		ORDER BY reviewer_id
	`, prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get reviewers: %w", err)
	}
	defer rows.Close()

	var reviewers []string
	for rows.Next() {
		var reviewerID string
		if err := rows.Scan(&reviewerID); err != nil {
			return nil, fmt.Errorf("failed to scan reviewer: %w", err)
		}
		reviewers = append(reviewers, reviewerID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating reviewers: %w", err)
	}

	pr.AssignedReviewers = reviewers
	return &pr, nil
}

func (r *Repository) UpdatePRStatus(prID string, status domain.PullRequestStatus) error {
	var err error
	if status == domain.StatusMerged {
		now := time.Now()
		_, err = r.db.Exec(`
			UPDATE pull_requests
			SET status = $1, merged_at = $2
			WHERE pull_request_id = $3
		`, status, now, prID)
	} else {
		_, err = r.db.Exec(`
			UPDATE pull_requests
			SET status = $1
			WHERE pull_request_id = $2
		`, status, prID)
	}
	if err != nil {
		return fmt.Errorf("failed to update PR status: %w", err)
	}
	return nil
}

func (r *Repository) GetPRsByReviewer(reviewerID string) ([]domain.PullRequestShort, error) {
	rows, err := r.db.Query(`
		SELECT pr.pull_request_id, pr.pull_request_name, pr.author_id, pr.status
		FROM pull_requests pr
		INNER JOIN pr_reviewers prr ON pr.pull_request_id = prr.pull_request_id
		WHERE prr.reviewer_id = $1
		ORDER BY pr.created_at DESC
	`, reviewerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PRs by reviewer: %w", err)
	}
	defer rows.Close()

	var prs []domain.PullRequestShort
	for rows.Next() {
		var pr domain.PullRequestShort
		if err := rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status); err != nil {
			return nil, fmt.Errorf("failed to scan PR: %w", err)
		}
		prs = append(prs, pr)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating PRs: %w", err)
	}

	return prs, nil
}

func (r *Repository) IsReviewerAssigned(prID, reviewerID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM pr_reviewers WHERE pull_request_id = $1 AND reviewer_id = $2)
	`, prID, reviewerID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check reviewer assignment: %w", err)
	}
	return exists, nil
}

func (r *Repository) ReassignReviewer(prID, oldReviewerID, newReviewerID string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.Exec(`
		UPDATE pr_reviewers
		SET reviewer_id = $1
		WHERE pull_request_id = $2 AND reviewer_id = $3
	`, newReviewerID, prID, oldReviewerID)
	if err != nil {
		return fmt.Errorf("failed to reassign reviewer: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return ErrReviewerNotAssigned
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *Repository) GetUserStats() ([]domain.UserStats, error) {
	rows, err := r.db.Query(`
		SELECT u.user_id, u.username, COUNT(prr.reviewer_id) as count
		FROM users u
		LEFT JOIN pr_reviewers prr ON u.user_id = prr.reviewer_id
		GROUP BY u.user_id, u.username
		ORDER BY count DESC, u.user_id
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to get user stats: %w", err)
	}
	defer rows.Close()

	var stats []domain.UserStats
	for rows.Next() {
		var stat domain.UserStats
		if err := rows.Scan(&stat.UserID, &stat.Username, &stat.Count); err != nil {
			return nil, fmt.Errorf("failed to scan user stat: %w", err)
		}
		stats = append(stats, stat)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating user stats: %w", err)
	}

	return stats, nil
}

func (r *Repository) GetPRStats() ([]domain.PRStats, error) {
	rows, err := r.db.Query(`
		SELECT pr.pull_request_id, pr.pull_request_name, COUNT(prr.reviewer_id) as count
		FROM pull_requests pr
		LEFT JOIN pr_reviewers prr ON pr.pull_request_id = prr.pull_request_id
		GROUP BY pr.pull_request_id, pr.pull_request_name
		ORDER BY count DESC, pr.pull_request_id
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to get PR stats: %w", err)
	}
	defer rows.Close()

	var stats []domain.PRStats
	for rows.Next() {
		var stat domain.PRStats
		if err := rows.Scan(&stat.PullRequestID, &stat.PullRequestName, &stat.Count); err != nil {
			return nil, fmt.Errorf("failed to scan PR stat: %w", err)
		}
		stats = append(stats, stat)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating PR stats: %w", err)
	}

	return stats, nil
}

func (r *Repository) GetOpenPRsWithReviewersFromTeam(teamName string) ([]*domain.PullRequest, error) {
	rows, err := r.db.Query(`
		SELECT DISTINCT pr.pull_request_id, pr.pull_request_name, pr.author_id, pr.status, pr.created_at, pr.merged_at
		FROM pull_requests pr
		INNER JOIN pr_reviewers prr ON pr.pull_request_id = prr.pull_request_id
		INNER JOIN users u ON prr.reviewer_id = u.user_id
		WHERE pr.status = 'OPEN' AND u.team_name = $1
		ORDER BY pr.pull_request_id
	`, teamName)
	if err != nil {
		return nil, fmt.Errorf("failed to get open PRs with reviewers from team: %w", err)
	}
	defer rows.Close()

	prMap := make(map[string]*domain.PullRequest)
	for rows.Next() {
		var pr domain.PullRequest
		var createdAt, mergedAt sql.NullTime
		if err := rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status, &createdAt, &mergedAt); err != nil {
			return nil, fmt.Errorf("failed to scan PR: %w", err)
		}
		if createdAt.Valid {
			pr.CreatedAt = &createdAt.Time
		}
		if mergedAt.Valid {
			pr.MergedAt = &mergedAt.Time
		}
		pr.AssignedReviewers = []string{}
		prMap[pr.PullRequestID] = &pr
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating PRs: %w", err)
	}

	if len(prMap) > 0 {
		prIDs := make([]string, 0, len(prMap))
		for prID := range prMap {
			prIDs = append(prIDs, prID)
		}

		placeholders := ""
		args := make([]interface{}, len(prIDs))
		for i, prID := range prIDs {
			if i > 0 {
				placeholders += ","
			}
			placeholders += fmt.Sprintf("$%d", i+1)
			args[i] = prID
		}

		reviewerRows, err := r.db.Query(fmt.Sprintf(`
			SELECT prr.pull_request_id, prr.reviewer_id
			FROM pr_reviewers prr
			WHERE prr.pull_request_id IN (%s)
			ORDER BY prr.pull_request_id, prr.reviewer_id
		`, placeholders), args...)
		if err != nil {
			return nil, fmt.Errorf("failed to get reviewers: %w", err)
		}
		defer reviewerRows.Close()

		for reviewerRows.Next() {
			var prID, reviewerID string
			if err := reviewerRows.Scan(&prID, &reviewerID); err != nil {
				return nil, fmt.Errorf("failed to scan reviewer: %w", err)
			}
			if pr, exists := prMap[prID]; exists {
				pr.AssignedReviewers = append(pr.AssignedReviewers, reviewerID)
			}
		}

		if err := reviewerRows.Err(); err != nil {
			return nil, fmt.Errorf("error iterating reviewers: %w", err)
		}
	}

	result := make([]*domain.PullRequest, 0, len(prMap))
	for _, pr := range prMap {
		result = append(result, pr)
	}

	return result, nil
}

func (r *Repository) DeactivateTeamMembers(teamName string) (int64, error) {
	result, err := r.db.Exec(`
		UPDATE users
		SET is_active = false, updated_at = CURRENT_TIMESTAMP
		WHERE team_name = $1 AND is_active = true
	`, teamName)
	if err != nil {
		return 0, fmt.Errorf("failed to deactivate team members: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}
	return rowsAffected, nil
}

func (r *Repository) BulkReassignReviewers(prID string, oldReviewerIDs []string, newReviewerID string) (int64, error) {
	if len(oldReviewerIDs) == 0 {
		return 0, nil
	}

	tx, err := r.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	placeholders := ""
	args := make([]interface{}, len(oldReviewerIDs)+2)
	args[0] = newReviewerID
	args[1] = prID
	for i, oldID := range oldReviewerIDs {
		if i > 0 {
			placeholders += ","
		}
		placeholders += fmt.Sprintf("$%d", i+3)
		args[i+2] = oldID
	}

	query := fmt.Sprintf(`
		UPDATE pr_reviewers
		SET reviewer_id = $1
		WHERE pull_request_id = $2 AND reviewer_id IN (%s)
	`, placeholders)

	result, err := tx.Exec(query, args...)
	if err != nil {
		return 0, fmt.Errorf("failed to bulk reassign reviewers: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return rowsAffected, nil
}
