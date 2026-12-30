package ai

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	RoomID       int64   `json:"room_id"`
	Enabled      bool    `json:"enabled"`
	SystemPrompt string  `json:"system_prompt"`
	Model        string  `json:"model"`
	Temperature  float64 `json:"temperature"`
	TopK         int     `json:"top_k"`
}

type Repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) GetConfig(ctx context.Context, roomID int64) (*Config, error) {
	c := &Config{RoomID: roomID}
	err := r.pool.QueryRow(ctx,
		`SELECT enabled, system_prompt, model, temperature, top_k
		 FROM room_ai_config WHERE room_id=$1`, roomID,
	).Scan(&c.Enabled, &c.SystemPrompt, &c.Model, &c.Temperature, &c.TopK)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *Repository) UpsertConfig(ctx context.Context, c *Config) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO room_ai_config (room_id, enabled, system_prompt, model, temperature, top_k)
		 VALUES ($1,$2,$3,$4,$5,$6)
		 ON CONFLICT (room_id) DO UPDATE SET
		   enabled=EXCLUDED.enabled,
		   system_prompt=EXCLUDED.system_prompt,
		   model=EXCLUDED.model,
		   temperature=EXCLUDED.temperature,
		   top_k=EXCLUDED.top_k,
		   updated_at=NOW()`,
		c.RoomID, c.Enabled, c.SystemPrompt, c.Model, c.Temperature, c.TopK)
	return err
}

// SaveEmbedding persists a message embedding as a pgvector literal.
func (r *Repository) SaveEmbedding(ctx context.Context, messageID, roomID int64, emb []float32) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO message_embeddings (message_id, room_id, embedding)
		 VALUES ($1,$2,$3::vector)
		 ON CONFLICT (message_id) DO UPDATE SET embedding=EXCLUDED.embedding`,
		messageID, roomID, vectorLiteral(emb))
	return err
}

// SearchRelevant returns the top-K messages in a room most similar to emb.
func (r *Repository) SearchRelevant(ctx context.Context, roomID int64, emb []float32, topK int) ([]string, error) {
	if topK <= 0 || topK > 20 {
		topK = 5
	}
	rows, err := r.pool.Query(ctx,
		`SELECT m.content
		 FROM message_embeddings e
		 JOIN messages m ON m.id = e.message_id
		 WHERE e.room_id = $1
		 ORDER BY e.embedding <=> $2::vector
		 LIMIT $3`,
		roomID, vectorLiteral(emb), topK)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// RecentMessages returns the last N messages for short-term memory.
func (r *Repository) RecentMessages(ctx context.Context, roomID int64, limit int) ([]ChatMessage, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	rows, err := r.pool.Query(ctx,
		`SELECT u.username, m.content
		 FROM messages m JOIN users u ON u.id=m.user_id
		 WHERE m.room_id=$1
		 ORDER BY m.created_at DESC LIMIT $2`,
		roomID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tmp []ChatMessage
	for rows.Next() {
		var username, content string
		if err := rows.Scan(&username, &content); err != nil {
			return nil, err
		}
		role := "user"
		if strings.EqualFold(username, "ai-bot") {
			role = "assistant"
		}
		tmp = append(tmp, ChatMessage{Role: role, Content: content})
	}
	// Reverse to chronological
	for i, j := 0, len(tmp)-1; i < j; i, j = i+1, j-1 {
		tmp[i], tmp[j] = tmp[j], tmp[i]
	}
	return tmp, rows.Err()
}

func vectorLiteral(v []float32) string {
	parts := make([]string, len(v))
	for i, f := range v {
		parts[i] = strconv.FormatFloat(float64(f), 'f', -1, 32)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func (r *Repository) DebugFormat(v []float32) string { return fmt.Sprintf("%v", len(v)) }