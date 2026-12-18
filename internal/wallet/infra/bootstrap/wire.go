//go:build wireinject

package bootstrap

import (
	"aglad/itktest/internal/wallet/infra/config"

	"github.com/google/wire"
)

func InitializeApi(cfg config.Config) (*Api, func(), error) {
	wire.Build(
		ApiSet,
	)

	return new(Api), func() {}, nil
}
