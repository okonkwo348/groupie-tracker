package main

import (
	"fmt"
	"groupie-tracker/api"
	"groupie-tracker/handler"
	"groupie-tracker/model"
	"log"
	"net/http"
)

const artistsURL = "https://groupietrackers.herokuapp.com/api/artists"
const locationsUrL = "https://groupietrackers.herokuapp.com/api/locations"
const datesURL = "https://groupietrackers.herokuapp.com/api/dates"
const relationsURL = "https://groupietrackers.herokuapp.com/api/relation"

var artists []model.Artist
var locations model.Location
var dates model.Dates
var relations model.Relations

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

	app := model.App{
		Artists:   artists,
		Locations: locations.Index,
		Dates:     dates.Index,
		Relations: relations.Index,
	}

	h := handler.NewHandler(&app)

	http.HandleFunc("/", h.HomeHandler)
	http.HandleFunc("/artist", h.ArtistHandler)

	fmt.Println("http://localhost:8080")
	log.Fatal((http.ListenAndServe(":8080", nil)))

}
