package domain

import (
	"context"
	"errors"
	"uuid"
)

var (
	ErrInsufficientFunds = errors.New("insufficient funds")
)

type Wallet struct {
	ID      uuid.UUID
	balance Money
}

func NewWallet() *Wallet {
	w := &Wallet{
		ID: uuid.New(),
	}
	return w
}

func RehydrateWallet(
	id      uuid.UUID,
	balance Money,
) *Wallet {
	return &Wallet{
		ID: id,
		balance: balance,
	}
}

func (w *Wallet) Balance() Money {
	return w.balance
}

func (w *Wallet) Deposit(money Money) error {
	newBalance, err := w.Balance().Add(money)
	if err != nil {
		return err
	}

	w.balance = newBalance

	return nil
}

func (w *Wallet) Withdraw(money Money) error {
	newBalance, err := w.Balance().Subtract(money)
	if err != nil {
		return err
	}

	if newBalance.IsNegative() {
		return ErrInsufficientFunds
	}

	w.balance = newBalance

	return nil
}

type WalletRepository interface {
	Get(ctx context.Context, id uuid.UUID) (*Wallet, error)
	Save(ctx context.Context, wal *Wallet) error
}
