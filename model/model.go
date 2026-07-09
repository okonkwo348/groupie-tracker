package model

type Artist struct {
	ID           int
	Image        string
	Name         string
	Member       []string
	CreationDate int
	Location     string
	FirstAlbum   string
	ConcertDates string
	Relation     string
}

type Location struct {
	ID       int
	Location []string
	Dates    string
}

type Date struct {
	ID    int
	Dates []string
}

type Relation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}
