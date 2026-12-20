package platform

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ConnectDB подключается к Postgres и создаёт таблицы из schema.
func ConnectDB(ctx context.Context, url, schema string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}
	if _, err := pool.Exec(ctx, schema); err != nil {
		return nil, err
	}
	return pool, nil
}
