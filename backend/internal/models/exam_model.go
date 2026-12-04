package models

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ExamModel struct {
	Pool                    *pgxpool.Pool
	AppsScriptWebhookURL    string
	AppsScriptWebhookSecret string
}

type HoldError struct {
	Reason string
}

func (e *HoldError) Error() string {
	return e.Reason
}

func (m *ExamModel) ListExamRequests(ctx context.Context, userID string) ([]CoordinatorExamRequest, error) {
	rows, err := m.Pool.Query(ctx, `
		SELECT
			e.id, e.batch_name, e.exam_type, TO_CHAR(e.exam_date, 'YYYY-MM-DD'),
			e.sheet_name, e.target_count,
			COUNT(ec_all.id) FILTER (WHERE ec_all.rsvp_status IN ('SELECTED', 'INTERESTED')) AS filled_count,
			e.status,
			COALESCE(ec_me.rsvp_status, 'NONE') AS my_status,
			COALESCE(ec_me.slot_order, 0) AS my_slot_order
		FROM exams e
		LEFT JOIN exam_coordinators ec_all ON ec_all.exam_id = e.id
		LEFT JOIN exam_coordinators ec_me ON ec_me.exam_id = e.id AND ec_me.user_id = $1
		WHERE e.deleted_at IS NULL AND e.status IN ('OPEN', 'PUBLISHED', 'FULLY_STAFFED', 'SHARED')
		GROUP BY e.id, ec_me.rsvp_status, ec_me.slot_order
		ORDER BY e.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]CoordinatorExamRequest, 0)
	for rows.Next() {
		var item CoordinatorExamRequest
		if err := rows.Scan(
			&item.ID, &item.BatchName, &item.ExamType, &item.ExamDate,
			&item.SheetName, &item.TargetCount, &item.FilledCount,
			&item.Status, &item.MyStatus, &item.MySlotOrder,
		); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, nil
}

func (m *ExamModel) ExpressInterest(ctx context.Context, examID, userID string) (nextSlot int, fullyStaffed bool, err error) {
	var onHold bool
	var holdReason string
	if err := m.Pool.QueryRow(ctx, `
		SELECT on_hold, hold_reason FROM coordinator_applications WHERE user_id = $1
	`, userID).Scan(&onHold, &holdReason); err == nil && onHold {
		return 0, false, &HoldError{Reason: holdReason}
	}

	tx, err := m.Pool.Begin(ctx)
	if err != nil {
		return 0, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var sheetName, status string
	var targetCount int
	err = tx.QueryRow(ctx, `
		SELECT sheet_name, status, target_count
		FROM exams
		WHERE id = $1 AND deleted_at IS NULL
		FOR UPDATE
	`, examID).Scan(&sheetName, &status, &targetCount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, false, ErrNotFound
		}
		return 0, false, err
	}

	if status != "OPEN" && status != "PUBLISHED" {
		return 0, false, ErrSlotsFilled
	}

	var alreadyApplied bool
	_ = tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM exam_coordinators
			WHERE exam_id = $1 AND user_id = $2 AND rsvp_status IN ('SELECTED', 'INTERESTED')
		)
	`, examID, userID).Scan(&alreadyApplied)
	if alreadyApplied {
		return 0, false, ErrAlreadyApplied
	}

	var currentCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM exam_coordinators
		WHERE exam_id = $1 AND rsvp_status IN ('SELECTED', 'INTERESTED')
	`, examID).Scan(&currentCount); err != nil {
		return 0, false, err
	}

	if currentCount >= targetCount {
		_, _ = tx.Exec(ctx, `UPDATE exams SET status = 'FULLY_STAFFED', updated_at = NOW() WHERE id = $1`, examID)
		_ = tx.Commit(ctx)
		return 0, false, ErrSlotsFilled
	}

	nextSlot = currentCount + 1
	_, err = tx.Exec(ctx, `
		INSERT INTO exam_coordinators (exam_id, user_id, rsvp_status, slot_order)
		VALUES ($1, $2, 'INTERESTED', $3)
		ON CONFLICT (exam_id, user_id) DO UPDATE SET rsvp_status = 'INTERESTED', slot_order = $3
	`, examID, userID, nextSlot)
	if err != nil {
		return 0, false, err
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO activity_logs (user_id, action, details)
		VALUES ($1, 'EXAM_SLOT_ALLOCATED', $2)
	`, userID, "Allocated slot #"+strconv.Itoa(nextSlot)+" for "+sheetName)

	if nextSlot >= targetCount {
		fullyStaffed = true
		if _, err := tx.Exec(ctx, `
			UPDATE exams SET status = 'FULLY_STAFFED', updated_at = NOW() WHERE id = $1
		`, examID); err != nil {
			return 0, false, err
		}

		_, _ = tx.Exec(ctx, `
			INSERT INTO notifications (user_id, title, message)
			SELECT u.id, 'Exam Slots Filled', $1
			FROM users u
			JOIN coordinator_applications ca ON ca.user_id = u.id
			WHERE u.role = $2
				AND ca.status = $3
				AND ca.on_hold = FALSE
				AND NOT EXISTS (
					SELECT 1 FROM exam_coordinators ec
					WHERE ec.exam_id = $4 AND ec.user_id = u.id AND ec.rsvp_status IN ('SELECTED', 'INTERESTED')
				)
		`, "All "+strconv.Itoa(targetCount)+" coordinator slots for \""+sheetName+"\" have been filled. Applications are now closed.", RoleCoordinator, StatusApproved, examID)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, false, err
	}
	return nextSlot, fullyStaffed, nil
}

