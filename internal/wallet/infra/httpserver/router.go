package httpserver

import (
	"aglad/itktest/internal/wallet/app/apperr"
	"aglad/itktest/internal/wallet/app/command"
	"aglad/itktest/internal/wallet/app/query"
	"aglad/itktest/internal/wallet/infra/transactions"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"uuid"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(
	txManager *transactions.Manager,
	create *command.CreateHandler,
	deposit *command.DepositHandler,
	withdraw *command.WithdrawHandler,
	getBalance *query.GetWalletBalanceHandler,
) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)

	r.Post("/api/v1/wallet", func(w http.ResponseWriter, r *http.Request) {
		var operationWithWallet OperationWithWallet
		err := json.UnmarshalDecode(jsontext.NewDecoder(r.Body), &operationWithWallet)
		if err != nil && !errors.Is(err, io.EOF) {
			handlerError(w, r, apperr.NewBadRequest("failed to decode request body"))
			return
		}
		if errors.Is(err, io.EOF) {
			walletID, err := create.Handle(r.Context(), command.Create{})
			if err != nil {
				handlerError(w, r, err)
				return
			}
			handlerResponse(w, r, WalletCreated{ValletId: walletID})
			return
		}

		switch operationWithWallet.OperationType {
		case DEPOSIT:
			err := txManager.WithTransaction(r.Context(), func(ctx context.Context) error {
				return deposit.Handle(ctx, command.Deposit{
					WalletID: operationWithWallet.ValletId,
					Amount:   int64(operationWithWallet.Amount),
				})
			})
			if err != nil {
				handlerError(w, r, err)
				return
			}
		case WITHDRAW:
			err := txManager.WithTransaction(r.Context(), func(ctx context.Context) error {
				return withdraw.Handle(ctx, command.Withdraw{
					WalletID: operationWithWallet.ValletId,
					Amount:   int64(operationWithWallet.Amount),
				})
			})
			if err != nil {
				handlerError(w, r, err)
				return
			}
		default:
			handlerError(w, r, apperr.NewBadRequest("operationType must be one of: DEPOSIT, WITHDRAW"))
			return
		}

		handlerResponse(w,r,nil)
	})

	r.Get("/api/v1/wallets/{walletID}", func(w http.ResponseWriter, r *http.Request) {
		walletIDStr := chi.URLParam(r, "walletID")
		walletID, err := uuid.Parse(walletIDStr)
		if err != nil {
			handlerError(w, r, err)
			return
		}
		wallet, err := getBalance.Handle(r.Context(), query.GetWalletBalance{WalletID: walletID})
		if err != nil {
			handlerError(w, r, err)
			return
		}

		handlerResponse(w,r,GetWalletBalanceResponse{Balance: int(wallet.Balance)})
	})

	return r
}

func handlerResponse(w http.ResponseWriter, r *http.Request, response any) {
	var status int = http.StatusOK

	switch response.(type) {
	case nil:
		status = http.StatusNoContent
	case WalletCreated:
		status = http.StatusCreated
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	e := json.MarshalWrite(w, response)
	if e != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

func handlerError(w http.ResponseWriter, r *http.Request, err error) {
	err = apperr.MapDomainErr(err)
	var pd ProblemDetails
	if _, ok := errors.AsType[*apperr.Error](err); ok {
		pd = createFromAppError(err)
	} else {
		pd = DefaultProblemDetails()
	}

	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(*pd.Status)
	e := json.MarshalWrite(w, pd)
	if e != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

func DefaultProblemDetails() ProblemDetails {
	statusInternalServerError := http.StatusInternalServerError
	return ProblemDetails{
		Status: &statusInternalServerError,
		Title:  http.StatusText(http.StatusInternalServerError),
	}
}

func createFromAppError(err error) ProblemDetails {
	if err, ok := errors.AsType[*apperr.Error](err); ok {
		status := statusByAppErr(err)

		return ProblemDetails{
			Title:  err.Error(),
			Status: &status,
		}
	}
	return ProblemDetails{}
}

func statusByAppErr(err *apperr.Error) int {
	switch err.Kind {
	case apperr.KindBadRequest:
		return http.StatusBadRequest
	case apperr.KindNotFound:
		return http.StatusNotFound
	case apperr.KindBusinessRuleViolation:
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}
