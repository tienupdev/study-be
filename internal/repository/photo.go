package repository

import (
	"context"
	"database/sql"
	"fmt"

	"study-db/internal/model"
)

// AddPhoto inserts a patient record and populates its ID and timestamp.
func (r *PatientRepository) AddPhoto(ctx context.Context, p *model.PatientRecord) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO patient_records (patient_id, category, time_point, data, note)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		p.PatientID, p.Category, p.TimePoint, p.Data, p.Note,
	).Scan(&p.ID)
	if err != nil {
		return err
	}
	return r.GetPhoto(ctx, p.PatientID, p.ID, p)
}

// GetPhoto loads a single patient record by patient and record ID into p.
func (r *PatientRepository) GetPhoto(ctx context.Context, patientID, photoID int64, p *model.PatientRecord) error {
	var note, data sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT id, patient_id, category, time_point, data, note, created_at
		 FROM patient_records WHERE id = $1 AND patient_id = $2`,
		photoID, patientID,
	).Scan(&p.ID, &p.PatientID, &p.Category, &p.TimePoint, &data, &note, &p.CreatedAt)
	if err != nil {
		return err
	}
	p.Note = note.String
	p.Data = data.String
	return nil
}

// DeletePhoto removes a patient record by patient and record ID.
func (r *PatientRepository) DeletePhoto(ctx context.Context, patientID, photoID int64) error {
	res, err := r.db.ExecContext(ctx,
		"DELETE FROM patient_records WHERE id = $1 AND patient_id = $2", photoID, patientID)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// ListPhotos returns records for a patient ordered by creation time. When category
// is non-empty the result is restricted to that category; an empty category
// returns records of every category.
func (r *PatientRepository) ListPhotos(ctx context.Context, patientID int64, category string) ([]model.PatientRecord, error) {
	query := `SELECT id, patient_id, category, time_point, data, note, created_at
		  FROM patient_records WHERE patient_id = $1`
	args := []any{patientID}
	if category != "" {
		query += " AND category = $2"
		args = append(args, category)
	}
	query += " ORDER BY created_at ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query photos: %w", err)
	}
	defer rows.Close()

	var photos []model.PatientRecord
	for rows.Next() {
		var p model.PatientRecord
		var note, data sql.NullString
		if err := rows.Scan(&p.ID, &p.PatientID, &p.Category, &p.TimePoint, &data, &note, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan photo: %w", err)
		}
		p.Note = note.String
		p.Data = data.String
		photos = append(photos, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate photos: %w", err)
	}
	return photos, nil
}
