package internal_routes

import (
	"encoding/json"
	"net/http"
)

type APIResponse[T any] struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    T      `json:"data,omitempty"`
}

func RespondJSON[T any](w http.ResponseWriter, status int, payload APIResponse[T]) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func RespondSuccess[T any](w http.ResponseWriter, message string, data T) {
	RespondJSON(w, http.StatusOK, APIResponse[T]{
		Status:  "success",
		Message: message,
		Data:    data,
	})
}
func RespondError(w http.ResponseWriter, status int, message string) {
	type empty struct{}
	RespondJSON(w, status, APIResponse[empty]{
		Status:  "error",
		Message: message,
	})
}
