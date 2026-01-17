package handlers

import (
	"encoding/json"
	"net/http"
)

// WriteJSON сериализует структуру в JSON и отправляет клиенту
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError отправляет единый формат ошибок в JSON
func WriteError(w http.ResponseWriter, status int, code, msg string) {
	WriteJSON(w, status, ErrorResponse{
		Error: APIError{
			Code:    code,
			Message: msg,
		},
	})
}
