package main

import (
	"groupie-tracker/api"
	"groupie-tracker/model"
	"log"
)

const artistsURL = "https://groupietrackers.herokuapp.com/api/artists"
const locationsUrL = "https://groupietrackers.herokuapp.com/api/locations"
const datesURL = "https://groupietrackers.herokuapp.com/api/dates"
const relationsURL = "https://groupietrackers.herokuapp.com/api/relation"

type LocationResponse struct {
	Index []model.Location `json:"index"`
}

type DatesResponse struct {
	Index []model.Date `json:"index"`
}

type RelationResponse struct {
	Index []model.Relation `json:"index"`
}

var artists []model.Artist
var locations LocationResponse
var dates DatesResponse
var relations RelationResponse

type App struct {
	Artists   []model.Artist
	Locations []model.Location
	Dates     []model.Date
	Relations []model.Relation
}

func main() {
	// mux := http.NewServeMux()

	err := api.Fetch(artistsURL, &artists)
	if err != nil {
		log.Fatalf("startup failed: %v", err)
	}

	err = api.Fetch(locationsUrL, &locations)
	if err != nil {
		log.Fatalf("startup failed: %v", err)
	}

	err = api.Fetch(datesURL, &dates)
	if err != nil {
		log.Fatalf("startup failed: %v", err)
	}

	err = api.Fetch(relationsURL, &relations)
	if err != nil {
		log.Fatalf("startup failed: %v", err)
	}

}
