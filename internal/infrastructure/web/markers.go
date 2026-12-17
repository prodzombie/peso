package web

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"peso/internal/application"
	"peso/internal/domain/marker"
	"peso/internal/domain/user"
	"peso/internal/infrastructure/middleware"
)

type markerHandlers struct {
	tracker *application.MarkerTracker
	logger  *slog.Logger
}

func (h markerHandlers) authenticated(next func(http.ResponseWriter, *http.Request, user.UserID)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner := middleware.UserFromContext(r.Context())
		if owner == nil {
			writeError(h.logger, w, r, http.StatusUnauthorized, "Session expired", nil)
			return
		}
		next(w, r, owner.ID())
	}
}

func (h markerHandlers) list(w http.ResponseWriter, r *http.Request, owner user.UserID) {
	markers, err := h.tracker.List(owner)
	if err != nil {
		writeError(h.logger, w, r, http.StatusInternalServerError, "Failed to load markers", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(markers)
}

func (h markerHandlers) save(w http.ResponseWriter, r *http.Request, owner user.UserID) {
	var input struct{ Name, Date string }
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(h.logger, w, r, http.StatusBadRequest, "Invalid marker", err)
		return
	}
	m, err := h.tracker.Save(owner, r.PathValue("id"), input.Name, input.Date)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodPost {
		w.WriteHeader(http.StatusCreated)
	}
	json.NewEncoder(w).Encode(m)
}

func (h markerHandlers) delete(w http.ResponseWriter, r *http.Request, owner user.UserID) {
	if err := h.tracker.Delete(owner, r.PathValue("id")); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h markerHandlers) writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, marker.ErrEmptyName), errors.Is(err, marker.ErrInvalidDate):
		writeError(h.logger, w, r, http.StatusBadRequest, "Invalid marker", err)
	case errors.Is(err, marker.ErrNotFound):
		writeError(h.logger, w, r, http.StatusNotFound, "Marker not found", err)
	default:
		writeError(h.logger, w, r, http.StatusInternalServerError, "Failed to change marker", err)
	}
}
