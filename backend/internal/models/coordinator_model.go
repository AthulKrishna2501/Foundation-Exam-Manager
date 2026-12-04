package models

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound         = errors.New("record not found")
	ErrAlreadyApplied   = errors.New("already applied")
	ErrSlotsFilled      = errors.New("all slots filled")
	ErrNotApproved      = errors.New("coordinator not approved")
	ErrAlreadyGranted   = errors.New("access already granted")
	ErrInvalidBatch     = errors.New("invalid or inactive batch")
	ErrNoCoordinators   = errors.New("no coordinators assigned")
)

type CoordinatorModel struct {
	Pool *pgxpool.Pool
}

func (m *CoordinatorModel) UnreadNotificationCount(ctx context.Context, userID string) int {
	var unreadCount int
	_ = m.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_read = FALSE
	`, userID).Scan(&unreadCount)
	return unreadCount
}

func (m *CoordinatorModel) RecentActivities(ctx context.Context, userID string, limit int) ([]ActivityLog, error) {
	actRows, err := m.Pool.Query(ctx, `
		SELECT id, action, details, created_at
		FROM activity_logs
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer actRows.Close()

	activities := make([]ActivityLog, 0)
	for actRows.Next() {
		var a ActivityLog
		if err := actRows.Scan(&a.ID, &a.Action, &a.Details, &a.CreatedAt); err != nil {
			return nil, err
		}
		activities = append(activities, a)
	}
	return activities, nil
}

func (m *CoordinatorModel) UpdateProfile(ctx context.Context, userID, name, batchID string) error {
	var batchExists bool
	err := m.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM batches WHERE id = $1 AND is_active = TRUE)`, batchID).Scan(&batchExists)
	if err != nil || !batchExists {
		return ErrInvalidBatch
	}

	_, err = m.Pool.Exec(ctx, `
		UPDATE users SET name = $1, batch_id = $2, updated_at = NOW() WHERE id = $3
	`, name, batchID, userID)
	if err != nil {
		return err
	}

	_, _ = m.Pool.Exec(ctx, `
		INSERT INTO activity_logs (user_id, action, details)
		VALUES ($1, 'PROFILE_UPDATED', 'Updated coordinator profile')
	`, userID)
	return nil
}

func (m *CoordinatorModel) ListNotifications(ctx context.Context, userID string) ([]Notification, error) {
	rows, err := m.Pool.Query(ctx, `
		SELECT id, title, message, is_read, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 50
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]Notification, 0)
	for rows.Next() {
		var n Notification
		if err := rows.Scan(&n.ID, &n.Title, &n.Message, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, nil
}

func (m *CoordinatorModel) MarkNotificationRead(ctx context.Context, notifID, userID string) error {
	tag, err := m.Pool.Exec(ctx, `
		UPDATE notifications SET is_read = TRUE WHERE id = $1 AND user_id = $2
	`, notifID, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (m *CoordinatorModel) AdminOverview(ctx context.Context) (AdminOverview, error) {
	var ov AdminOverview
	err := m.Pool.QueryRow(ctx, `
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE ca.status = 'APPROVED') AS approved,
			COUNT(*) FILTER (WHERE ca.status = 'PENDING') AS pending,
			COUNT(*) FILTER (WHERE ca.status = 'REJECTED') AS rejected,
			COUNT(*) FILTER (WHERE ca.on_hold = TRUE) AS on_hold
		FROM users u
		JOIN coordinator_applications ca ON ca.user_id = u.id
		WHERE u.role = $1
	`, RoleCoordinator).Scan(&ov.TotalCoordinators, &ov.Approved, &ov.Pending, &ov.Rejected, &ov.OnHold)
	if err != nil {
		return ov, err
	}

	_ = m.Pool.QueryRow(ctx, `
		SELECT
			COUNT(*) AS total_exams,
			COUNT(*) FILTER (WHERE status IN ('OPEN', 'PUBLISHED', 'READY_FOR_APPROVAL', 'FULLY_STAFFED')) AS active_exams,
			COUNT(*) FILTER (WHERE status IN ('SHARED', 'COMPLETED')) AS shared_exams
		FROM exams
		WHERE deleted_at IS NULL
	`).Scan(&ov.TotalExams, &ov.ActiveExams, &ov.SharedExams)

	return ov, nil
}

func (m *CoordinatorModel) ListAll(ctx context.Context, statusFilter, search string) ([]CoordinatorSummary, error) {
	rows, err := m.Pool.Query(ctx, `
		SELECT
			u.id, ca.id, u.name, u.email, u.phone, u.batch_id, COALESCE(b.batch_name, ''),
			ca.is_existing_coordinator, ca.status, ca.rejection_reason,
			ca.on_hold, ca.hold_reason,
			COALESCE(rev.name, ''), ca.reviewed_at, u.created_at
		FROM users u
		JOIN coordinator_applications ca ON ca.user_id = u.id
		LEFT JOIN batches b ON b.id = u.batch_id
		LEFT JOIN users rev ON rev.id = ca.reviewed_by
		WHERE u.role = $1
			AND ($2 = 'ALL' OR ca.status = $2)
			AND ($3 = '' OR LOWER(u.name) LIKE '%' || $3 || '%'
				OR LOWER(u.email) LIKE '%' || $3 || '%'
				OR u.phone LIKE '%' || $3 || '%'
				OR LOWER(COALESCE(b.batch_name, '')) LIKE '%' || $3 || '%')
		ORDER BY
			CASE ca.status WHEN 'PENDING' THEN 0 WHEN 'APPROVED' THEN 1 ELSE 2 END,
			u.created_at DESC
	`, RoleCoordinator, statusFilter, search)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]CoordinatorSummary, 0)
	for rows.Next() {
		var c CoordinatorSummary
		if err := rows.Scan(
			&c.ID, &c.ApplicationID, &c.Name, &c.Email, &c.Phone, &c.BatchID, &c.BatchName,
			&c.IsExistingCoordinator, &c.Status, &c.RejectionReason,
			&c.OnHold, &c.HoldReason,
			&c.ReviewedByName, &c.ReviewedAt, &c.CreatedAt,
		); err != nil {
			return nil, err
		}
		if c.IsExistingCoordinator {
			c.RegistrationType = "Existing Coordinator"
		} else {
			c.RegistrationType = "First-Time Applicant"
		}
		list = append(list, c)
	}
	return list, nil
}

func (m *CoordinatorModel) GetDetails(ctx context.Context, coordID string) (CoordinatorSummary, error) {
	var c CoordinatorSummary
	err := m.Pool.QueryRow(ctx, `
		SELECT
			u.id, ca.id, u.name, u.email, u.phone, u.batch_id, COALESCE(b.batch_name, ''),
			ca.is_existing_coordinator, ca.status, ca.rejection_reason,
			COALESCE(rev.name, ''), ca.reviewed_at, u.created_at
		FROM users u
		JOIN coordinator_applications ca ON ca.user_id = u.id
		LEFT JOIN batches b ON b.id = u.batch_id
		LEFT JOIN users rev ON rev.id = ca.reviewed_by
		WHERE u.id = $1 AND u.role = $2
	`, coordID, RoleCoordinator).Scan(
		&c.ID, &c.ApplicationID, &c.Name, &c.Email, &c.Phone, &c.BatchID, &c.BatchName,
		&c.IsExistingCoordinator, &c.Status, &c.RejectionReason,
		&c.ReviewedByName, &c.ReviewedAt, &c.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c, ErrNotFound
		}
		return c, err
	}
	if c.IsExistingCoordinator {
		c.RegistrationType = "Existing Coordinator"
	} else {
		c.RegistrationType = "First-Time Applicant"
	}
	return c, nil
}

