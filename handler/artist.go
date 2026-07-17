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
	idNun, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}
	type ArtistPageData struct {
		Artist   []model.Artist
		Location []model.IndexLocation
		Dates    []model.IndexDates
		Relation []model.IndexRelations
	}

	data := ArtistPageData{
		Artist:   h.App.Artists,
		Location: h.App.Locations,
		Dates:    h.App.Dates,
		Relation: h.App.Relations,
	}

	for _, artist := range h.App.Artists {
		if artist.Id == idNun {
			data = artist
			break
		}
	}

	if err := tmpl.ExecuteTemplate(w, "artist.html", data); err != nil {
		log.Println(err)
		return
	}
}
