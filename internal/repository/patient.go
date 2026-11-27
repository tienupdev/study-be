// Package repository implements database access for the study domain models.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"

	"study-db/internal/model"
)

// PatientRepository provides CRUD access to patients and their photos.
type PatientRepository struct {
	db *sql.DB
}

// NewPatientRepository returns a repository backed by the given database.
func NewPatientRepository(db *sql.DB) *PatientRepository {
	return &PatientRepository{db: db}
}

// allowedSortColumns whitelists columns that may be used in ORDER BY.
var allowedSortColumns = map[string]bool{
	"id":            true,
	"patient_code":  true,
	"full_name":     true,
	"date_of_birth": true,
	"created_at":    true,
	"updated_at":    true,
}

// Create inserts a patient and populates p with the generated ID and timestamps.
func (r *PatientRepository) Create(ctx context.Context, p *model.Patient) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO patients (patient_code, full_name, date_of_birth, gender, address, phone)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		p.PatientCode, p.FullName, p.DateOfBirth, p.Gender, p.Address, p.Phone,
	).Scan(&p.ID)
	if err != nil {
		return err
	}
	return r.GetByID(ctx, p.ID, p)
}

// GetByID loads a single patient by ID into p.
func (r *PatientRepository) GetByID(ctx context.Context, id int64, p *model.Patient) error {
	var address, phone sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT id, patient_code, full_name, date_of_birth, gender, address, phone, created_at, updated_at
		 FROM patients WHERE id = $1`, id,
	).Scan(&p.ID, &p.PatientCode, &p.FullName, &p.DateOfBirth, &p.Gender,
		&address, &phone, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return err
	}
	p.Address = address.String
	p.Phone = phone.String
	return nil
}

// List returns a page of patients ordered by sortBy/order, plus the total count.
func (r *PatientRepository) List(ctx context.Context, page, pageSize int, sortBy, order string) ([]model.Patient, int64, error) {
	if !allowedSortColumns[sortBy] {
		sortBy = "id"
	}
	if order != "asc" && order != "desc" {
		order = "asc"
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM patients").Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count patients: %w", err)
	}

	query := fmt.Sprintf(
		`SELECT id, patient_code, full_name, date_of_birth, gender, address, phone, created_at, updated_at
		 FROM patients ORDER BY %s %s LIMIT $1 OFFSET $2`,
		sortBy, order,
	)
	rows, err := r.db.QueryContext(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query patients: %w", err)
	}
	defer rows.Close()

	var patients []model.Patient
	for rows.Next() {
		var p model.Patient
		var address, phone sql.NullString
		if err := rows.Scan(&p.ID, &p.PatientCode, &p.FullName, &p.DateOfBirth,
			&p.Gender, &address, &phone, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan patient: %w", err)
		}
		p.Address = address.String
		p.Phone = phone.String
		patients = append(patients, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate patients: %w", err)
	}
	return patients, total, nil
}

// Update applies a partial update described by fields (column -> value). Only
// the supplied columns are written. Column names must be validated by the
// caller before reaching this method.
func (r *PatientRepository) Update(ctx context.Context, id int64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	setClauses := make([]string, 0, len(fields))
	args := make([]any, 0, len(fields)+1)
	for col, val := range fields {
		setClauses = append(setClauses, col+" = $"+fmt.Sprintf("%d", len(args)+1))
		args = append(args, val)
	}
	args = append(args, id)

	query := "UPDATE patients SET " + strings.Join(setClauses, ", ") + " WHERE id = $" + fmt.Sprintf("%d", len(args))
	res, err := r.db.ExecContext(ctx, query, args...)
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

// Delete removes a patient by ID. It returns sql.ErrNoRows when no patient was
// deleted.
func (r *PatientRepository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM patients WHERE id = $1", id)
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

// IsDuplicateEntry reports whether err is a PostgreSQL unique-violation error.
func IsDuplicateEntry(err error) bool {
	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505" // unique_violation
	}
	return false
}
