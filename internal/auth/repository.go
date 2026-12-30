package auth

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
    db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
    return &Repository{db: db}
}

func (r *Repository) CreateUser(ctx context.Context, user *User) error {
    return r.db.WithContext(ctx).Create(user).Error
}

func (r *Repository) FindByEmail(ctx context.Context, email string) (*User, error) {
    var u User
    err := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error
    return &u, err
}

func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (*User, error) {
    var u User
    err := r.db.WithContext(ctx).First(&u, "id = ?", id).Error
    return &u, err
}

func (r *Repository) SaveRefreshToken(ctx context.Context, rt *RefreshToken) error {
    return r.db.WithContext(ctx).Create(rt).Error
}

func (r *Repository) FindRefreshToken(ctx context.Context, token string) (*RefreshToken, error) {
    var rt RefreshToken
    err := r.db.WithContext(ctx).Where("token = ? AND revoked = false", token).First(&rt).Error
    return &rt, err
}

func (r *Repository) RevokeRefreshToken(ctx context.Context, token string) error {
    return r.db.WithContext(ctx).Model(&RefreshToken{}).Where("token = ?", token).Update("revoked", true).Error
}