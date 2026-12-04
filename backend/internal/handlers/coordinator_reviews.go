package handlers

import (
	"net/http"
	"strings"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/httputil"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"
)

type updateMeetLinkRequest struct {
	MeetLink    string `json:"meet_link"`
	ApplyToExam bool   `json:"apply_to_exam"`
}

type evaluateReviewRequest struct {
	TheoryScore    int    `json:"theory_score"`
	PracticalScore int    `json:"practical_score"`
	Result         string `json:"result"`
	QuestionsAsked string `json:"questions_asked"`
	Feedback       string `json:"feedback"`
}

// ListMyReviews returns all student reviews assigned to the logged-in coordinator.
func (h *CoordinatorHandler) ListMyReviews(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())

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
		WHERE sr.coordinator_id = $1
		ORDER BY e.exam_date DESC, sr.status ASC, sr.student_name ASC
	`, user.ID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to load assigned reviews.")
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
			httputil.Error(w, http.StatusInternalServerError, "Failed to read assigned review.")
			return
		}
		reviews = append(reviews, sr)
	}

	httputil.JSON(w, http.StatusOK, map[string]any{"reviews": reviews})
}

// UpdateReviewMeetLink saves the Google Meet link for one review or all of this coordinator's students in the exam.
func (h *CoordinatorHandler) UpdateReviewMeetLink(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	reviewID := r.PathValue("id")
	if !validation.IsValidUUID(reviewID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid review ID.")
		return
	}

	var req updateMeetLinkRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	meetLink := validation.SanitizeText(req.MeetLink)
	if !strings.HasPrefix(meetLink, "https://meet.google.com/") && !strings.HasPrefix(meetLink, "http") {
		httputil.Error(w, http.StatusBadRequest, "Please enter a valid Google Meet link (https://meet.google.com/...).")
		return
	}

	ctx := r.Context()
	var examID string
	err := h.Pool.QueryRow(ctx, `
		SELECT exam_id FROM student_reviews WHERE id = $1 AND coordinator_id = $2
	`, reviewID, user.ID).Scan(&examID)
	if err != nil {
		httputil.Error(w, http.StatusNotFound, "Assigned student review not found.")
		return
	}

	if req.ApplyToExam {
		_, err = h.Pool.Exec(ctx, `
			UPDATE student_reviews SET meet_link = $1, updated_at = NOW()
			WHERE exam_id = $2 AND coordinator_id = $3
		`, meetLink, examID, user.ID)
	} else {
		_, err = h.Pool.Exec(ctx, `
			UPDATE student_reviews SET meet_link = $1, updated_at = NOW()
			WHERE id = $2 AND coordinator_id = $3
		`, meetLink, reviewID, user.ID)
	}
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to save Google Meet link.")
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]any{"meet_link": meetLink})
}

// EvaluateReview records Practical & Theory scores, Pass/Fail result, questions asked, and feedback.
func (h *CoordinatorHandler) EvaluateReview(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	reviewID := r.PathValue("id")
	if !validation.IsValidUUID(reviewID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid review ID.")
		return
	}

	var req evaluateReviewRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	result := strings.ToUpper(validation.SanitizeText(req.Result))
	if result != "PASS" && result != "FAIL" {
		httputil.Error(w, http.StatusBadRequest, "Result must be PASS or FAIL.")
		return
	}
	if req.TheoryScore < 0 || req.PracticalScore < 0 {
		httputil.Error(w, http.StatusBadRequest, "Scores cannot be negative.")
		return
	}

	questions := validation.SanitizeText(req.QuestionsAsked)
	feedback := validation.SanitizeText(req.Feedback)
	if questions == "" || feedback == "" {
		httputil.Error(w, http.StatusBadRequest, "Please record the questions asked and student feedback.")
		return
	}

	var studentName string
	err := h.Pool.QueryRow(r.Context(), `
		UPDATE student_reviews
		SET
			theory_score = $1,
			practical_score = $2,
			result = $3,
			questions_asked = $4,
			feedback = $5,
			status = 'COMPLETED',
			evaluated_at = NOW(),
			updated_at = NOW()
		WHERE id = $6 AND coordinator_id = $7
		RETURNING student_name
	`, req.TheoryScore, req.PracticalScore, result, questions, feedback, reviewID, user.ID).Scan(&studentName)
	if err != nil {
		httputil.Error(w, http.StatusNotFound, "Assigned student review not found.")
		return
	}

	_, _ = h.Pool.Exec(r.Context(), `
		INSERT INTO activity_logs (user_id, action, details)
		VALUES ($1, 'STUDENT_EVALUATED', $2)
	`, user.ID, "Evaluated "+studentName+" ("+result+")")

	httputil.JSON(w, http.StatusOK, map[string]string{
		"status": "COMPLETED",
		"result": result,
	})
}
