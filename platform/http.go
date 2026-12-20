package platform

import (
	"encoding/json"
	"net/http"
)

// UserHeader - заголовок, в котором приходит id пользователя.
const UserHeader = "X-User-Id"

// UserID достаёт id пользователя из запроса.
func UserID(r *http.Request) (string, bool) {
	id := r.Header.Get(UserHeader)
	return id, id != ""
}

// WriteJSON отправляет ответ в формате JSON.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError отправляет ошибку в формате {"error": "..."}.
func WriteError(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, map[string]string{"error": msg})
}

// DecodeJSON читает тело запроса в структуру v.
func DecodeJSON(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}
