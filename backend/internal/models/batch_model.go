package models

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type BatchModel struct {
	Pool *pgxpool.Pool
}

func (m *BatchModel) ListActive(ctx context.Context) ([]Batch, error) {
	rows, err := m.Pool.Query(ctx, `
		SELECT id, batch_name, is_active, created_at
		FROM batches
		WHERE is_active = TRUE
		ORDER BY batch_name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	batches := make([]Batch, 0)
	for rows.Next() {
		var b Batch
		if err := rows.Scan(&b.ID, &b.BatchName, &b.IsActive, &b.CreatedAt); err != nil {
			return nil, err
		}
		batches = append(batches, b)
	}
	return batches, nil
}

func (m *BatchModel) ListAll(ctx context.Context) ([]Batch, error) {
	rows, err := m.Pool.Query(ctx, `
		SELECT id, batch_name, is_active, created_at FROM batches ORDER BY batch_name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	batches := make([]Batch, 0)
	for rows.Next() {
		var b Batch
		if err := rows.Scan(&b.ID, &b.BatchName, &b.IsActive, &b.CreatedAt); err != nil {
			return nil, err
		}
		batches = append(batches, b)
	}
	return batches, nil
}

func (m *BatchModel) GetActiveName(ctx context.Context, batchID string) (string, error) {
	var batchName string
	err := m.Pool.QueryRow(ctx, `
		SELECT batch_name FROM batches WHERE id = $1 AND is_active = TRUE
	`, batchID).Scan(&batchName)
	return batchName, err
}

func (m *BatchModel) Create(ctx context.Context, batchName string) (Batch, error) {
	var b Batch
	err := m.Pool.QueryRow(ctx, `
		INSERT INTO batches (batch_name, is_active)
		VALUES ($1, TRUE)
		RETURNING id, batch_name, is_active, created_at
	`, batchName).Scan(&b.ID, &b.BatchName, &b.IsActive, &b.CreatedAt)
	return b, err
}

func (m *BatchModel) GetOrCreateByName(ctx context.Context, batchName string) (string, error) {
	var id string
	err := m.Pool.QueryRow(ctx, `
		INSERT INTO batches (batch_name, is_active)
		VALUES ($1, TRUE)
		ON CONFLICT (batch_name) DO UPDATE SET is_active = TRUE
		RETURNING id
	`, batchName).Scan(&id)
	return id, err
}
