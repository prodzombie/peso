package marker

type Marker struct {
	ID   string
	Name string
	Date string
}

func New(id, name, date string) (Marker, error) {
	return Marker{ID: id, Name: name, Date: date}, nil
}
