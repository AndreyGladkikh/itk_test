package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWallet(t *testing.T) {
	money := NewMoney(0)

	wallet := NewWallet()
	assert.NotEmpty(t, wallet.ID)
	assert.Equal(t, NewMoney(0), wallet.Balance())

	err := wallet.Withdraw(money.SetAmount(0))
	assert.NoError(t, err)
	assert.Equal(t, money.SetAmount(0), wallet.Balance())

	err = wallet.Withdraw(money.SetAmount(-1))
	assert.ErrorIs(t, ErrInvalidMoneyOperationAmount, err)

	err = wallet.Withdraw(money.SetAmount(1))
	assert.ErrorIs(t, ErrInsufficientFunds, err)

	err = wallet.Deposit(money.SetAmount(-1))
	assert.ErrorIs(t, ErrInvalidMoneyOperationAmount, err)

	err = wallet.Deposit(money.SetAmount(1))
	assert.NoError(t, err)
	assert.Equal(t, money.SetAmount(1), wallet.Balance())

	err = wallet.Withdraw(money.SetAmount(1))
	assert.NoError(t, err)
	assert.Equal(t, money.SetAmount(0), wallet.Balance())
}
