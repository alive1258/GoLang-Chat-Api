package service

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, s *Service) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (*Service, error) {
	var s Service
	err := r.db.WithContext(ctx).First(&s, "id = ?", id).Error
	return &s, err
}

func (r *Repository) ListByProvider(ctx context.Context, providerID uuid.UUID) ([]Service, error) {
	var list []Service
	err := r.db.WithContext(ctx).Where("provider_id = ?", providerID).Find(&list).Error
	return list, err
}

func (r *Repository) Update(ctx context.Context, s *Service) error {
	return r.db.WithContext(ctx).Save(s).Error
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&Service{}).Where("id = ?", id).Update("is_active", false).Error
}