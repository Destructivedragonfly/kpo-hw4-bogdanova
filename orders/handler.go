package orders

import (
	"errors"
	"net/http"

	"vyshmarket/platform"
)

// HTTP-обработчики сервиса заказов
type Handler struct {
	repo *Repository
}

// Создаём обработчик
func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

// Регистрируем маршруты
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /orders", h.create)
	mux.HandleFunc("GET /orders", h.list)
	mux.HandleFunc("GET /orders/{id}", h.get)
}

type createRequest struct {
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
}

// create создаёт заказ и запускает оплату
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := platform.UserID(r)
	if !ok {
		platform.WriteError(w, http.StatusUnauthorized, "нужен заголовок X-User-Id")
		return
	}

	var req createRequest
	if err := platform.DecodeJSON(r, &req); err != nil || req.Amount <= 0 {
		platform.WriteError(w, http.StatusBadRequest, "amount должен быть больше нуля")
		return
	}

	order, err := h.repo.Create(r.Context(), userID, req.Amount, req.Description)
	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "не удалось создать заказ")
		return
	}

	platform.WriteJSON(w, http.StatusCreated, order)
}

// list возвращает список заказов пользователя
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	userID, ok := platform.UserID(r)
	if !ok {
		platform.WriteError(w, http.StatusUnauthorized, "нужен заголовок X-User-Id")
		return
	}

	list, err := h.repo.ListByUser(r.Context(), userID)
	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "не удалось получить заказы")
		return
	}

	platform.WriteJSON(w, http.StatusOK, list)
}

// get возвращает один заказ и его статус
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	userID, ok := platform.UserID(r)
	if !ok {
		platform.WriteError(w, http.StatusUnauthorized, "нужен заголовок X-User-Id")
		return
	}

	order, err := h.repo.GetByUser(r.Context(), userID, r.PathValue("id"))
	if errors.Is(err, ErrNotFound) {
		platform.WriteError(w, http.StatusNotFound, "заказ не найден")
		return
	}

	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "не удалось получить заказ")
		return
	}

	platform.WriteJSON(w, http.StatusOK, order)
}
