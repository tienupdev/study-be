// Package handler exposes the HTTP API for the study-db service.
package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"study-db/internal/repository"
	"study-db/internal/storage"
)

// Handler holds the dependencies shared across all HTTP handlers.
type Handler struct {
	repo  *repository.PatientRepository
	store *storage.Storage
}

// New returns a Handler wired to the given repository and image storage.
func New(repo *repository.PatientRepository, store *storage.Storage) *Handler {
	return &Handler{repo: repo, store: store}
}

// RegisterRoutes registers all API routes on the given mux and serves uploaded
// images from the /public/ prefix.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/patients", h.ListPatients)
	mux.HandleFunc("POST /api/patients", h.CreatePatient)
	mux.HandleFunc("GET /api/patients/{id}", h.GetPatient)
	mux.HandleFunc("PUT /api/patients/{id}", h.UpdatePatient)
	mux.HandleFunc("DELETE /api/patients/{id}", h.DeletePatient)
	mux.HandleFunc("GET /api/patients/{id}/photos", h.ListPatientPhotos)
	mux.HandleFunc("POST /api/patients/{id}/photos", h.AddPatientPhoto)
	mux.HandleFunc("POST /api/patients/{id}/add-record", h.AddPatientRecord)
	mux.HandleFunc("DELETE /api/patients/{id}/photos/{photoId}", h.DeletePatientPhoto)

	mux.Handle("/public/",
		http.StripPrefix("/public/", http.FileServer(http.Dir(h.store.PublicDir))))
}

// CORS returns middleware that sets CORS headers and handles preflight OPTIONS
// requests so a browser frontend on a different origin can call the API.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, map[string]string{"error": msg})
}

// parseID parses a path value into a positive int64.
func parseID(w http.ResponseWriter, raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		respondError(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}
