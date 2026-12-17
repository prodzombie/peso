package persistence

import (
	"database/sql"

	"peso/internal/domain/marker"
	"peso/internal/domain/user"
	"peso/internal/interfaces"
)

type markerRepository struct {
	db *DB
}

func NewMarkerRepository(db *DB) interfaces.MarkerRepository {
	return &markerRepository{db: db}
}

func (r *markerRepository) Create(userID user.UserID, m marker.Marker) error {
	_, err := r.db.Exec("INSERT INTO markers (id, user_id, name, date) VALUES (?, ?, ?, ?)",
		m.ID, userID, m.Name, m.Date)
	return err
}

func (r *markerRepository) Update(userID user.UserID, m marker.Marker) error {
	return markerChanged(r.db.Exec("UPDATE markers SET name = ?, date = ? WHERE user_id = ? AND id = ?",
		m.Name, m.Date, userID, m.ID))
}

func (r *markerRepository) Delete(userID user.UserID, id string) error {
	return markerChanged(r.db.Exec("DELETE FROM markers WHERE user_id = ? AND id = ?", userID, id))
}

func markerChanged(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return marker.ErrNotFound
	}
	return err
}

func (r *markerRepository) FindByUserID(userID user.UserID) ([]marker.Marker, error) {
	rows, err := r.db.Query("SELECT id, name, date FROM markers WHERE user_id = ? ORDER BY date DESC, id", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	markers := []marker.Marker{}
	for rows.Next() {
		var m marker.Marker
		if err := rows.Scan(&m.ID, &m.Name, &m.Date); err != nil {
			return nil, err
		}
		markers = append(markers, m)
	}
	return markers, rows.Err()
}
