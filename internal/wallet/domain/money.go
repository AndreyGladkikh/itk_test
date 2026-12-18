package domain

import (
	"errors"
	"math"
)

var (
	ErrOverflow                    = errors.New("overflow")
	ErrInvalidMoneyOperationAmount = errors.New("invalid money operation amount")
)

type Money struct {
	amount int64
}

func NewMoney(amount int64) Money {
	m := Money{}
	m = m.SetAmount(amount)
	return m
}

func (m Money) Amount() int64 {
	return m.amount
}

func (m Money) SetAmount(amount int64) Money {
	m.amount = amount
	return m
}

func (m Money) Add(other Money) (Money, error) {
	if other.IsNegative() {
		return Money{}, ErrInvalidMoneyOperationAmount
	}

	if other.Amount() > math.MaxInt64-m.Amount() {
		return Money{}, ErrOverflow
	}

	return Money{
		amount: m.amount + other.amount,
	}, nil
}

func (m Money) Subtract(other Money) (Money, error) {
	if other.IsNegative() {
		return Money{}, ErrInvalidMoneyOperationAmount
	}

	if m.Amount() < math.MinInt64+other.Amount() {
		return Money{}, ErrOverflow
	}

	return Money{
		amount: m.amount - other.amount,
	}, nil
}

func (m Money) IsNegative() bool {
	return m.Amount() < 0
}
