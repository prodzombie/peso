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

func (t *MarkerTracker) Save(owner user.UserID, id, name, date string) (marker.Marker, error) {
	m, err := marker.New(id, name, date)
	if err != nil {
		return marker.Marker{}, err
	}
	if id != "" {
		return m, t.repo.Update(owner, m)
	}
	m.ID = uuid.NewString()
	return m, t.repo.Create(owner, m)
}

func (t *MarkerTracker) Delete(owner user.UserID, id string) error {
	return t.repo.Delete(owner, id)
}
