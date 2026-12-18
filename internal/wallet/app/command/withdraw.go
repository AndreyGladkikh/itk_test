package command

import (
	"aglad/itktest/internal/wallet/domain"
	"context"
	"uuid"
)

type Withdraw struct {
	WalletID uuid.UUID
	Amount int64
}

type WithdrawHandler struct {
	walletRepository domain.WalletRepository
}

func NewWithdrawHandler(
	walletRepository domain.WalletRepository,
) *WithdrawHandler {
	return &WithdrawHandler{
		walletRepository: walletRepository,
	}
}

func (h *WithdrawHandler) Handle(ctx context.Context, cmd Withdraw) error {
	w, err := h.walletRepository.Get(ctx, cmd.WalletID)
	if err != nil {
		return err
	}

	err = w.Withdraw(domain.NewMoney(cmd.Amount))
	if err != nil {
		return err
	}

	err = h.walletRepository.Save(ctx, w)
	if err != nil {
		return err
	}

	return nil
}
