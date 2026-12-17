package marker

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrEmptyName   = errors.New("marker name cannot be empty")
	ErrInvalidDate = errors.New("invalid marker date")
)

type Marker struct {
	ID   string
	Name string
	Date string
}

func New(id, name, date string) (Marker, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Marker{}, ErrEmptyName
	}
	if day, err := time.Parse(time.DateOnly, date); err != nil || day.Year() == 0 {
		return Marker{}, ErrInvalidDate
	}
	return Marker{ID: id, Name: name, Date: date}, nil
}
