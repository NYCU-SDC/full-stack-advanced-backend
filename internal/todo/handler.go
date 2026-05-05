package todo

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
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

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	idRaw := r.PathValue("id")
	if idRaw == "" {
		internal.ResponseWithError(w, "id is required", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(idRaw, 10, 32)
	if err != nil {
		internal.ResponseWithError(w, "id must be a number", http.StatusBadRequest)
		return
	}

	todo, err := h.store.GetByID(r.Context(), int32(id))
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response, err := json.Marshal(todo)
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(response)
}
