package todo

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Querier interface {
	GetAll(ctx context.Context) ([]Todo, error)
	GetByID(ctx context.Context, id int32) (Todo, error)
	Create(ctx context.Context, arg CreateParams) (Todo, error)
	Update(ctx context.Context, arg UpdateParams) (Todo, error)
	Delete(ctx context.Context, id int32) error
}

type Service struct {
	queries Querier
}

func NewService(queries Querier) *Service {
	return &Service{queries: queries}
}

func (s *Service) GetAll(ctx context.Context) ([]Todo, error) {
	return s.queries.GetAll(ctx)
}

func (s *Service) GetByID(ctx context.Context, id int32) (Todo, error) {
	return s.queries.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, title string, description string, time time.Time) (Todo, error) {
	return s.queries.Create(ctx, CreateParams{
		Title:       pgtype.Text{String: title, Valid: true},
		Description: pgtype.Text{String: description, Valid: true},
		DueDate:     pgtype.Timestamptz{Time: time, Valid: true},
	})
}

func (s *Service) Update(ctx context.Context, id int32, title string, description string, time time.Time) (Todo, error) {
	return s.queries.Update(ctx, UpdateParams{
		ID:          id,
		Title:       pgtype.Text{String: title, Valid: true},
		Description: pgtype.Text{String: description, Valid: true},
		DueDate:     pgtype.Timestamptz{Time: time, Valid: true},
	})
}

func (s *Service) Delete(ctx context.Context, id int32) error {
	return s.queries.Delete(ctx, id)
}
