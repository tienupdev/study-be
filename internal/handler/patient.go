package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"study-db/internal/model"
	"study-db/internal/repository"
)

// createPatientRequest is the JSON body for creating a patient.
type createPatientRequest struct {
	PatientCode string `json:"patient_code"`
	FullName    string `json:"full_name"`
	DateOfBirth string `json:"date_of_birth"`
	Gender      string `json:"gender"`
	Address     string `json:"address"`
	Phone       string `json:"phone"`
}

// updatePatientRequest uses pointers so omitted fields stay untouched, while
// present fields (even empty strings) are applied.
type updatePatientRequest struct {
	PatientCode *string `json:"patient_code"`
	FullName    *string `json:"full_name"`
	DateOfBirth *string `json:"date_of_birth"`
	Gender      *string `json:"gender"`
	Address     *string `json:"address"`
	Phone       *string `json:"phone"`
}

// CreatePatient handles POST /api/patients.
func (h *Handler) CreatePatient(w http.ResponseWriter, r *http.Request) {
	var req createPatientRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	dob, ok := parseDate(w, req.DateOfBirth)
	if !ok {
		return
	}
	if req.PatientCode == "" || req.FullName == "" || req.Gender == "" {
		respondError(w, http.StatusBadRequest,
			"patient_code, full_name and gender are required")
		return
	}
	if !validGender(req.Gender) {
		respondError(w, http.StatusBadRequest, "gender must be male or female")
		return
	}

	p := &model.Patient{
		PatientCode: req.PatientCode,
		FullName:    req.FullName,
		DateOfBirth: dob,
		Gender:      req.Gender,
		Address:     req.Address,
		Phone:       req.Phone,
	}
	if err := h.repo.Create(r.Context(), p); err != nil {
		if repository.IsDuplicateEntry(err) {
			respondError(w, http.StatusConflict, "patient_code already exists")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to create patient")
		return
	}
	respondJSON(w, http.StatusCreated, p)
}

// GetPatient handles GET /api/patients/{id}.
func (h *Handler) GetPatient(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r.PathValue("id"))
	if !ok {
		return
	}
	var p model.Patient
	if err := h.repo.GetByID(r.Context(), id, &p); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondError(w, http.StatusNotFound, "patient not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to get patient")
		return
	}
	respondJSON(w, http.StatusOK, p)
}

// UpdatePatient handles PUT /api/patients/{id} with a partial body.
func (h *Handler) UpdatePatient(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r.PathValue("id"))
	if !ok {
		return
	}
	var req updatePatientRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	fields := make(map[string]any)
	if req.PatientCode != nil {
		if *req.PatientCode == "" {
			respondError(w, http.StatusBadRequest, "patient_code must not be empty")
			return
		}
		fields["patient_code"] = *req.PatientCode
	}
	if req.FullName != nil {
		if *req.FullName == "" {
			respondError(w, http.StatusBadRequest, "full_name must not be empty")
			return
		}
		fields["full_name"] = *req.FullName
	}
	if req.DateOfBirth != nil {
		dob, ok := parseDate(w, *req.DateOfBirth)
		if !ok {
			return
		}
		fields["date_of_birth"] = dob
	}
	if req.Gender != nil {
		if !validGender(*req.Gender) {
			respondError(w, http.StatusBadRequest, "gender must be male or female")
			return
		}
		fields["gender"] = *req.Gender
	}
	if req.Address != nil {
		fields["address"] = *req.Address
	}
	if req.Phone != nil {
		fields["phone"] = *req.Phone
	}
	if len(fields) == 0 {
		respondError(w, http.StatusBadRequest, "no fields to update")
		return
	}

	if err := h.repo.Update(r.Context(), id, fields); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondError(w, http.StatusNotFound, "patient not found")
			return
		}
		if repository.IsDuplicateEntry(err) {
			respondError(w, http.StatusConflict, "patient_code already exists")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to update patient")
		return
	}

	var p model.Patient
	if err := h.repo.GetByID(r.Context(), id, &p); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get patient")
		return
	}
	respondJSON(w, http.StatusOK, p)
}

// DeletePatient handles DELETE /api/patients/{id}.
func (h *Handler) DeletePatient(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r.PathValue("id"))
	if !ok {
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondError(w, http.StatusNotFound, "patient not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to delete patient")
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "patient deleted"})
}

// ListPatients handles GET /api/patients with pagination and sorting.
func (h *Handler) ListPatients(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	pageSize, _ := strconv.Atoi(q.Get("page_size"))
	sortBy := q.Get("sort_by")
	order := q.Get("order")

	patients, total, err := h.repo.List(r.Context(), page, pageSize, sortBy, order)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list patients")
		return
	}
	if patients == nil {
		patients = []model.Patient{}
	}
	respondJSON(w, http.StatusOK, map[string]any{
		"data":      patients,
		"total":     total,
		"page":      clampPositive(page, 1),
		"page_size": clampPositive(pageSize, 20),
	})
}

func parseDate(w http.ResponseWriter, raw string) (time.Time, bool) {
	if raw == "" {
		respondError(w, http.StatusBadRequest, "date_of_birth is required (YYYY-MM-DD)")
		return time.Time{}, false
	}
	dob, err := time.Parse("2006-01-02", raw)
	if err != nil {
		respondError(w, http.StatusBadRequest, "date_of_birth must be YYYY-MM-DD")
		return time.Time{}, false
	}
	return dob, true
}

func validGender(g string) bool {
	return g == "male" || g == "female"
}

func clampPositive(v, def int) int {
	if v < 1 {
		return def
	}
	return v
}
