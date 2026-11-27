package handler

import (
	"database/sql"
	"errors"
	"net/http"

	"study-db/internal/model"
)

const maxPhotoUploadBytes = 10 << 20 // 10 MiB

// categorySubfolders maps each image category to the on-disk subfolder under
// PUBLIC_DIR where its files are stored, so files of different kinds are kept in
// separate directories.
var categorySubfolders = map[string]string{
	"patient":      "patients",
	"prescription": "prescriptions",
	"serum_zinc":   "serum_zinc",
}

// AddPatientPhoto handles POST /api/patients/{id}/photos.
//
// It accepts a multipart/form-data request with a "category" form field
// (patient, prescription, serum_zinc), a "time_point" form field
// (before_treatment, week_4, week_8, week_12) and an "image" file part. The
// image is saved via the upload utility to a per-category subfolder under
// PUBLIC_DIR and the resulting URL is stored.
func (h *Handler) AddPatientPhoto(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r.PathValue("id"))
	if !ok {
		return
	}

	if err := r.ParseMultipartForm(maxPhotoUploadBytes); err != nil {
		respondError(w, http.StatusBadRequest, "invalid multipart form or file too large")
		return
	}

	category := r.FormValue("category")
	if !model.ValidCategories[category] {
		respondError(w, http.StatusBadRequest,
			"category must be one of: patient, prescription, serum_zinc")
		return
	}

	timePoint := r.FormValue("time_point")
	if !model.ValidTimePoints[timePoint] {
		respondError(w, http.StatusBadRequest,
			"time_point must be one of: before_treatment, week_4, week_8, week_12")
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		respondError(w, http.StatusBadRequest, "image file is required")
		return
	}
	defer file.Close()

	subfolder := categorySubfolders[category]
	url, err := h.store.UploadImage(file, subfolder, header.Filename)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to upload image")
		return
	}

	photo := &model.PatientPhoto{
		PatientID: id,
		Category:  category,
		TimePoint: timePoint,
		Data:      url,
		Note:      r.FormValue("note"),
	}
	if err := h.repo.AddPhoto(r.Context(), photo); err != nil {
		_ = h.store.DeleteImage(url)
		respondError(w, http.StatusInternalServerError, "failed to save photo record")
		return
	}
	respondJSON(w, http.StatusCreated, photo)
}

// DeletePatientPhoto handles DELETE /api/patients/{id}/photos/{photoId}.
func (h *Handler) DeletePatientPhoto(w http.ResponseWriter, r *http.Request) {
	patientID, ok := parseID(w, r.PathValue("id"))
	if !ok {
		return
	}
	photoID, ok := parseID(w, r.PathValue("photoId"))
	if !ok {
		return
	}

	var photo model.PatientPhoto
	if err := h.repo.GetPhoto(r.Context(), patientID, photoID, &photo); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondError(w, http.StatusNotFound, "photo not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to get photo")
		return
	}

	if err := h.repo.DeletePhoto(r.Context(), patientID, photoID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondError(w, http.StatusNotFound, "photo not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to delete photo")
		return
	}

	_ = h.store.DeleteImage(photo.Data)
	respondJSON(w, http.StatusOK, map[string]string{"message": "photo deleted"})
}

// ListPatientPhotos handles GET /api/patients/{id}/photos. An optional
// "category" query parameter (patient, prescription, serum_zinc) restricts the
// result to a single image kind; when omitted, photos of every category are
// returned.
func (h *Handler) ListPatientPhotos(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r.PathValue("id"))
	if !ok {
		return
	}
	category := r.URL.Query().Get("category")
	if category != "" && !model.ValidCategories[category] {
		respondError(w, http.StatusBadRequest,
			"category must be one of: patient, prescription, serum_zinc")
		return
	}
	photos, err := h.repo.ListPhotos(r.Context(), id, category)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list photos")
		return
	}
	if photos == nil {
		photos = []model.PatientPhoto{}
	}
	respondJSON(w, http.StatusOK, map[string]any{"data": photos})
}
