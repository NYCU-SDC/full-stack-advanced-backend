package todo

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
	"todo-list/internal"

	"github.com/go-playground/validator/v10"
)

type Store interface {
	GetAll(ctx context.Context) ([]Todo, error)
	GetByID(ctx context.Context, id int32) (Todo, error)
	Create(ctx context.Context, title string, description string, time time.Time) (Todo, error)
	Update(ctx context.Context, id int32, title string, description string, time time.Time) (Todo, error)
	Delete(ctx context.Context, id int32) error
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

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	todos, err := h.store.GetAll(r.Context())
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusInternalServerError)
	}

	response, err := json.Marshal(todos)
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(response)
	if err != nil {
		return
	}
}
