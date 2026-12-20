package orders

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"vyshmarket/events"
	"vyshmarket/platform"
)

// Заказ не найден
var ErrNotFound = errors.New("заказ не найден")

// Работа с базой заказов
type Repository struct {
	db *pgxpool.Pool
}

// NewRepository создаёт репозиторий
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Create в одной транзакции создаёт заказ и задачу на оплату outbox
func (r *Repository) Create(ctx context.Context, userID string, amount int64, description string) (Order, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Order{}, err
	}

	defer tx.Rollback(ctx) // после Commit откат безвреден

	o := Order{UserID: userID, Amount: amount, Description: description, Status: StatusNew}
	err = tx.QueryRow(ctx,
		`INSERT INTO orders (user_id, amount, description, status) VALUES ($1, $2, $3, $4) RETURNING id`,
		o.UserID, o.Amount, o.Description, o.Status,
	).Scan(&o.ID)

	if err != nil {
		return Order{}, err
	}

	task := events.PaymentTask{OrderID: o.ID, UserID: o.UserID, Amount: o.Amount}
	if err := platform.AddToOutbox(ctx, tx, task); err != nil {
		return Order{}, err
	}

	return o, tx.Commit(ctx)
}

// ListByUser возвращает все заказы пользователя
func (r *Repository) ListByUser(ctx context.Context, userID string) ([]Order, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, amount, description, status FROM orders WHERE user_id = $1 ORDER BY created_at DESC`,
		userID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	list := []Order{} // пустой список вместо null в JSON
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Amount, &o.Description, &o.Status); err != nil {
			return nil, err
		}

		list = append(list, o)
	}

	return list, rows.Err()
}

// GetByUser возвращает заказ пользователя по id
func (r *Repository) GetByUser(ctx context.Context, userID, orderID string) (Order, error) {
	var o Order
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, amount, description, status FROM orders WHERE id = $1 AND user_id = $2`,
		orderID, userID,
	).Scan(&o.ID, &o.UserID, &o.Amount, &o.Description, &o.Status)

	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, ErrNotFound
	}

	return o, err
}

// SetStatus меняет статус только у нового заказа, поэтому повтор события безопасен
func (r *Repository) SetStatus(ctx context.Context, orderID, status string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE orders SET status = $1 WHERE id = $2 AND status = $3`,
		status, orderID, StatusNew)

	return err
}
