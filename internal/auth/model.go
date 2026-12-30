package auth

import (
	"time"

	"github.com/google/uuid"
)

const (
    RoleCustomer = "CUSTOMER"
    RoleProvider = "PROVIDER"
    RoleAdmin    = "ADMIN"
)

type User struct {
    ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
    Name         string    `gorm:"size:150;not null" json:"name"`
    Email        string    `gorm:"size:255;uniqueIndex;not null" json:"email"`
    PasswordHash string    `gorm:"column:password_hash;not null" json:"-"`
    Role         string    `gorm:"size:30;not null;default:CUSTOMER" json:"role"`
    IsVerified   bool      `gorm:"default:false" json:"is_verified"`
    IsActive     bool      `gorm:"default:true" json:"is_active"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

func (User) TableName() string { return "users" }

type RefreshToken struct {
    ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    UserID    uuid.UUID `gorm:"type:uuid;index;not null"`
    Token     string    `gorm:"size:255;uniqueIndex;not null"`
    ExpiresAt time.Time `gorm:"not null"`
    Revoked   bool      `gorm:"default:false"`
    CreatedAt time.Time
}

func (RefreshToken) TableName() string { return "refresh_tokens" }