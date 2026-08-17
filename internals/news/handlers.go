package news

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"go-news/internals/httpx"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) HandleGetAllNews(w http.ResponseWriter, _ *http.Request) {
	newsList, err := h.service.GetAllNews()
	if err != nil {
		httpx.RespondError(w, http.StatusInternalServerError, err)
		return
	}
	httpx.Respond(w, http.StatusOK, "news fetched successfully", newsList)
}

func (h *Handler) HandleGetNewsByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.RespondError(w, http.StatusBadRequest, err)
		return
	}

	newsItem, err := h.service.GetNewsByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpx.RespondError(w, http.StatusNotFound, err)
			return
		}
		httpx.RespondError(w, http.StatusInternalServerError, err)
		return
	}

	httpx.Respond(w, http.StatusOK, "news fetched successfully", newsItem)
}
