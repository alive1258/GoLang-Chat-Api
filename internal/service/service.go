package service

import (
	"context"

	"github.com/google/uuid"

	"appointment-booking-api/pkg/errors"
)

type Manager struct{ repo *Repository }

func NewManager(repo *Repository) *Manager { return &Manager{repo: repo} }

func (m *Manager) Create(ctx context.Context, s *Service) error {
	if s.DurationMinutes <= 0 {
		return errors.ErrBadRequest
	}
	if s.Currency == "" {
		s.Currency = "BDT"
	}
	return m.repo.Create(ctx, s)
}

func (m *Manager) FindByID(ctx context.Context, id uuid.UUID) (*Service, error) {
	s, err := m.repo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	return s, nil
}

func (m *Manager) ListByProvider(ctx context.Context, providerID uuid.UUID) ([]Service, error) {
	return m.repo.ListByProvider(ctx, providerID)
}

func (m *Manager) Update(ctx context.Context, id uuid.UUID, updates *Service) (*Service, error) {
	existing, err := m.repo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	if updates.Name != "" {
		existing.Name = updates.Name
	}
	if updates.Description != "" {
		existing.Description = updates.Description
	}
	if updates.DurationMinutes > 0 {
		existing.DurationMinutes = updates.DurationMinutes
	}
	if updates.BufferMinutes >= 0 {
		existing.BufferMinutes = updates.BufferMinutes
	}
	if updates.Price > 0 {
		existing.Price = updates.Price
	}
	if updates.Currency != "" {
		existing.Currency = updates.Currency
	}
	if err := m.repo.Update(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (m *Manager) Delete(ctx context.Context, id uuid.UUID) error {
	return m.repo.Delete(ctx, id)
}