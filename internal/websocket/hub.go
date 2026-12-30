package websocket

import (
	"context"
	"encoding/json"
	"sync"

	"real-time-chat-api/internal/logger"
	"real-time-chat-api/internal/message"
	"real-time-chat-api/internal/redis"
)

const pubsubChannel = "chat:broadcast"

type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan localBroadcast
	mu         sync.RWMutex
	rdb        *redis.Redis
	instanceID string
}

type localBroadcast struct {
	roomID int64
	event  Event
}

type redisEnvelope struct {
	Origin  string          `json:"origin"`
	Payload json.RawMessage `json:"payload"`
}

func NewHub(rdb *redis.Redis, instanceID string) *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan localBroadcast, 256),
		rdb:        rdb,
		instanceID: instanceID,
	}
}

func (h *Hub) Run(ctx context.Context) {
	go h.subscribeRedis(ctx)

	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			h.clients[c] = true
			h.mu.Unlock()

		case c := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[c]; ok {
				delete(h.clients, c)
				close(c.Conn.Send())
			}
			h.mu.Unlock()

		case b := <-h.broadcast:
			h.fanout(b.roomID, b.event)
			h.publishRedis(b.roomID, b.event)
		}
	}
}

func (h *Hub) fanout(roomID int64, ev Event) {
	payload, _ := json.Marshal(ev)
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		if c.RoomID == roomID {
			select {
			case c.Conn.Send() <- payload:
			default:
				close(c.Conn.Send())
				delete(h.clients, c)
			}
		}
	}
}

func (h *Hub) publishRedis(roomID int64, ev Event) {
	raw, _ := json.Marshal(ev)
	env := redisEnvelope{Origin: h.instanceID, Payload: raw}
	b, _ := json.Marshal(env)
	if err := h.rdb.Publish(context.Background(), pubsubChannel, b); err != nil {
		logger.Warn("redis publish: %v", err)
	}
}

func (h *Hub) subscribeRedis(ctx context.Context) {
	sub := h.rdb.Subscribe(ctx, pubsubChannel)
	for msg := range sub.Channel() {
		var env redisEnvelope
		if err := json.Unmarshal([]byte(msg.Payload), &env); err != nil {
			continue
		}
		if env.Origin == h.instanceID {
			continue // skip our own message
		}
		var ev Event
		if err := json.Unmarshal(env.Payload, &ev); err != nil {
			continue
		}
		h.fanout(ev.RoomID, ev)
	}
}

func (h *Hub) Register(c *Client)     { h.register <- c }
func (h *Hub) Unregister(c *Client)   { h.unregister <- c }

func (h *Hub) Broadcast(roomID int64, ev Event) {
	h.broadcast <- localBroadcast{roomID: roomID, event: ev}
}

func (h *Hub) MessageRepo() *message.Repository { return nil } // unused helper; see handler