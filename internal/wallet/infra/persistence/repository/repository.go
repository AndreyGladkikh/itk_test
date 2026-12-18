package repository

import (
	"aglad/itktest/internal/wallet/infra/sqlc"
	"aglad/itktest/internal/wallet/infra/transactions"
	"context"
)

type Repository struct {
	q *sqlc.Queries
}

func New(q *sqlc.Queries) *Repository {
	return &Repository{
		q: q,
	}
}

func (s *Repository) Queries(ctx context.Context) *sqlc.Queries {
	if tx, ok := transactions.FromContext(ctx); ok {
		return s.q.WithTx(tx)
	}
	return s.q
}
