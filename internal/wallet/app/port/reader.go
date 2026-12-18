package port

import (
	"context"
	"uuid"
)

type Reader interface {
	GetWalletBalance(ctx context.Context, walletID uuid.UUID) (int64, error)
}
