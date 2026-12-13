package storage

import (
	"context"
	"fintech/internal/summary"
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

	query := `
			INSERT INTO transactions 
			(occurred_at, 
			description, 
			amount_cents, 
			balance_after_cents) 
			VALUES ($1, $2, $3, $4)`

	dbTx, err := s.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("iniciando transação: %w", err)
	}
	defer dbTx.Rollback(ctx)

	for _, t := range txs {
		_, err := dbTx.Exec(ctx, query, t.Date, t.Description, t.AmountCents, t.BalanceAfterCents)
		if err != nil {
			return fmt.Errorf("salvando %q: %w", t.Description, err)
		}

	}

	return dbTx.Commit(ctx)
}
func (s *Store) Summary(ctx context.Context) (summary.Summary, error) {
	query := `
		SELECT
			COUNT(*),
			COALESCE(SUM(amount_cents) FILTER (WHERE amount_cents > 0), 0)::bigint,
			COALESCE(SUM(amount_cents) FILTER (WHERE amount_cents < 0), 0)::bigint
		FROM transactions`

	var sum summary.Summary
	err := s.conn.QueryRow(ctx, query).Scan(&sum.Quantity, &sum.InCents, &sum.OutCents)
	if err != nil {
		return summary.Summary{}, fmt.Errorf("calculando resumo: %w", err)
	}

	sum.Balance = sum.InCents + sum.OutCents
	return sum, nil
}
