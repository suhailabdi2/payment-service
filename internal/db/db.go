package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var FailedConnect = errors.New("Failed Connection")
var FailedPing = errors.New("Failed to ping back")

func Connect(db string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(context.Background(), db)
	if err != nil {
		return nil, FailedConnect
	}
	if err := pool.Ping(context.Background()); err != nil {
		return nil, FailedPing
	}
	return pool, nil
}
