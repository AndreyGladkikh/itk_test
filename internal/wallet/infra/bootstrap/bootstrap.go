package bootstrap

import (
	"aglad/itktest/internal/wallet/app/command"
	"aglad/itktest/internal/wallet/app/port"
	"aglad/itktest/internal/wallet/app/query"
	"aglad/itktest/internal/wallet/domain"
	"aglad/itktest/internal/wallet/infra/httpserver"
	"aglad/itktest/internal/wallet/infra/logger"
	"aglad/itktest/internal/wallet/infra/persistence"
	"aglad/itktest/internal/wallet/infra/persistence/repository"
	"aglad/itktest/internal/wallet/infra/postgres"
	"aglad/itktest/internal/wallet/infra/sqlc"
	"aglad/itktest/internal/wallet/infra/transactions"

	"github.com/google/wire"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Api struct {
	HttpServer *httpserver.Server
}

var ApiSet = wire.NewSet(
	wire.Struct(new(Api), "*"),
	httpserver.NewServer,
	httpserver.NewRouter,
	logger.NewLogger,
	postgres.NewPool,
	sqlc.New,
	repository.New,
	repository.NewWallet,
	transactions.NewManager,
	command.NewCreateHandler,
	command.NewDepositHandler,
	command.NewWithdrawHandler,
	query.NewGetWalletBalanceHandler,
	persistence.NewQueryService,

	wire.Bind(new(sqlc.DBTX), new(*pgxpool.Pool)),
	wire.Bind(new(domain.WalletRepository), new(*repository.Wallet)),
	wire.Bind(new(port.Reader), new(*persistence.QueryService)),
)
