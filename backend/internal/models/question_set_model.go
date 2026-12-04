package models

import (
	"context"
	"encoding/json"
	"math/rand/v2"

	"github.com/jackc/pgx/v5/pgxpool"
)

type QuestionSetModel struct {
	Pool *pgxpool.Pool
}

func (m *QuestionSetModel) ListPaginated(ctx context.Context, page, limit int) ([]QuestionSet, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 6
	}
	if limit > 50 {
		limit = 50
	}
	offset := (page - 1) * limit

	var total int
	if err := m.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM question_sets`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := m.Pool.Query(ctx, `
		SELECT id, name, questions, created_at, updated_at
		FROM question_sets
		ORDER BY
			COALESCE(NULLIF(regexp_replace(name, '[^0-9]', '', 'g'), ''), '999999')::int ASC,
			name ASC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	sets := make([]QuestionSet, 0)
	for rows.Next() {
		var qs QuestionSet
		var rawJSON []byte
		if err := rows.Scan(&qs.ID, &qs.Name, &rawJSON, &qs.CreatedAt, &qs.UpdatedAt); err != nil {
			return nil, 0, err
		}
		_ = json.Unmarshal(rawJSON, &qs.Questions)
		if qs.Questions == nil {
			qs.Questions = []string{}
		}
		sets = append(sets, qs)
	}
	return sets, total, nil
}

