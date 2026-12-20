package platform

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OutboxSchema - таблица outbox, одинаковая в обоих сервисах.
const OutboxSchema = `
CREATE TABLE IF NOT EXISTS outbox (
	id      BIGSERIAL PRIMARY KEY,
	payload JSONB NOT NULL,
	sent    BOOLEAN NOT NULL DEFAULT FALSE
);`

// AddToOutbox кладёт событие в outbox в рамках уже открытой транзакции.
func AddToOutbox(ctx context.Context, tx pgx.Tx, event any) error {
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO outbox (payload) VALUES ($1)`, body)
	return err
}

// OutboxRelay периодически отправляет события из outbox в очередь.
type OutboxRelay struct {
	DB     *pgxpool.Pool
	Broker *Broker
	Queue  string
}

// Run запускает цикл отправки, пока контекст не отменён.
func (o *OutboxRelay) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := o.flush(ctx); err != nil {
				log.Printf("outbox -> %s: %v", o.Queue, err)
			}
		}
	}
}

type outboxRow struct {
	id      int64
	payload []byte
}

// flush отправляет все неотправленные события и помечает их отправленными.
// Если упадём между отправкой и пометкой - событие уйдёт повторно,
// а получатель обработает его идемпотентно.
func (o *OutboxRelay) flush(ctx context.Context) error {
	rows, err := o.DB.Query(ctx, `SELECT id, payload FROM outbox WHERE NOT sent ORDER BY id LIMIT 100`)
	if err != nil {
		return err
	}
	var batch []outboxRow
	for rows.Next() {
		var r outboxRow
		if err := rows.Scan(&r.id, &r.payload); err != nil {
			rows.Close()
			return err
		}
		batch = append(batch, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, r := range batch {
		if err := o.Broker.Publish(ctx, o.Queue, r.payload); err != nil {
			return err
		}
		if _, err := o.DB.Exec(ctx, `UPDATE outbox SET sent = TRUE WHERE id = $1`, r.id); err != nil {
			return err
		}
	}
	return nil
}
