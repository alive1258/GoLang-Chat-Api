package websocket

import (
	"context"
	"encoding/json"

	"real-time-chat-api/internal/logger"
	"real-time-chat-api/internal/message"
)

type Client struct {
	Hub      *Hub
	Conn     *Connection
	UserID   int64
	Username string
	RoomID   int64
	msgRepo  *message.Repository
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.unregister <- c
		c.Conn.Close()
	}()
	c.Conn.SetReadLimits()

	for {
		_, data, err := c.Conn.ReadMessage()
		if err != nil {
			logger.Info("ws read error: %v", err)
			break
		}
		c.handle(data)
	}
}

func (c *Client) handle(data []byte) {
	var ev Event
	if err := json.Unmarshal(data, &ev); err != nil {
		logger.Warn("invalid ws event: %v", err)
		return
	}
	switch ev.Type {
	case EventPing:
		c.sendJSON(Event{Type: EventPong})

	case EventMessage:
		if ev.RoomID == 0 || ev.Content == "" {
			return
		}
		saved, err := c.msgRepo.Save(context.Background(), ev.RoomID, c.UserID, ev.Content)
		if err != nil {
			logger.Error("save message: %v", err)
			return
		}
		saved.Username = c.Username
		c.Hub.Broadcast(ev.RoomID, Event{
			Type:   EventMessage,
			RoomID: ev.RoomID,
			Data:   saved,
		})

	case EventJoin:
		if ev.RoomID != 0 {
			c.RoomID = ev.RoomID
		}
	}
}

func (c *Client) sendJSON(v interface{}) {
	b, _ := json.Marshal(v)
	select {
	case c.Conn.Send() <- b:
	default:
	}
}