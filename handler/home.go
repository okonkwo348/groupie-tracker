package handler

import (
	"groupie-tracker/model"
	"html/template"
	"net/http"
)

var homeTmpl = template.Must(template.ParseFiles("templates/home.html"))

var artistTmpl = template.Must(template.ParseFiles("templates/artist.html"))

func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	type HomePageData struct {
		Artists []model.Artist
	}

	data := HomePageData{
		Artists: h.App.Artists,
	}

	if err := homeTmpl.Execute(w, data); err != nil {
		http.Error(w, "500", http.StatusInternalServerError)
		return
	}

}
