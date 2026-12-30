package ai

import (
	"encoding/json"
	"net/http"
	"strconv"

	"real-time-chat-api/internal/middleware"
	"real-time-chat-api/pkg/response"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// GetRoomConfig GET /api/v1/rooms/{id}/ai
func (h *Handler) GetRoomConfig(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	roomID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid room id")
		return
	}
	cfg, err := h.svc.GetConfig(r.Context(), roomID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "no ai config for this room")
		return
	}
	response.OK(w, cfg)
}

// SetRoomConfig PUT /api/v1/rooms/{id}/ai
func (h *Handler) SetRoomConfig(w http.ResponseWriter, r *http.Request) {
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
	var req Config
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	req.RoomID = roomID
	if req.Model == "" {
		req.Model = "gpt-4o-mini"
	}
	if req.SystemPrompt == "" {
		req.SystemPrompt = "You are a helpful assistant."
	}
	if req.TopK == 0 {
		req.TopK = 5
	}
	if err := h.svc.UpsertConfig(r.Context(), &req); err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to save config")
		return
	}
	response.OK(w, req)
}

// Ask POST /api/v1/rooms/{id}/ai/ask  — synchronous RAG Q&A (non-WebSocket)
func (h *Handler) Ask(w http.ResponseWriter, r *http.Request) {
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
	var req struct {
		Question string `json:"question"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Question == "" {
		response.Error(w, http.StatusBadRequest, "question required")
		return
	}
	answer, err := h.svc.GenerateReply(r.Context(), roomID, req.Question)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(w, map[string]interface{}{"answer": answer})
}