package marker

import (
	"errors"
	"strings"
)

var ErrEmptyName = errors.New("marker name cannot be empty")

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
	return Marker{ID: id, Name: name, Date: date}, nil
}
