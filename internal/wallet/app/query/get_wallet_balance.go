package query

import (
	"aglad/itktest/internal/wallet/app/port"
	"aglad/itktest/internal/wallet/app/view"
	"context"
	"uuid"
)

type GetWalletBalance struct {
	WalletID uuid.UUID
}

type GetWalletBalanceHandler struct {
	reader port.Reader
}

func NewGetWalletBalanceHandler(
	reader port.Reader,
) *GetWalletBalanceHandler {
	return &GetWalletBalanceHandler{
		reader: reader,
	}
}

func (h *GetWalletBalanceHandler) Handle(ctx context.Context, qry GetWalletBalance) (view.Wallet, error) {
	balance, err := h.reader.GetWalletBalance(ctx, qry.WalletID)
	if err != nil {
		return view.Wallet{}, err
	}

	return view.Wallet{
		Balance: balance,
	}, nil
}
