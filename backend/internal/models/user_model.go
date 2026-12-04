package models

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserModel struct {
	Pool *pgxpool.Pool
}

func (m *UserModel) FetchProfile(ctx context.Context, userID string) (UserProfile, error) {
	var p UserProfile
	var batchName, status, rejectionReason *string
	var isExisting *bool

	err := m.Pool.QueryRow(ctx, `
		SELECT
			u.id, u.name, u.email, u.phone, u.batch_id, b.batch_name,
			u.role, ca.status, ca.is_existing_coordinator, ca.rejection_reason,
			ca.reviewed_at, u.created_at
		FROM users u
		LEFT JOIN batches b ON b.id = u.batch_id
		LEFT JOIN coordinator_applications ca ON ca.user_id = u.id
		WHERE u.id = $1
	`, userID).Scan(
		&p.ID, &p.Name, &p.Email, &p.Phone, &p.BatchID, &batchName,
		&p.Role, &status, &isExisting, &rejectionReason,
		&p.ReviewedAt, &p.CreatedAt,
	)
	if err != nil {
		return p, err
	}

	if batchName != nil {
		p.BatchName = *batchName
	}
	if status != nil {
		p.Status = *status
	}
	if isExisting != nil {
		p.IsExistingCoordinator = *isExisting
	}
	if rejectionReason != nil {
		p.RejectionReason = *rejectionReason
	}
	return p, nil
}

func (m *UserModel) ExistsByEmailOrPhone(ctx context.Context, email, phone string) (bool, error) {
	var exists bool
	err := m.Pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 OR phone = $2)
	`, email, phone).Scan(&exists)
	return exists, err
}

func (m *UserModel) FindAuthByEmail(ctx context.Context, email string) (id, role, passwordHash string, err error) {
	err = m.Pool.QueryRow(ctx, `
		SELECT id, role, password_hash FROM users WHERE email = $1
	`, email).Scan(&id, &role, &passwordHash)
	return
}

func (m *UserModel) CreateCoordinator(ctx context.Context, name, email, phone, batchID, passwordHash string, isExisting bool, appStatus, notifTitle, notifMsg string) (string, error) {
	tx, err := m.Pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID string
	err = tx.QueryRow(ctx, `
		INSERT INTO users (name, email, phone, batch_id, password_hash, role)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, name, email, phone, batchID, passwordHash, RoleCoordinator).Scan(&userID)
	if err != nil {
		return "", err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO coordinator_applications (user_id, is_existing_coordinator, status)
		VALUES ($1, $2, $3)
	`, userID, isExisting, appStatus)
	if err != nil {
		return "", err
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message)
		VALUES ($1, $2, $3)
	`, userID, notifTitle, notifMsg)

	_, _ = tx.Exec(ctx, `
		INSERT INTO activity_logs (user_id, action, details)
		VALUES ($1, $2, $3)
	`, userID, "ACCOUNT_CREATED", "Registered as coordinator ("+appStatus+")")

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return userID, nil
}

func (m *UserModel) LogActivity(ctx context.Context, userID, action, details string) {
	_, _ = m.Pool.Exec(ctx, `
		INSERT INTO activity_logs (user_id, action, details) VALUES ($1, $2, $3)
	`, userID, action, details)
}
