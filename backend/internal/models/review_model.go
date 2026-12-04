package models

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ReviewModel struct {
	Pool *pgxpool.Pool
}

func (m *ReviewModel) AutoAssign(ctx context.Context, examID string, cleanStudents []string) (inserted int, coordCount int, err error) {
	var sheetName, batchName string
	err = m.Pool.QueryRow(ctx, `SELECT sheet_name, batch_name FROM exams WHERE id = $1 AND deleted_at IS NULL`, examID).Scan(&sheetName, &batchName)
	if err != nil {
		return 0, 0, ErrNotFound
	}

	coordRows, err := m.Pool.Query(ctx, `
		SELECT user_id
		FROM exam_coordinators
		WHERE exam_id = $1 AND rsvp_status IN ('SELECTED', 'INTERESTED')
		ORDER BY CASE WHEN slot_order > 0 THEN slot_order ELSE 999999 END ASC, created_at ASC
	`, examID)
	if err != nil {
		return 0, 0, err
	}
	var coordIDs []string
	for coordRows.Next() {
		var cid string
		if scanErr := coordRows.Scan(&cid); scanErr == nil {
			coordIDs = append(coordIDs, cid)
		}
	}
	coordRows.Close()

	if len(coordIDs) == 0 {
		return 0, 0, ErrNoCoordinators
	}

	tx, err := m.Pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var existingCount int
	_ = tx.QueryRow(ctx, `SELECT COUNT(*) FROM student_reviews WHERE exam_id = $1`, examID).Scan(&existingCount)

	assignedCounts := make(map[string]int)
	for i, studentName := range cleanStudents {
		coordID := coordIDs[(existingCount+i)%len(coordIDs)]
		tag, execErr := tx.Exec(ctx, `
			INSERT INTO student_reviews (exam_id, coordinator_id, student_name, batch_name)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (exam_id, student_name) DO NOTHING
		`, examID, coordID, studentName, batchName)
		if execErr != nil {
			return 0, 0, execErr
		}
		if tag.RowsAffected() > 0 {
			inserted++
			assignedCounts[coordID]++
		}
	}

	for cid, count := range assignedCounts {
		_, _ = tx.Exec(ctx, `
			INSERT INTO notifications (user_id, title, message)
			VALUES ($1, 'Students Assigned for Review', $2)
		`, cid, "You have been assigned "+strconv.Itoa(count)+" student(s) for \""+sheetName+"\". Please create and add your Google Meet link.")
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, 0, err
	}
	return inserted, len(coordIDs), nil
}

