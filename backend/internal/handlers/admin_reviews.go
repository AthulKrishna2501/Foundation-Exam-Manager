package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"coordinator-platform/internal/httputil"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"
)

type assignStudentsRequest struct {
	Students []string `json:"students"`
}

// AutoAssignStudents evenly distributes students round-robin across all assigned coordinators for an exam.
func (h *AdminHandler) AutoAssignStudents(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	var req assignStudentsRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	cleanStudents := make([]string, 0, len(req.Students))
	seen := make(map[string]bool)
	for _, s := range req.Students {
		name := validation.SanitizeText(s)
		key := strings.ToLower(name)
		if name != "" && !seen[key] {
			seen[key] = true
			cleanStudents = append(cleanStudents, name)
		}
	}
	if len(cleanStudents) == 0 {
		httputil.Error(w, http.StatusBadRequest, "Please provide at least one student name.")
		return
	}

	ctx := r.Context()
	var sheetName, batchName string
	err := h.Pool.QueryRow(ctx, `SELECT sheet_name, batch_name FROM exams WHERE id = $1`, examID).Scan(&sheetName, &batchName)
	if err != nil {
		httputil.Error(w, http.StatusNotFound, "Exam not found.")
		return
	}

	// Fetch assigned coordinators in slot order
	coordRows, err := h.Pool.Query(ctx, `
		SELECT user_id
		FROM exam_coordinators
		WHERE exam_id = $1 AND rsvp_status IN ('SELECTED', 'INTERESTED')
		ORDER BY CASE WHEN slot_order > 0 THEN slot_order ELSE 999999 END ASC, created_at ASC
	`, examID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to load exam coordinators.")
		return
	}
	var coordIDs []string
	for coordRows.Next() {
		var cid string
		if err := coordRows.Scan(&cid); err == nil {
			coordIDs = append(coordIDs, cid)
		}
	}
	coordRows.Close()

	if len(coordIDs) == 0 {
		httputil.Error(w, http.StatusBadRequest, "No coordinators are assigned to this exam yet.")
		return
	}

	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to start transaction.")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Offset round-robin by existing student count so subsequent batches of students stay balanced
	var existingCount int
	_ = tx.QueryRow(ctx, `SELECT COUNT(*) FROM student_reviews WHERE exam_id = $1`, examID).Scan(&existingCount)

	assignedCounts := make(map[string]int)
	inserted := 0

	for i, studentName := range cleanStudents {
		coordID := coordIDs[(existingCount+i)%len(coordIDs)]
		tag, err := tx.Exec(ctx, `
			INSERT INTO student_reviews (exam_id, coordinator_id, student_name, batch_name)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (exam_id, student_name) DO NOTHING
		`, examID, coordID, studentName, batchName)
		if err != nil {
			httputil.Error(w, http.StatusInternalServerError, "Failed to assign student: "+studentName)
			return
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
		httputil.Error(w, http.StatusInternalServerError, "Failed to save student assignments.")
		return
	}

	httputil.JSON(w, http.StatusCreated, map[string]any{
		"assigned_count": inserted,
		"coordinators":   len(coordIDs),
	})
}

// ListExamReviews returns all student reviews, Meet links, scores, and feedback for an exam.
func (h *AdminHandler) ListExamReviews(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	rows, err := h.Pool.Query(r.Context(), `
		SELECT
			sr.id, sr.exam_id, e.sheet_name, TO_CHAR(e.exam_date, 'YYYY-MM-DD'),
			sr.coordinator_id, u.name, u.email,
			sr.student_name, sr.batch_name, sr.meet_link,
			sr.theory_score, sr.practical_score, sr.result,
			sr.questions_asked, sr.feedback, sr.status, sr.evaluated_at, sr.created_at
		FROM student_reviews sr
		JOIN exams e ON e.id = sr.exam_id
		JOIN users u ON u.id = sr.coordinator_id
		WHERE sr.exam_id = $1
		ORDER BY u.name ASC, sr.student_name ASC
	`, examID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to load student reviews.")
		return
	}
	defer rows.Close()

	reviews := make([]models.StudentReview, 0)
	for rows.Next() {
		var sr models.StudentReview
		if err := rows.Scan(
			&sr.ID, &sr.ExamID, &sr.ExamName, &sr.ExamDate,
			&sr.CoordinatorID, &sr.CoordinatorName, &sr.CoordinatorEmail,
			&sr.StudentName, &sr.BatchName, &sr.MeetLink,
			&sr.TheoryScore, &sr.PracticalScore, &sr.Result,
			&sr.QuestionsAsked, &sr.Feedback, &sr.Status, &sr.EvaluatedAt, &sr.CreatedAt,
		); err != nil {
			httputil.Error(w, http.StatusInternalServerError, "Failed to read student review.")
			return
		}
		reviews = append(reviews, sr)
	}

	httputil.JSON(w, http.StatusOK, map[string]any{"reviews": reviews})
}
