package calculator

import "math"

// Add returns the sum of two prevalidated operands.
func Add(operands []float64) (float64, error) {
	return operands[0] + operands[1], nil
}

// Subtract returns the difference of two prevalidated operands.
func Subtract(operands []float64) (float64, error) {
	return operands[0] - operands[1], nil
}

// Multiply returns the product of two prevalidated operands.
func Multiply(operands []float64) (float64, error) {
	return operands[0] * operands[1], nil
}

// Divide returns the quotient of two prevalidated operands with a nonzero divisor.
func Divide(operands []float64) (float64, error) {
	if operands[1] == 0 {
		return 0, ErrDivisionByZero
	}
	return operands[0] / operands[1], nil
}

// Power raises a prevalidated base to a prevalidated exponent within the supported domain.
func Power(operands []float64) (float64, error) {
	base, exponent := operands[0], operands[1]
	if base == 0 && exponent <= 0 {
		return 0, ErrInvalidPower
	}
	if base < 0 && math.Trunc(exponent) != exponent {
		return 0, ErrInvalidPower
	}
	return math.Pow(base, exponent), nil
}

// Sqrt returns the square root of a prevalidated operand if it is nonnegative.
func Sqrt(operands []float64) (float64, error) {
	if operands[0] < 0 {
		return 0, ErrInvalidSquareRoot
	}
	return math.Sqrt(operands[0]), nil
}

// Percentage applies a prevalidated percentage (first operand) to a prevalidated amount.
func Percentage(operands []float64) (float64, error) {
	return (operands[0] / 100) * operands[1], nil
}
