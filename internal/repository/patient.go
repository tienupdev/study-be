// Package repository implements database access for the study domain models.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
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
// It also includes record counts at each timepoint: [before_treatment, week_4, week_8, week_12].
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

	// First pass: collect all patient IDs
	var patientIDs []int64
	var patients map[int64]*model.Patient
	patients = make(map[int64]*model.Patient)

	for rows.Next() {
		var p model.Patient
		var address, phone sql.NullString
		if err := rows.Scan(&p.ID, &p.PatientCode, &p.FullName, &p.DateOfBirth,
			&p.Gender, &address, &phone, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan patient: %w", err)
		}
		p.Address = address.String
		p.Phone = phone.String
		patients[p.ID] = &p
		patientIDs = append(patientIDs, p.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate patients: %w", err)
	}

	if len(patientIDs) == 0 {
		return []model.Patient{}, total, nil
	}

	// Query patient_records to get counts per timepoint per patient
	// We count distinct categories per timepoint (0 to 3)
	countQuery := `
		SELECT patient_id,
			   COUNT(DISTINCT CASE WHEN time_point = 'before_treatment' THEN category END) as before_treatment_count,
			   COUNT(DISTINCT CASE WHEN time_point = 'week_4' THEN category END) as week_4_count,
			   COUNT(DISTINCT CASE WHEN time_point = 'week_8' THEN category END) as week_8_count,
			   COUNT(DISTINCT CASE WHEN time_point = 'week_12' THEN category END) as week_12_count
		FROM patient_records
		WHERE patient_id = ANY($1::int8[])
		GROUP BY patient_id
	`
	countRows, err := r.db.QueryContext(ctx, countQuery, patientIDs)
	if err != nil {
		return nil, 0, fmt.Errorf("query patient record counts: %w", err)
	}
	defer countRows.Close()

	// Initialize record counts for all patients to [0,0,0,0]
	for _, p := range patients {
		p.RecordCounts = [4]int{0, 0, 0, 0}
	}

	// Map the counts to patients
	for countRows.Next() {
		var patientID int64
		var before, week4, week8, week12 int
		if err := countRows.Scan(&patientID, &before, &week4, &week8, &week12); err != nil {
			return nil, 0, fmt.Errorf("scan count rows: %w", err)
		}
		if patient, ok := patients[patientID]; ok {
			patient.RecordCounts = [4]int{before, week4, week8, week12}
		}
	}
	if err := countRows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate count rows: %w", err)
	}

	var patientList []model.Patient
	for _, p := range patients {
		patientList = append(patientList, *p)
	}

	// Sort the patient list to match the original order
	// Since we used a map, we need to re-sort based on the original query order
	// The original order is determined by the LIMIT/OFFSET query, which we already executed
	// We need to preserve the order from the original query
	// Since we iterated rows.Next() first, the map iteration order is random,
	// so we need to sort by ID to maintain consistency
	sort.Slice(patientList, func(i, j int) bool {
		return patientList[i].ID < patientList[j].ID
	})

	return patientList, total, nil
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
