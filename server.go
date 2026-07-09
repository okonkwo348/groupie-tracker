package main

import (
	"groupie-tracker/api"
	"groupie-tracker/model"
	"net/http"
)

const artistsURL = "https://groupietrackers.herokuapp.com/api/artists"

var artists []model.Artist

func main() {
	mux := http.NewServeMux()

	err := api.Fetch(artistsURL, &artists)

}
