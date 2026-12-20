// Сервис заказов
package orders

// Статусы заказа
const (
	StatusNew       = "NEW"       // сразу после создания
	StatusFinished  = "FINISHED"  // оплата прошла
	StatusCancelled = "CANCELLED" // оплата не прошла
)

// Заказ пользователя
type Order struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

// Таблицы сервиса заказов
const Schema = `
CREATE TABLE IF NOT EXISTS orders (
	id          TEXT PRIMARY KEY DEFAULT gen_random_uuid()::text,
	user_id     TEXT NOT NULL,
	amount      BIGINT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	status      TEXT NOT NULL,
	created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS orders_user_idx ON orders (user_id);
`
