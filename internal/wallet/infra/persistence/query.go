package persistence

import (
	"aglad/itktest/internal/wallet/app/apperr"
	"aglad/itktest/internal/wallet/app/port"
	"aglad/itktest/internal/wallet/infra/sqlc"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"uuid"
)

var _ port.Reader = (*QueryService)(nil)

type QueryService struct {
	queries *sqlc.Queries
}

func NewQueryService(
	queries *sqlc.Queries,
) *QueryService {
	return &QueryService{
		queries: queries,
	}
}

func (q *QueryService) GetWalletBalance(ctx context.Context, walletID uuid.UUID) (int64, error) {
	row, err := q.queries.GetWalletBalance(ctx, walletID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("get wallet balance: %w", err)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return 0, apperr.NewNotFound(fmt.Sprintf("wallet with id %q not found", walletID))
	}

	return row, nil
}
