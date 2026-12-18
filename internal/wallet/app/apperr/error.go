package apperr

import (
	"aglad/itktest/internal/wallet/domain"
	"errors"
)

var ErrNotFound = errors.New("not found")

const (
	KindBadRequest            = "Bad request"
	KindNotFound              = "Not found"
	KindBusinessRuleViolation = "Business rule violation"
)

type Error struct {
	Kind    string
	Message string
	Code    string
	Details map[string]any
	Causes  []error
}

func (e *Error) Error() string {
	return e.Message
}

func (e *Error) Unwrap() error {
	return errors.Join(e.Causes...)
}

func New(msg string, opts ...Option) *Error {
	err := &Error{
		Message: msg,
		Details: make(map[string]any),
	}

	for _, opt := range opts {
		opt(err)
	}

	return err
}

func NewNotFound(msg string, opts ...Option) *Error {
	opts = append(opts, WithKind(KindNotFound), WithCause(ErrNotFound))
	return New(msg, opts...)
}

func NewBadRequest(msg string, opts ...Option) *Error {
	opts = append(opts, WithKind(KindBadRequest))
	return New(msg, opts...)
}

func NewBusinessRuleViolation(msg string, opts ...Option) *Error {
	opts = append(opts, WithKind(KindBusinessRuleViolation))
	return New(msg, opts...)
}

type Option func(*Error)

func WithCause(causes ...error) Option {
	return func(err *Error) {
		err.Causes = append(err.Causes, causes...)
	}
}

func WithKind(k string) Option {
	return func(err *Error) {
		err.Kind = k
	}
}

func MapDomainErr(err error) error {
	switch {
	case errors.Is(err, domain.ErrInsufficientFunds),
	errors.Is(err, domain.ErrInvalidMoneyOperationAmount),
	errors.Is(err, domain.ErrOverflow):
		return NewBusinessRuleViolation(err.Error())
	default:
		return err
	}
}
