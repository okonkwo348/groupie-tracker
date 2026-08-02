package handler

import (
	"groupie-tracker/model"
	"log"
	"net/http"
	"strconv"
)

func (h *Handler) ArtistHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/artist" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	idNum, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}
	type ArtistPageData struct {
		Artist   model.Artist
		Location model.IndexLocation
		Dates    model.IndexDates
		Relation model.IndexRelations
	}

	var artist model.Artist

	for _, a := range h.App.Artists {
		if a.Id == idNum {
			artist = a
			break
		}
	}
	log.Println("Artist found:", artist)

	data := ArtistPageData{
		Artist:   artist,
		Location: h.App.Locations[artist.Id],
		Dates:    h.App.Dates[artist.Id],
		Relation: h.App.Relations[artist.Id],
	}

	if err := artistTmpl.Execute(w, data); err != nil {
		log.Println(err)
		return
	}
}