func (m *CoordinatorModel) Approve(ctx context.Context, coordID, adminID string) error {
	tx, err := m.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE coordinator_applications
		SET status = $1, rejection_reason = '', reviewed_by = $2, reviewed_at = NOW(), updated_at = NOW()
		WHERE user_id = $3
	`, StatusApproved, adminID, coordID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message)
		VALUES ($1, 'Application Approved', 'Your coordinator request has been approved! You can now access the Coordinator Dashboard.')
	`, coordID)

	_, _ = tx.Exec(ctx, `
		INSERT INTO activity_logs (user_id, action, details)
		VALUES ($1, 'APPLICATION_APPROVED', 'Coordinator application approved by admin')
	`, coordID)

	return tx.Commit(ctx)
}

func (m *CoordinatorModel) Reject(ctx context.Context, coordID, adminID, reason string) error {
	tx, err := m.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE coordinator_applications
		SET status = $1, rejection_reason = $2, reviewed_by = $3, reviewed_at = NOW(), updated_at = NOW()
		WHERE user_id = $4
	`, StatusRejected, reason, adminID, coordID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message)
		VALUES ($1, 'Application Rejected', $2)
	`, coordID, "Your coordinator request was rejected. Reason: "+reason)

	_, _ = tx.Exec(ctx, `
		INSERT INTO activity_logs (user_id, action, details)
		VALUES ($1, 'APPLICATION_REJECTED', $2)
	`, coordID, "Rejected: "+reason)

	return tx.Commit(ctx)
}

func (m *CoordinatorModel) Hold(ctx context.Context, coordID, reason string) error {
	tag, err := m.Pool.Exec(ctx, `
		UPDATE coordinator_applications
		SET on_hold = TRUE, hold_reason = $1, updated_at = NOW()
		WHERE user_id = $2
	`, reason, coordID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	_, _ = m.Pool.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message)
		VALUES ($1, 'Account Placed On Hold', $2)
	`, coordID, "Your coordinator account has been placed on hold. Reason: "+reason)
	return nil
}

func (m *CoordinatorModel) Unhold(ctx context.Context, coordID string) error {
	tag, err := m.Pool.Exec(ctx, `
		UPDATE coordinator_applications
		SET on_hold = FALSE, hold_reason = '', updated_at = NOW()
		WHERE user_id = $1
	`, coordID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	_, _ = m.Pool.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message)
		VALUES ($1, 'Hold Removed', 'Your coordinator account hold has been lifted.')
	`, coordID)
	return nil
}