func (m *QuestionSetModel) ListAll(ctx context.Context) ([]QuestionSet, error) {
	rows, err := m.Pool.Query(ctx, `
		SELECT id, name, questions, created_at, updated_at
		FROM question_sets
		ORDER BY
			COALESCE(NULLIF(regexp_replace(name, '[^0-9]', '', 'g'), ''), '999999')::int ASC,
			name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sets := make([]QuestionSet, 0)
	for rows.Next() {
		var qs QuestionSet
		var rawJSON []byte
		if err := rows.Scan(&qs.ID, &qs.Name, &rawJSON, &qs.CreatedAt, &qs.UpdatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(rawJSON, &qs.Questions)
		if qs.Questions == nil {
			qs.Questions = []string{}
		}
		sets = append(sets, qs)
	}
	return sets, nil
}

func (m *QuestionSetModel) Create(ctx context.Context, name string, questions []string) (QuestionSet, error) {
	raw, err := json.Marshal(questions)
	if err != nil {
		return QuestionSet{}, err
	}
	var qs QuestionSet
	var rawOut []byte
	err = m.Pool.QueryRow(ctx, `
		INSERT INTO question_sets (name, questions)
		VALUES ($1, $2::jsonb)
		RETURNING id, name, questions, created_at, updated_at
	`, name, string(raw)).Scan(&qs.ID, &qs.Name, &rawOut, &qs.CreatedAt, &qs.UpdatedAt)
	if err != nil {
		return qs, err
	}
	_ = json.Unmarshal(rawOut, &qs.Questions)
	return qs, nil
}

func (m *QuestionSetModel) Update(ctx context.Context, id, name string, questions []string) (QuestionSet, error) {
	raw, err := json.Marshal(questions)
	if err != nil {
		return QuestionSet{}, err
	}
	var qs QuestionSet
	var rawOut []byte
	err = m.Pool.QueryRow(ctx, `
		UPDATE question_sets
		SET name = $1, questions = $2::jsonb, updated_at = NOW()
		WHERE id = $3
		RETURNING id, name, questions, created_at, updated_at
	`, name, string(raw), id).Scan(&qs.ID, &qs.Name, &rawOut, &qs.CreatedAt, &qs.UpdatedAt)
	if err != nil {
		return qs, ErrNotFound
	}
	_ = json.Unmarshal(rawOut, &qs.Questions)
	return qs, nil
}

func (m *QuestionSetModel) Delete(ctx context.Context, id string) error {
	tag, err := m.Pool.Exec(ctx, `DELETE FROM question_sets WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// AssignShuffledToExam shuffles all available question sets and automatically assigns
// one to each assigned coordinator in the exam who does not already have a set.
func (m *QuestionSetModel) AssignShuffledToExam(ctx context.Context, examID string) error {
	setRows, err := m.Pool.Query(ctx, `SELECT id FROM question_sets`)
	if err != nil {
		return err
	}
	var allSetIDs []string
	for setRows.Next() {
		var id string
		if scanErr := setRows.Scan(&id); scanErr == nil {
			allSetIDs = append(allSetIDs, id)
		}
	}
	setRows.Close()
	if len(allSetIDs) == 0 {
		return nil
	}

	// Track sets already assigned in this exam so we avoid repeats until all sets are used
	usedRows, err := m.Pool.Query(ctx, `
		SELECT question_set_id
		FROM exam_coordinators
		WHERE exam_id = $1 AND rsvp_status IN ('SELECTED', 'INTERESTED') AND question_set_id IS NOT NULL
	`, examID)
	if err != nil {
		return err
	}
	usedMap := make(map[string]bool)
	for usedRows.Next() {
		var sid string
		if scanErr := usedRows.Scan(&sid); scanErr == nil {
			usedMap[sid] = true
		}
	}
	usedRows.Close()

	// Build shuffled pool: unused sets first (shuffled), then all sets (shuffled) if coordinators > sets
	var unused, allCopy []string
	for _, id := range allSetIDs {
		allCopy = append(allCopy, id)
		if !usedMap[id] {
			unused = append(unused, id)
		}
	}
	rand.Shuffle(len(unused), func(i, j int) { unused[i], unused[j] = unused[j], unused[i] })
	rand.Shuffle(len(allCopy), func(i, j int) { allCopy[i], allCopy[j] = allCopy[j], allCopy[i] })

	coordRows, err := m.Pool.Query(ctx, `
		SELECT id
		FROM exam_coordinators
		WHERE exam_id = $1 AND rsvp_status IN ('SELECTED', 'INTERESTED') AND question_set_id IS NULL
		ORDER BY CASE WHEN slot_order > 0 THEN slot_order ELSE 999999 END ASC, created_at ASC
	`, examID)
	if err != nil {
		return err
	}
	var unassignedECIDs []string
	for coordRows.Next() {
		var ecID string
		if scanErr := coordRows.Scan(&ecID); scanErr == nil {
			unassignedECIDs = append(unassignedECIDs, ecID)
		}
	}
	coordRows.Close()

	for i, ecID := range unassignedECIDs {
		var chosenSetID string
		if i < len(unused) {
			chosenSetID = unused[i]
		} else {
			chosenSetID = allCopy[(i-len(unused))%len(allCopy)]
		}
		_, _ = m.Pool.Exec(ctx, `
			UPDATE exam_coordinators SET question_set_id = $1 WHERE id = $2
		`, chosenSetID, ecID)
	}
	return nil
}

// ListForCoordinator returns the shuffled question sets and sheet links for exams where
// access has been granted (after Admin clicks Approve & Share).
func (m *QuestionSetModel) ListForCoordinator(ctx context.Context, coordID string) ([]CoordinatorQuestionSet, error) {
	rows, err := m.Pool.Query(ctx, `
		SELECT
			e.id, e.sheet_name, TO_CHAR(e.exam_date, 'YYYY-MM-DD'), e.status, e.spreadsheet_url,
			qs.id, qs.name, qs.questions
		FROM exam_coordinators ec
		JOIN exams e ON e.id = ec.exam_id
		JOIN question_sets qs ON qs.id = ec.question_set_id
		WHERE ec.user_id = $1
			AND ec.rsvp_status IN ('SELECTED', 'INTERESTED')
			AND ec.access_granted = TRUE
			AND e.deleted_at IS NULL
		ORDER BY e.exam_date DESC, e.created_at DESC
	`, coordID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]CoordinatorQuestionSet, 0)
	for rows.Next() {
		var item CoordinatorQuestionSet
		var rawJSON []byte
		if err := rows.Scan(
			&item.ExamID, &item.ExamName, &item.ExamDate, &item.ExamStatus, &item.SpreadsheetURL,
			&item.QuestionSetID, &item.QuestionSetName, &rawJSON,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(rawJSON, &item.Questions)
		if item.Questions == nil {
			item.Questions = []string{}
		}
		list = append(list, item)
	}
	return list, nil
}

func (m *QuestionSetModel) AssignSpecificToCoordinator(ctx context.Context, examID, userID, questionSetID string) error {
	tag, err := m.Pool.Exec(ctx, `
		UPDATE exam_coordinators
		SET question_set_id = NULLIF($1, '')::uuid
		WHERE exam_id = $2 AND user_id = $3
	`, questionSetID, examID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
