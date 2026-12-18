package repository

import (
	"aglad/itktest/internal/wallet/app/apperr"
	"aglad/itktest/internal/wallet/domain"
	"aglad/itktest/internal/wallet/infra/sqlc"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"uuid"
)

var _ domain.WalletRepository = (*Wallet)(nil)

type Wallet struct {
	Repository
}

func NewWallet(
	r *Repository,
) *Wallet {
	return &Wallet{
		Repository: *r,
	}
}

func (w *Wallet) Get(ctx context.Context, id uuid.UUID) (*domain.Wallet, error) {
	row, err := w.Queries(ctx).GetWallet(ctx, id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("get wallet: %w", err)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NewNotFound(fmt.Sprintf("wallet with id %q not found", id))
	}

	return domain.RehydrateWallet(
		row.ID,
		domain.NewMoney(row.BalanceAmount),
	), nil
}

func (w *Wallet) Save(ctx context.Context, wal *domain.Wallet) error {
	err := w.Queries(ctx).UpsertWallet(ctx, sqlc.UpsertWalletParams{
		ID: wal.ID,
		BalanceAmount: wal.Balance().Amount(),
	})
	if err != nil {
		return fmt.Errorf("upsert wallet: %w", err)
	}

	return nil
}
