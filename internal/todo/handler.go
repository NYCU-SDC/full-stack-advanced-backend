package todo

import (
	"context"
	"encoding/json"
	"io"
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

type Response struct {
	Id          int32  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	DueDate     string `json:"dueDate"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type CreateRequest struct {
	Title       string    `json:"title" validate:"required"`
	Description string    `json:"description" validate:"required"`
	DueDate     time.Time `json:"dueDate" validate:"required"`
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	todos, err := h.store.GetAll(r.Context())
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusInternalServerError)
	}

	todoResponses := make([]Response, len(todos))
	for i, todo := range todos {
		todoResponses[i] = Response{
			Id:          todo.ID,
			Title:       todo.Title.String,
			Description: todo.Description.String,
			DueDate:     todo.DueDate.Time.Format(time.RFC3339),
			CreatedAt:   todo.CreatedAt.Time.Format(time.RFC3339),
			UpdatedAt:   todo.UpdatedAt.Time.Format(time.RFC3339),
		}
	}

	response, err := json.Marshal(todoResponses)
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
		if err.Error() == "no rows in result set" {
			internal.ResponseWithError(w, err.Error(), http.StatusNotFound)
			return
		}
		internal.ResponseWithError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	todoResponse := Response{
		Id:          todo.ID,
		Title:       todo.Title.String,
		Description: todo.Description.String,
		DueDate:     todo.DueDate.Time.Format(time.RFC3339),
		CreatedAt:   todo.CreatedAt.Time.Format(time.RFC3339),
		UpdatedAt:   todo.UpdatedAt.Time.Format(time.RFC3339),
	}

	response, err := json.Marshal(todoResponse)
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(response)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var req CreateRequest
	err = json.Unmarshal(body, &req)
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = h.validator.Struct(req)
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusBadRequest)
		return
	}

	todo, err := h.store.Create(r.Context(), req.Title, req.Description, req.DueDate)
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	todoResponse := Response{
		Id:          todo.ID,
		Title:       todo.Title.String,
		Description: todo.Description.String,
		DueDate:     todo.DueDate.Time.Format(time.RFC3339),
		CreatedAt:   todo.CreatedAt.Time.Format(time.RFC3339),
		UpdatedAt:   todo.UpdatedAt.Time.Format(time.RFC3339),
	}

	response, err := json.Marshal(todoResponse)
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_, err = w.Write(response)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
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

	body, err := io.ReadAll(r.Body)
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var req CreateRequest
	err = json.Unmarshal(body, &req)
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = h.validator.Struct(req)
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusBadRequest)
		return
	}

	todo, err := h.store.Update(r.Context(), int32(id), req.Title, req.Description, req.DueDate)
	if err != nil {
		if err.Error() == "no rows in result set" {
			internal.ResponseWithError(w, err.Error(), http.StatusNotFound)
			return
		}
		internal.ResponseWithError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	todoResponse := Response{
		Id:          todo.ID,
		Title:       todo.Title.String,
		Description: todo.Description.String,
		DueDate:     todo.DueDate.Time.Format(time.RFC3339),
		CreatedAt:   todo.CreatedAt.Time.Format(time.RFC3339),
		UpdatedAt:   todo.UpdatedAt.Time.Format(time.RFC3339),
	}

	response, err := json.Marshal(todoResponse)
	if err != nil {
		internal.ResponseWithError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(response)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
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

	err = h.store.Delete(r.Context(), int32(id))
	if err != nil {
		if err.Error() == "no rows in result set" {
			internal.ResponseWithError(w, err.Error(), http.StatusNotFound)
			return
		}
		internal.ResponseWithError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
