package handler

import "groupie-tracker/model"

type Handler struct {
	App *model.App
}

func NewHandler(app *model.App) *Handler {
	handler := Handler{
		App: app,
	}

	return &handler
}
