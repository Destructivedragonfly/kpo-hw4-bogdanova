package payments

import (
	"errors"
	"net/http"

	"vyshmarket/platform"
)

// HTTP-обработчики сервиса платежей.
type Handler struct {
	repo *Repository
}

// Создаём обработчик
func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

// Регистрируем маршруты
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /accounts", h.createAccount)
	mux.HandleFunc("POST /accounts/topup", h.topUp)
	mux.HandleFunc("GET /accounts/balance", h.balance)
}

type topUpRequest struct {
	Amount int64 `json:"amount"`
}

// createAccount создаёт счёт пользователя
func (h *Handler) createAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := platform.UserID(r)
	if !ok {
		platform.WriteError(w, http.StatusUnauthorized, "нужен заголовок X-User-Id")
		return
	}

	err := h.repo.CreateAccount(r.Context(), userID)
	if errors.Is(err, ErrAccountExists) {
		platform.WriteError(w, http.StatusConflict, err.Error())
		return
	}

	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "не удалось создать счёт")
		return
	}

	platform.WriteJSON(w, http.StatusCreated, Account{UserID: userID, Balance: 0})
}

// topUp пополняет счёт
func (h *Handler) topUp(w http.ResponseWriter, r *http.Request) {
	userID, ok := platform.UserID(r)
	if !ok {
		platform.WriteError(w, http.StatusUnauthorized, "нужен заголовок X-User-Id")
		return
	}

	var req topUpRequest
	if err := platform.DecodeJSON(r, &req); err != nil || req.Amount <= 0 {
		platform.WriteError(w, http.StatusBadRequest, "amount должен быть больше нуля")
		return
	}

	balance, err := h.repo.TopUp(r.Context(), userID, req.Amount)
	h.writeAccount(w, userID, balance, err)
}

// balance показывает баланс счёта
func (h *Handler) balance(w http.ResponseWriter, r *http.Request) {
	userID, ok := platform.UserID(r)
	if !ok {
		platform.WriteError(w, http.StatusUnauthorized, "нужен заголовок X-User-Id")
		return
	}

	balance, err := h.repo.Balance(r.Context(), userID)
	h.writeAccount(w, userID, balance, err)
}

// writeAccount отправляет счёт или ошибку
// Общий код для topUp и balance
func (h *Handler) writeAccount(w http.ResponseWriter, userID string, balance int64, err error) {
	if errors.Is(err, ErrNoAccount) {
		platform.WriteError(w, http.StatusNotFound, err.Error())
		return
	}

	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "ошибка работы со счётом")
		return
	}

	platform.WriteJSON(w, http.StatusOK, Account{UserID: userID, Balance: balance})
}