func (m *ReviewModel) ListByExam(ctx context.Context, examID string) ([]StudentReview, error) {
	rows, err := m.Pool.Query(ctx, `
		SELECT
			sr.id, sr.exam_id, e.sheet_name, TO_CHAR(e.exam_date, 'YYYY-MM-DD'),
			sr.coordinator_id, u.name, u.email,
			sr.student_name, sr.batch_name, sr.meet_link,
			sr.theory_score, sr.practical_score,
			sr.practical_start_time, sr.practical_end_time, sr.recording_link,
			sr.result, sr.questions_asked, sr.feedback, sr.status, sr.evaluated_at, sr.created_at
		FROM student_reviews sr
		JOIN exams e ON e.id = sr.exam_id
		JOIN users u ON u.id = sr.coordinator_id
		WHERE sr.exam_id = $1 AND e.deleted_at IS NULL
		ORDER BY u.name ASC, sr.student_name ASC
	`, examID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reviews := make([]StudentReview, 0)
	for rows.Next() {
		var sr StudentReview
		if err := rows.Scan(
			&sr.ID, &sr.ExamID, &sr.ExamName, &sr.ExamDate,
			&sr.CoordinatorID, &sr.CoordinatorName, &sr.CoordinatorEmail,
			&sr.StudentName, &sr.BatchName, &sr.MeetLink,
			&sr.TheoryScore, &sr.PracticalScore,
			&sr.PracticalStartTime, &sr.PracticalEndTime, &sr.RecordingLink,
			&sr.Result, &sr.QuestionsAsked, &sr.Feedback, &sr.Status, &sr.EvaluatedAt, &sr.CreatedAt,
		); err != nil {
			return nil, err
		}
		reviews = append(reviews, sr)
	}
	return reviews, nil
}

func (m *ReviewModel) ListByCoordinator(ctx context.Context, coordID string) ([]StudentReview, error) {
	rows, err := m.Pool.Query(ctx, `
		SELECT
			sr.id, sr.exam_id, e.sheet_name, TO_CHAR(e.exam_date, 'YYYY-MM-DD'),
			sr.coordinator_id, u.name, u.email,
			sr.student_name, sr.batch_name, sr.meet_link,
			sr.theory_score, sr.practical_score,
			sr.practical_start_time, sr.practical_end_time, sr.recording_link,
			sr.result, sr.questions_asked, sr.feedback, sr.status, sr.evaluated_at, sr.created_at
		FROM student_reviews sr
		JOIN exams e ON e.id = sr.exam_id
		JOIN users u ON u.id = sr.coordinator_id
		WHERE sr.coordinator_id = $1 AND e.deleted_at IS NULL
		ORDER BY e.exam_date DESC, sr.status ASC, sr.student_name ASC
	`, coordID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reviews := make([]StudentReview, 0)
	for rows.Next() {
		var sr StudentReview
		if err := rows.Scan(
			&sr.ID, &sr.ExamID, &sr.ExamName, &sr.ExamDate,
			&sr.CoordinatorID, &sr.CoordinatorName, &sr.CoordinatorEmail,
			&sr.StudentName, &sr.BatchName, &sr.MeetLink,
			&sr.TheoryScore, &sr.PracticalScore,
			&sr.PracticalStartTime, &sr.PracticalEndTime, &sr.RecordingLink,
			&sr.Result, &sr.QuestionsAsked, &sr.Feedback, &sr.Status, &sr.EvaluatedAt, &sr.CreatedAt,
		); err != nil {
			return nil, err
		}
		reviews = append(reviews, sr)
	}
	return reviews, nil
}

func (m *ReviewModel) UpdateMeetLink(ctx context.Context, reviewID, coordID, meetLink string, applyToExam bool) error {
	var examID string
	err := m.Pool.QueryRow(ctx, `
		SELECT exam_id FROM student_reviews WHERE id = $1 AND coordinator_id = $2
	`, reviewID, coordID).Scan(&examID)
	if err != nil {
		return ErrNotFound
	}

	if applyToExam {
		_, err = m.Pool.Exec(ctx, `
			UPDATE student_reviews SET meet_link = $1, updated_at = NOW()
			WHERE exam_id = $2 AND coordinator_id = $3
		`, meetLink, examID, coordID)
	} else {
		_, err = m.Pool.Exec(ctx, `
			UPDATE student_reviews SET meet_link = $1, updated_at = NOW()
			WHERE id = $2 AND coordinator_id = $3
		`, meetLink, reviewID, coordID)
	}
	return err
}

func (m *ReviewModel) Evaluate(ctx context.Context, reviewID, coordID string, theoryScore, practicalScore int, practicalStartTime, practicalEndTime, recordingLink, result, questions, feedback string) error {
	var studentName string
	err := m.Pool.QueryRow(ctx, `
		UPDATE student_reviews
		SET
			theory_score = $1,
			practical_score = $2,
			practical_start_time = $3,
			practical_end_time = $4,
			recording_link = $5,
			result = $6,
			questions_asked = $7,
			feedback = $8,
			status = 'COMPLETED',
			evaluated_at = NOW(),
			updated_at = NOW()
		WHERE id = $9 AND coordinator_id = $10
		RETURNING student_name
	`, theoryScore, practicalScore, practicalStartTime, practicalEndTime, recordingLink, result, questions, feedback, reviewID, coordID).Scan(&studentName)
	if err != nil {
		return ErrNotFound
	}

	_, _ = m.Pool.Exec(ctx, `
		INSERT INTO activity_logs (user_id, action, details)
		VALUES ($1, 'STUDENT_EVALUATED', $2)
	`, coordID, "Evaluated "+studentName+" ("+result+")")
	return nil
}

func (m *ReviewModel) AdminUpdate(
	ctx context.Context,
	reviewID, coordinatorID, studentName, meetLink string,
	theoryScore, practicalScore *int,
	practicalStartTime, practicalEndTime, recordingLink, result, questionsAsked, feedback, status string,
) error {
	tag, err := m.Pool.Exec(ctx, `
		UPDATE student_reviews
		SET
			coordinator_id = $1,
			student_name = $2,
			meet_link = $3,
			theory_score = $4,
			practical_score = $5,
			practical_start_time = $6,
			practical_end_time = $7,
			recording_link = $8,
			result = $9,
			questions_asked = $10,
			feedback = $11,
			status = $12,
			evaluated_at = CASE WHEN $12 = 'COMPLETED' THEN COALESCE(evaluated_at, NOW()) ELSE NULL END,
			updated_at = NOW()
		WHERE id = $13
	`,
		coordinatorID, studentName, meetLink,
		theoryScore, practicalScore,
		practicalStartTime, practicalEndTime, recordingLink,
		result, questionsAsked, feedback, status, reviewID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (m *ReviewModel) Delete(ctx context.Context, reviewID string) error {
	tag, err := m.Pool.Exec(ctx, `DELETE FROM student_reviews WHERE id = $1`, reviewID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
