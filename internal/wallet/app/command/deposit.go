package command

import (
	"aglad/itktest/internal/wallet/domain"
	"context"
	"uuid"
)

type Deposit struct {
	WalletID uuid.UUID
	Amount   int64
}

type DepositHandler struct {
	walletRepository domain.WalletRepository
}

func NewDepositHandler(
	walletRepository domain.WalletRepository,
) *DepositHandler {
	return &DepositHandler{
		walletRepository: walletRepository,
	}
}

func (h *DepositHandler) Handle(ctx context.Context, cmd Deposit) error {
	w, err := h.walletRepository.Get(ctx, cmd.WalletID)
	if err != nil {
		return err
	}

	err = w.Deposit(domain.NewMoney(cmd.Amount))
	if err != nil {
		return err
	}

	err = h.walletRepository.Save(ctx, w)
	if err != nil {
		return err
	}

	return nil
}
