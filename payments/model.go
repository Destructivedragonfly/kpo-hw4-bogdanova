// Сервис платежей
package payments

// Счёт пользователя
// Сумма хранится в копейках
type Account struct {
	UserID  string `json:"user_id"`
	Balance int64  `json:"balance"`
}

// Таблицы сервиса платежей
const Schema = `
CREATE TABLE IF NOT EXISTS accounts (
	user_id TEXT PRIMARY KEY,
	balance BIGINT NOT NULL DEFAULT 0 CHECK (balance >= 0)
);
CREATE TABLE IF NOT EXISTS inbox (
	id         BIGSERIAL PRIMARY KEY,
	message_id TEXT NOT NULL UNIQUE,
	payload    JSONB NOT NULL,
	processed  BOOLEAN NOT NULL DEFAULT FALSE
);
`
