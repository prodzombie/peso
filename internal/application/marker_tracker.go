package application

import (
	"github.com/google/uuid"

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

func (t *MarkerTracker) Create(owner user.UserID, name, date string) (marker.Marker, error) {
	m, err := marker.New(uuid.NewString(), name, date)
	if err != nil {
		return marker.Marker{}, err
	}
	return m, t.repo.Create(owner, m)
}
