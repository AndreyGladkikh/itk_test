package command

import (
	"aglad/itktest/internal/wallet/domain"
	"context"
	"uuid"
)

type Create struct {
}

type CreateHandler struct {
	walletRepository domain.WalletRepository
}

func NewCreateHandler(
	walletRepository domain.WalletRepository,
) *CreateHandler {
	return &CreateHandler{
		walletRepository: walletRepository,
	}
}

func (h *CreateHandler) Handle(ctx context.Context, cmd Create) (uuid.UUID, error) {
	w := domain.NewWallet()

	err := h.walletRepository.Save(ctx, w)
	if err != nil {
		return uuid.UUID{}, err
	}

	return w.ID, nil
}
