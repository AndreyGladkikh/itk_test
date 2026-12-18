package domain

import (
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMoney(t *testing.T) {
	tests := []struct {
		amount    int64
		wantMoney Money
	}{
		{0, Money{amount: 0}},
		{1, Money{amount: 1}},
		{-1, Money{amount: -1}},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d", tt.amount), func(t *testing.T) {
			money := NewMoney(tt.amount)
			assert.Equal(t, tt.wantMoney, money)
		})
	}
}

func TestMoney_Overflow(t *testing.T) {
	money := NewMoney(0)
	money, err := money.Add(NewMoney(math.MaxInt64))
	assert.NoError(t, err)
	assert.Equal(t, int64(math.MaxInt64), money.Amount())

	money, err = money.Add(NewMoney(1))
	assert.ErrorIs(t, ErrOverflow, err)

	money = NewMoney(0)
	money, err = money.Subtract(NewMoney(math.MaxInt64))
	assert.NoError(t, err)
	money, err = money.Subtract(NewMoney(1))
	assert.NoError(t, err)
	assert.Equal(t, int64(math.MinInt64), money.Amount())

	money, err = money.Subtract(NewMoney(1))
	assert.ErrorIs(t, ErrOverflow, err)
}
