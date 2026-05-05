package internal

import (
	"encoding/json"
	"net/http"
)

type ErrorResponse struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail"`
	Instance string `json:"instance"`
}

func NewBadRequestError(detail string) ErrorResponse {
	return ErrorResponse{
		Type:   "https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/400",
		Title:  "Invalid input",
		Status: http.StatusBadRequest,
		Detail: detail,
	}
}

func NewInternalServerError(detail string) ErrorResponse {
	return ErrorResponse{
		Type:   "https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/500",
		Title:  "Internal Server Error",
		Status: http.StatusInternalServerError,
		Detail: detail,
	}
}

func NewNotFoundError(detail string) ErrorResponse {
	return ErrorResponse{
		Type:   "https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/404",
		Title:  "Not Found",
		Status: http.StatusNotFound,
		Detail: detail,
	}
}

func ResponseWithError(w http.ResponseWriter, detail string, status int) {
	var Problem ErrorResponse

	switch status {
	case http.StatusBadRequest:
		Problem = NewBadRequestError(detail)
	case http.StatusInternalServerError:
		Problem = NewInternalServerError(detail)
	case http.StatusNotFound:
		Problem = NewNotFoundError(detail)
	default:
		Problem = NewInternalServerError("An unexpected error occurred")
	}

	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(Problem.Status)

	// Marshal the Problem struct to JSON and write it to the response
	// (Error handling for JSON marshaling is omitted for brevity)
	jsonBytes, _ := json.Marshal(Problem)
	w.Write(jsonBytes)
}
