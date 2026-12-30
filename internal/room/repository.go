package room

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Room struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	CreatedBy   int64  `json:"created_by"`
}

type Repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) Create(ctx context.Context, name, desc string, createdBy int64) (*Room, error) {
	room := &Room{}
	err := r.pool.QueryRow(ctx,
		`INSERT INTO rooms (name, description, created_by) VALUES ($1,$2,$3)
		 RETURNING id, name, COALESCE(description,''), COALESCE(created_by,0)`,
		name, desc, createdBy,
	).Scan(&room.ID, &room.Name, &room.Description, &room.CreatedBy)
	return room, err
}

func (r *Repository) List(ctx context.Context) ([]Room, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, COALESCE(description,''), COALESCE(created_by,0) FROM rooms ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Room
	for rows.Next() {
		var rm Room
		if err := rows.Scan(&rm.ID, &rm.Name, &rm.Description, &rm.CreatedBy); err != nil {
			return nil, err
		}
		out = append(out, rm)
	}
	return out, rows.Err()
}

func (r *Repository) AddMember(ctx context.Context, roomID, userID int64) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO room_members (room_id, user_id) VALUES ($1,$2)
		 ON CONFLICT DO NOTHING`, roomID, userID)
	return err
}

func (r *Repository) Exists(ctx context.Context, id int64) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM rooms WHERE id=$1)`, id).Scan(&exists)
	return exists, err
}