package application

import (
	"peso/internal/domain/marker"
	"peso/internal/domain/user"
	"peso/internal/interfaces"
)

type MarkerTracker struct {
	repo interfaces.MarkerRepository
}

func NewMarkerTracker(repo interfaces.MarkerRepository) *MarkerTracker {
	return &MarkerTracker{repo: repo}
}

func (t *MarkerTracker) List(owner user.UserID) ([]marker.Marker, error) {
	return t.repo.FindByUserID(owner)
}
