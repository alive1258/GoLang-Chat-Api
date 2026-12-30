package websocket

import (
	"net/http"
	"strconv"

	"real-time-chat-api/internal/ai"
	"real-time-chat-api/internal/message"
	"real-time-chat-api/internal/middleware"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

type Handler struct {
	hub     *Hub
	msgRepo *message.Repository
	aiSvc   *ai.Service
}

func NewHandler(hub *Hub, msgRepo *message.Repository, aiSvc *ai.Service) *Handler {
	return &Handler{hub: hub, msgRepo: msgRepo, aiSvc: aiSvc}
}

func (h *Handler) Connect(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r.Context())
	if user == nil {
		http.Error(w, `{"success":false,"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var roomID int64
	if s := r.URL.Query().Get("room_id"); s != "" {
		if id, err := strconv.ParseInt(s, 10, 64); err == nil {
			roomID = id
		}
	}

	rawConn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := &Client{
		Hub:      h.hub,
		Conn:     NewConnection(rawConn),
		UserID:   user.UserID,
		Username: user.Username,
		RoomID:   roomID,
		msgRepo:  h.msgRepo,
		aiSvc:    h.aiSvc,
	}

	h.hub.Register(client)
	go client.Conn.WritePump()
	go client.ReadPump()
}