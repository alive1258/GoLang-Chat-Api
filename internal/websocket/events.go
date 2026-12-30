package websocket

type EventType string

const (
	EventMessage EventType = "message"
	EventJoin    EventType = "join"
	EventLeave   EventType = "leave"
	EventPing    EventType = "ping"
	EventPong    EventType = "pong"
	EventError   EventType = "error"
)

type Event struct {
	Type    EventType   `json:"type"`
	RoomID  int64       `json:"room_id,omitempty"`
	Content string      `json:"content,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}