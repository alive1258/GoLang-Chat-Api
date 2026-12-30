package service

import (
	"time"

	"github.com/google/uuid"
)

type Service struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ProviderID      uuid.UUID `gorm:"type:uuid;index;not null" json:"provider_id"`
	Name            string    `gorm:"size:255;not null" json:"name"`
	Description     string    `gorm:"type:text" json:"description"`
	DurationMinutes int       `gorm:"not null" json:"duration_minutes"`
	BufferMinutes   int       `gorm:"default:0" json:"buffer_minutes"`
	Price           float64   `gorm:"type:numeric(12,2);not null" json:"price"`
	Currency        string    `gorm:"size:3;default:BDT" json:"currency"`
	IsActive        bool      `gorm:"default:true" json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (Service) TableName() string { return "services" }