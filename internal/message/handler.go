package message

import (
	"net/http"
	"strconv"

	"real-time-chat-api/pkg/response"
)

type Handler struct{ repo *Repository }

func NewHandler(repo *Repository) *Handler { return &Handler{repo: repo} }

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	roomIDStr := r.URL.Query().Get("room_id")
	roomID, err := strconv.ParseInt(roomIDStr, 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid room_id")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	msgs, err := h.repo.ListByRoom(r.Context(), roomID, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to get messages")
		return
	}
	response.OK(w, msgs)
}