func (m *ExamModel) ListAll(ctx context.Context) ([]Exam, error) {
	rows, err := m.Pool.Query(ctx, `
		SELECT
			e.id, e.batch_id, e.batch_name, e.exam_type, TO_CHAR(e.exam_date, 'YYYY-MM-DD'),
			e.sheet_name, e.target_count,
			COUNT(ec.id) FILTER (WHERE ec.rsvp_status IN ('SELECTED', 'INTERESTED')) AS selected_count,
			e.spreadsheet_url, e.status, e.created_at
		FROM exams e
		LEFT JOIN exam_coordinators ec ON ec.exam_id = e.id
		WHERE e.deleted_at IS NULL
		GROUP BY e.id
		ORDER BY e.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	exams := make([]Exam, 0)
	for rows.Next() {
		var ex Exam
		if err := rows.Scan(
			&ex.ID, &ex.BatchID, &ex.BatchName, &ex.ExamType, &ex.ExamDate,
			&ex.SheetName, &ex.TargetCount, &ex.SelectedCount,
			&ex.SpreadsheetURL, &ex.Status, &ex.CreatedAt,
		); err != nil {
			return nil, err
		}
		exams = append(exams, ex)
	}
	return exams, nil
}

func (m *ExamModel) Create(ctx context.Context, batchName, examType, rawDate, sheetName string, targetCount int, adminID string) (Exam, error) {
	var batchID *string
	_ = m.Pool.QueryRow(ctx, `SELECT id FROM batches WHERE UPPER(batch_name) = $1`, batchName).Scan(&batchID)

	tx, err := m.Pool.Begin(ctx)
	if err != nil {
		return Exam{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var ex Exam
	err = tx.QueryRow(ctx, `
		INSERT INTO exams (batch_id, batch_name, exam_type, exam_date, sheet_name, target_count, status, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, 'OPEN', $7)
		RETURNING id, batch_id, batch_name, exam_type, TO_CHAR(exam_date, 'YYYY-MM-DD'), sheet_name, target_count, spreadsheet_url, status, created_at
	`, batchID, batchName, examType, rawDate, sheetName, targetCount, adminID).Scan(
		&ex.ID, &ex.BatchID, &ex.BatchName, &ex.ExamType, &ex.ExamDate,
		&ex.SheetName, &ex.TargetCount, &ex.SpreadsheetURL, &ex.Status, &ex.CreatedAt,
	)
	if err != nil {
		return ex, err
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message)
		SELECT u.id, 'New Exam Slot Open', $1
		FROM users u
		JOIN coordinator_applications ca ON ca.user_id = u.id
		WHERE u.role = $2 AND ca.status = $3 AND ca.on_hold = FALSE
	`, "Exam \""+sheetName+"\" needs "+strconv.Itoa(targetCount)+" coordinator(s). Mark yourself as Interested in the portal.", RoleCoordinator, StatusApproved)

	if err := tx.Commit(ctx); err != nil {
		return ex, err
	}
	return ex, nil
}

