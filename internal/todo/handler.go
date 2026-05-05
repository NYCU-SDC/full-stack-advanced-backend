package todo

import (
	"context"
	"github.com/go-playground/validator/v10"
	"time"
)

type Store interface {
	GetAll(ctx context.Context) ([]Todo, error)
	GetByID(ctx context.Context, id int32) (Todo, error)
	Create(ctx context.Context, title string, description string, time time.Time) (Todo, error)
	Update(ctx context.Context, id int32, title string, description string, time time.Time) (Todo, error)
	Delete(ctx context.Context, id int32)
}
type Handler struct {
	store     Store
	validator validator.Validate
}

func NewHandler(store Store, validator validator.Validate) *Handler {
	return &Handler{
		store:     store,
		validator: validator,
	}
}
