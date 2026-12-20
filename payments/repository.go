package payments

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"vyshmarket/events"
	"vyshmarket/platform"
)

// Ошибки сервиса платежей
var (
	ErrAccountExists = errors.New("счёт уже существует")
	ErrNoAccount     = errors.New("счёт не найден")
)

// Работа с базой платежей
type Repository struct {
	db *pgxpool.Pool
}

// NewRepository создаёт репозиторий
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// CreateAccount создаёт счёт, один на пользователя
func (r *Repository) CreateAccount(ctx context.Context, userID string) error {
	tag, err := r.db.Exec(ctx,
		`INSERT INTO accounts (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, userID)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrAccountExists
	}

	return nil
}

// TopUp атомарно пополняет счёт и возвращает новый баланс
func (r *Repository) TopUp(ctx context.Context, userID string, amount int64) (int64, error) {
	var balance int64
	err := r.db.QueryRow(ctx,
		`UPDATE accounts SET balance = balance + $1 WHERE user_id = $2 RETURNING balance`,
		amount, userID).Scan(&balance)

	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNoAccount
	}

	return balance, err
}

// Balance возвращает баланс счёта
func (r *Repository) Balance(ctx context.Context, userID string) (int64, error) {
	var balance int64
	err := r.db.QueryRow(ctx,
		`SELECT balance FROM accounts WHERE user_id = $1`, userID).Scan(&balance)

	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNoAccount
	}

	return balance, err
}

// SaveTask сохраняет задачу в inbox
// message_id = id заказа, поэтому дубль сообщения просто игнорируется
func (r *Repository) SaveTask(ctx context.Context, task events.PaymentTask) error {
	body, err := json.Marshal(task)

	if err != nil {
		return err
	}

	_, err = r.db.Exec(ctx,
		`INSERT INTO inbox (message_id, payload) VALUES ($1, $2) ON CONFLICT (message_id) DO NOTHING`,
		task.OrderID, body)

	return err
}

// ProcessNext берёт одну необработанную задачу из inbox
// списывает деньги и кладёт результат в outbox - всё в одной транзакции
func (r *Repository) ProcessNext(ctx context.Context) (bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, err
	}

	defer tx.Rollback(ctx) // после Commit откат безвреден

	var inboxID int64
	var payload []byte
	err = tx.QueryRow(ctx,
		`SELECT id, payload FROM inbox WHERE NOT processed ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED`,
	).Scan(&inboxID, &payload)

	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	var task events.PaymentTask
	if err := json.Unmarshal(payload, &task); err != nil {
		return false, err
	}

	result, err := debit(ctx, tx, task)
	if err != nil {
		return false, err
	}

	if err := platform.AddToOutbox(ctx, tx, result); err != nil {
		return false, err
	}

	if _, err := tx.Exec(ctx, `UPDATE inbox SET processed = TRUE WHERE id = $1`, inboxID); err != nil {
		return false, err
	}

	return true, tx.Commit(ctx)
}

// debit атомарно списывает деньги одним UPDATE с условием на баланс
// Параллельные операции не могут увести баланс в минус
func debit(ctx context.Context, tx pgx.Tx, task events.PaymentTask) (events.PaymentResult, error) {
	res := events.PaymentResult{OrderID: task.OrderID}

	tag, err := tx.Exec(ctx,
		`UPDATE accounts SET balance = balance - $1 WHERE user_id = $2 AND balance >= $1`,
		task.Amount, task.UserID)

	if err != nil {
		return res, err
	}

	if tag.RowsAffected() == 1 {
		res.Success = true
		return res, nil
	}

	// Не получилось списать, потому что либо нет счёта, либо не хватает денег
	var exists bool
	err = tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM accounts WHERE user_id = $1)`, task.UserID).Scan(&exists)
	if err != nil {
		return res, err
	}

	res.Reason = "недостаточно средств"
	if !exists {
		res.Reason = "счёт не найден"
	}

	return res, nil
}
