package room

import (
	"encoding/json"
	"net/http"
	"strconv"

	"real-time-chat-api/internal/middleware"
	"real-time-chat-api/pkg/response"
)

type Handler struct{ repo *Repository }

func NewHandler(repo *Repository) *Handler { return &Handler{repo: repo} }

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r.Context())
	if user == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		response.Error(w, http.StatusBadRequest, "room name required")
		return
	}
	rm, err := h.repo.Create(r.Context(), req.Name, req.Description, user.UserID)
	if err != nil {
		response.Error(w, http.StatusConflict, "room already exists")
		return
	}
	response.Created(w, rm)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.repo.List(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to list rooms")
		return
	}
	response.OK(w, rooms)
}

func (h *Handler) Join(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r.Context())
	if user == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	idStr := r.PathValue("id")
	roomID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid room id")
		return
	}
	ok, err := h.repo.Exists(r.Context(), roomID)
	if err != nil || !ok {
		response.Error(w, http.StatusNotFound, "room not found")
		return
	}
	if err := h.repo.AddMember(r.Context(), roomID, user.UserID); err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to join")
		return
	}
	response.OK(w, map[string]interface{}{"joined": true, "room_id": roomID})
}