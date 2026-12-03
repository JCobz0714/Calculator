package calculator

import "errors"

var (
	ErrUnsupportedOperation = errors.New("unsupported operation")
	ErrInvalidOperandCount  = errors.New("invalid operand count")
	ErrInvalidOperand       = errors.New("invalid operand")
	ErrDivisionByZero       = errors.New("cannot divide by zero")
	ErrInvalidSquareRoot    = errors.New("invalid square root")
	ErrInvalidPower         = errors.New("invalid power operation")
	ErrNonFiniteResult      = errors.New("non-finite result")
)
