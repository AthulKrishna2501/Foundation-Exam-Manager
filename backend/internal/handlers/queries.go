package handlers

import (
	"context"

	"coordinator-platform/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

func fetchUserProfile(ctx context.Context, pool *pgxpool.Pool, userID string) (models.UserProfile, error) {
	var p models.UserProfile
	var batchName, status, rejectionReason *string
	var isExisting *bool

	err := pool.QueryRow(ctx, `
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
