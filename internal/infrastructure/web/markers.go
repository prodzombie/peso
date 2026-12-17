package web

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"peso/internal/application"
	"peso/internal/infrastructure/middleware"
)

type markerHandlers struct {
	tracker *application.MarkerTracker
	logger  *slog.Logger
}

func (h markerHandlers) list(w http.ResponseWriter, r *http.Request) {
	owner := middleware.UserFromContext(r.Context())
	if owner == nil {
		writeError(h.logger, w, r, http.StatusUnauthorized, "Session expired", nil)
		return
	}
	markers, err := h.tracker.List(owner.ID())
	if err != nil {
		writeError(h.logger, w, r, http.StatusInternalServerError, "Failed to load markers", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(markers)
}