func (m *ExamModel) Publish(ctx context.Context, examID string) error {
	tag, err := m.Pool.Exec(ctx, `
		UPDATE exams SET status = 'PUBLISHED', updated_at = NOW()
		WHERE id = $1 AND status = 'OPEN' AND deleted_at IS NULL
	`, examID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (m *ExamModel) ListCoordinators(ctx context.Context, examID string) ([]ExamCoordinator, error) {
	rows, err := m.Pool.Query(ctx, `
		SELECT
			ec.id, ec.exam_id, ec.user_id, u.name, u.email, COALESCE(b.batch_name, ''),
			ec.rsvp_status, ec.slot_order, ec.access_granted, ec.granted_at,
			COALESCE(qs.name, ''),
			(
				SELECT COUNT(DISTINCT ec2.exam_id)
				FROM exam_coordinators ec2
				JOIN exams e2 ON e2.id = ec2.exam_id
				WHERE ec2.user_id = ec.user_id
					AND ec2.rsvp_status IN ('SELECTED', 'INTERESTED')
					AND e2.deleted_at IS NULL
			) AS exams_taken,
			(
				SELECT COUNT(*)
				FROM student_reviews sr
				WHERE sr.exam_id = ec.exam_id AND sr.coordinator_id = ec.user_id
			) AS students_assigned,
			(
				SELECT COUNT(*)
				FROM student_reviews sr
				WHERE sr.exam_id = ec.exam_id AND sr.coordinator_id = ec.user_id AND sr.status = 'COMPLETED'
			) AS students_completed
		FROM exam_coordinators ec
		JOIN users u ON u.id = ec.user_id
		LEFT JOIN batches b ON b.id = u.batch_id
		LEFT JOIN question_sets qs ON qs.id = ec.question_set_id
		WHERE ec.exam_id = $1
		ORDER BY CASE WHEN ec.slot_order > 0 THEN ec.slot_order ELSE 999999 END ASC, ec.created_at ASC
	`, examID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]ExamCoordinator, 0)
	for rows.Next() {
		var ec ExamCoordinator
		if err := rows.Scan(
			&ec.ID, &ec.ExamID, &ec.UserID, &ec.Name, &ec.Email, &ec.BatchName,
			&ec.RSVPStatus, &ec.SlotOrder, &ec.AccessGranted, &ec.GrantedAt,
			&ec.QuestionSetName, &ec.ExamsTaken, &ec.StudentsAssigned, &ec.StudentsCompleted,
		); err != nil {
			return nil, err
		}
		list = append(list, ec)
	}
	return list, nil
}

func (m *ExamModel) ToggleCoordinator(ctx context.Context, examID, userID string, selected bool) error {
	if selected {
		var status string
		var onHold bool
		var holdReason string
		err := m.Pool.QueryRow(ctx, `
			SELECT status, on_hold, hold_reason FROM coordinator_applications WHERE user_id = $1
		`, userID).Scan(&status, &onHold, &holdReason)
		if err != nil || status != StatusApproved {
			return ErrNotApproved
		}
		if onHold {
			return &HoldError{Reason: holdReason}
		}

		_, err = m.Pool.Exec(ctx, `
			INSERT INTO exam_coordinators (exam_id, user_id, rsvp_status)
			VALUES ($1, $2, 'SELECTED')
			ON CONFLICT (exam_id, user_id) DO UPDATE SET rsvp_status = 'SELECTED'
		`, examID, userID)
		return err
	}

	var granted bool
	_ = m.Pool.QueryRow(ctx, `
		SELECT access_granted FROM exam_coordinators WHERE exam_id = $1 AND user_id = $2
	`, examID, userID).Scan(&granted)
	if granted {
		return ErrAlreadyGranted
	}
	_, _ = m.Pool.Exec(ctx, `
		DELETE FROM exam_coordinators WHERE exam_id = $1 AND user_id = $2
	`, examID, userID)
	return nil
}

var ErrSheetURLRequired = errors.New("sheet url required")

type BridgeError struct {
	Message string
}

func (e *BridgeError) Error() string {
	return e.Message
}

func (m *ExamModel) ShareSheet(ctx context.Context, examID, sheetURL string) (finalURL string, grantedCount int64, err error) {
	tx, err := m.Pool.Begin(ctx)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var batchName, examType, sheetName, existingURL string
	err = tx.QueryRow(ctx, `
		SELECT batch_name, exam_type, sheet_name, spreadsheet_url FROM exams WHERE id = $1 AND deleted_at IS NULL
	`, examID).Scan(&batchName, &examType, &sheetName, &existingURL)
	if err != nil {
		return "", 0, ErrNotFound
	}

	if sheetURL == "" {
		sheetURL = existingURL
	}

	coordRows, err := tx.Query(ctx, `
		SELECT u.name, u.email
		FROM exam_coordinators ec
		JOIN users u ON u.id = ec.user_id
		WHERE ec.exam_id = $1 AND ec.rsvp_status IN ('SELECTED', 'INTERESTED') AND ec.access_granted = FALSE
	`, examID)
	if err != nil {
		return "", 0, err
	}
	type coordTarget struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	var targets []coordTarget
	for coordRows.Next() {
		var ct coordTarget
		if scanErr := coordRows.Scan(&ct.Name, &ct.Email); scanErr == nil {
			targets = append(targets, ct)
		}
	}
	coordRows.Close()

	if m.AppsScriptWebhookURL != "" {
		provisionedURL, bridgeErr := callAppsScriptBridge(
			m.AppsScriptWebhookURL,
			m.AppsScriptWebhookSecret,
			batchName,
			examType,
			sheetName,
			sheetURL,
			targets,
		)
		if bridgeErr != nil {
			return "", 0, &BridgeError{Message: bridgeErr.Error()}
		}
		if provisionedURL != "" {
			sheetURL = provisionedURL
		}
	} else if sheetURL == "" {
		return "", 0, ErrSheetURLRequired
	}

	tag, err := tx.Exec(ctx, `
		UPDATE exam_coordinators
		SET access_granted = TRUE, granted_at = NOW()
		WHERE exam_id = $1 AND rsvp_status IN ('SELECTED', 'INTERESTED') AND access_granted = FALSE
	`, examID)
	if err != nil {
		return "", 0, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE exams SET spreadsheet_url = $1, status = 'SHARED', updated_at = NOW() WHERE id = $2
	`, sheetURL, examID); err != nil {
		return "", 0, err
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message)
		SELECT user_id, 'Exam Sheet Shared', $2
		FROM exam_coordinators
		WHERE exam_id = $1 AND rsvp_status IN ('SELECTED', 'INTERESTED')
	`, examID, "You have been granted access to \""+sheetName+"\". Sheet URL: "+sheetURL)

	if err := tx.Commit(ctx); err != nil {
		return "", 0, err
	}

	return sheetURL, tag.RowsAffected(), nil
}

func (m *ExamModel) UpdateStatus(ctx context.Context, examID, status string) error {
	_, err := m.Pool.Exec(ctx, `UPDATE exams SET status = $1, updated_at = NOW() WHERE id = $2 AND deleted_at IS NULL`, status, examID)
	return err
}

func (m *ExamModel) Delete(ctx context.Context, examID string) error {
	tag, err := m.Pool.Exec(ctx, `UPDATE exams SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, examID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (m *ExamModel) ListLiveProgress(ctx context.Context) ([]LiveExamProgress, error) {
	examRows, err := m.Pool.Query(ctx, `
		SELECT
			e.id, e.sheet_name, e.batch_name, e.exam_type, TO_CHAR(e.exam_date, 'YYYY-MM-DD'),
			e.status, (e.exam_date = CURRENT_DATE) AS is_today,
			(SELECT COUNT(*) FROM exam_coordinators ec WHERE ec.exam_id = e.id AND ec.rsvp_status IN ('SELECTED', 'INTERESTED')) AS total_coords,
			(SELECT COUNT(*) FROM student_reviews sr WHERE sr.exam_id = e.id) AS total_students,
			(SELECT COUNT(*) FROM student_reviews sr WHERE sr.exam_id = e.id AND sr.status = 'COMPLETED') AS completed_students,
			(SELECT COUNT(*) FROM student_reviews sr WHERE sr.exam_id = e.id AND sr.status = 'PENDING') AS pending_students,
			(SELECT COUNT(*) FROM student_reviews sr WHERE sr.exam_id = e.id AND sr.meet_link <> '') AS meet_ready_students
		FROM exams e
		WHERE e.deleted_at IS NULL AND e.status <> 'COMPLETED'
		ORDER BY (e.exam_date = CURRENT_DATE) DESC, e.exam_date ASC, e.created_at DESC
	`)
	if err != nil {
		return nil, err
	}

	exams := make([]LiveExamProgress, 0)
	examIndex := make(map[string]int)
	for examRows.Next() {
		var item LiveExamProgress
		if err := examRows.Scan(
			&item.ExamID, &item.SheetName, &item.BatchName, &item.ExamType, &item.ExamDate,
			&item.Status, &item.IsToday,
			&item.TotalCoordinators, &item.TotalStudents, &item.CompletedStudents, &item.PendingStudents, &item.MeetReadyStudents,
		); err != nil {
			examRows.Close()
			return nil, err
		}
		item.Coordinators = make([]LiveExamCoordinatorProgress, 0)
		examIndex[item.ExamID] = len(exams)
		exams = append(exams, item)
	}
	examRows.Close()

	if len(exams) == 0 {
		return exams, nil
	}

	coordRows, err := m.Pool.Query(ctx, `
		SELECT
			ec.exam_id,
			u.id,
			u.name,
			u.email,
			COALESCE(qs.name, '') AS question_set_name,
			COALESCE(MAX(NULLIF(sr.meet_link, '')), '') AS meet_link,
			COUNT(sr.id) AS assigned_students,
			COUNT(sr.id) FILTER (WHERE sr.status = 'COMPLETED') AS completed_students,
			COUNT(sr.id) FILTER (WHERE sr.status = 'PENDING') AS pending_students
		FROM exam_coordinators ec
		JOIN exams e ON e.id = ec.exam_id
		JOIN users u ON u.id = ec.user_id
		LEFT JOIN question_sets qs ON qs.id = ec.question_set_id
		LEFT JOIN student_reviews sr ON sr.exam_id = ec.exam_id AND sr.coordinator_id = ec.user_id
		WHERE e.deleted_at IS NULL
			AND e.status <> 'COMPLETED'
			AND ec.rsvp_status IN ('SELECTED', 'INTERESTED')
		GROUP BY ec.exam_id, u.id, u.name, u.email, qs.name, ec.slot_order, ec.created_at
		ORDER BY CASE WHEN ec.slot_order > 0 THEN ec.slot_order ELSE 999999 END ASC, ec.created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer coordRows.Close()

	for coordRows.Next() {
		var examID string
		var cp LiveExamCoordinatorProgress
		if err := coordRows.Scan(
			&examID, &cp.CoordinatorID, &cp.CoordinatorName, &cp.CoordinatorEmail,
			&cp.QuestionSetName, &cp.MeetLink,
			&cp.AssignedStudents, &cp.CompletedStudents, &cp.PendingStudents,
		); err != nil {
			return nil, err
		}
		if idx, ok := examIndex[examID]; ok {
			exams[idx].Coordinators = append(exams[idx].Coordinators, cp)
		}
	}

	return exams, nil
}

func callAppsScriptBridge(webhookURL, secret, batchName, examType, sheetName, existingURL string, coordinators any) (string, error) {
	payload := map[string]any{
		"action":          "PROVISION_EXAM",
		"secret":          secret,
		"batch_name":      batchName,
		"exam_type":       examType,
		"sheet_name":      sheetName,
		"spreadsheet_url": existingURL,
		"coordinators":    coordinators,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Post(webhookURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result struct {
		OK             bool   `json:"ok"`
		SpreadsheetURL string `json:"spreadsheet_url"`
		Error          string `json:"error"`
	}
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return "", errors.New("unexpected response from Google Apps Script bridge")
	}
	if !result.OK {
		if result.Error != "" {
			return "", errors.New(result.Error)
		}
		return "", errors.New("Apps Script bridge returned failure")
	}
	return result.SpreadsheetURL, nil
}
