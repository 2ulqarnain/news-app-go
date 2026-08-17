package router

import (
	"go-news/internals/middleware"
	"go-news/internals/news"

	"github.com/go-chi/chi/v5"
)

func Mount(newsHandler *news.Handler) chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/news", newsHandler.HandleGetAllNews)
	r.Get("/news/{id}", newsHandler.HandleGetNewsByID)
	return r
}
