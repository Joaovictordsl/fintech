package storage

import (
	"context"
	"fintech/internal/transaction"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	conn *pgxpool.Pool
}

func New(ctx context.Context, databaseURL string) (*Store, error) {

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("criando pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("conectando no banco: %w", err)
	}

	return &Store{conn: pool}, nil
}

func (s *Store) Close() {
	s.conn.Close()
}

func (s *Store) SaveTransactions(ctx context.Context, txs []transaction.Transaction) error {

	return nil
}
