package calculator_test

import (
	"errors"
	"math"
	"testing"

	"calculator/internal/calculator"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		name      string
		operation string
		operands  []float64
		want      float64
		tolerance float64
	}{
		{name: "addition", operation: "add", operands: []float64{5, 3}, want: 8},
		{name: "decimal addition", operation: "add", operands: []float64{0.1, 0.2}, want: 0.3, tolerance: 1e-15},
		{name: "negative difference", operation: "subtract", operands: []float64{3, 5}, want: -2},
		{name: "zero difference", operation: "subtract", operands: []float64{5, 5}, want: 0},
		{name: "negative product", operation: "multiply", operands: []float64{-2.5, 4}, want: -10},
		{name: "zero product", operation: "multiply", operands: []float64{5, 0}, want: 0},
		{name: "underflow to zero", operation: "multiply", operands: []float64{math.SmallestNonzeroFloat64, 0.5}, want: 0},
		{name: "fractional quotient", operation: "divide", operands: []float64{5, 2}, want: 2.5},
		{name: "zero numerator", operation: "divide", operands: []float64{0, 2}, want: 0},
		{name: "integer power", operation: "power", operands: []float64{2, 3}, want: 8},
		{name: "negative base with integer exponent", operation: "power", operands: []float64{-2, 3}, want: -8},
		{name: "negative integer exponent", operation: "power", operands: []float64{-2, -3}, want: -0.125},
		{name: "positive base with fractional exponent", operation: "power", operands: []float64{4, 0.5}, want: 2},
		{name: "zero base with positive exponent", operation: "power", operands: []float64{0, 2}, want: 0},
		{name: "square root", operation: "sqrt", operands: []float64{25}, want: 5},
		{name: "irrational square root", operation: "sqrt", operands: []float64{2}, want: math.Sqrt2, tolerance: 1e-15},
		{name: "square root of zero", operation: "sqrt", operands: []float64{0}, want: 0},
		{name: "percentage", operation: "percentage", operands: []float64{20, 200}, want: 40},
		{name: "percentage above 100", operation: "percentage", operands: []float64{150, 200}, want: 300},
		{name: "negative percentage", operation: "percentage", operands: []float64{-10, 200}, want: -20},
		{name: "percentage of largest finite amount", operation: "percentage", operands: []float64{100, math.MaxFloat64}, want: math.MaxFloat64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calculator.Calculate(tt.operation, tt.operands)
			if err != nil {
				t.Fatalf("Calculate(%q, %v) returned unexpected error: %v", tt.operation, tt.operands, err)
			}
			if !(math.Abs(got-tt.want) <= tt.tolerance) {
				t.Errorf("Calculate(%q, %v) = %g, want %g (tolerance %g)", tt.operation, tt.operands, got, tt.want, tt.tolerance)
			}
		})
	}
}

func TestCalculateErrors(t *testing.T) {
	tests := []struct {
		name      string
		operation string
		operands  []float64
		want      error
	}{
		{name: "unsupported operation", operation: "modulo", operands: []float64{5, 2}, want: calculator.ErrUnsupportedOperation},
		{name: "case-sensitive identifier", operation: "Add", operands: []float64{5, 2}, want: calculator.ErrUnsupportedOperation},
		{name: "missing unary operand", operation: "sqrt", want: calculator.ErrInvalidOperandCount},
		{name: "extra unary operand", operation: "sqrt", operands: []float64{25, 4}, want: calculator.ErrInvalidOperandCount},
		{name: "missing binary operand", operation: "add", operands: []float64{5}, want: calculator.ErrInvalidOperandCount},
		{name: "extra binary operand", operation: "divide", operands: []float64{10, 5, 2}, want: calculator.ErrInvalidOperandCount},
		{name: "NaN operand", operation: "sqrt", operands: []float64{math.NaN()}, want: calculator.ErrInvalidOperand},
		{name: "positive infinity operand", operation: "power", operands: []float64{math.Inf(1), 0}, want: calculator.ErrInvalidOperand},
		{name: "negative infinity operand", operation: "add", operands: []float64{5, math.Inf(-1)}, want: calculator.ErrInvalidOperand},
		{name: "division by zero", operation: "divide", operands: []float64{5, 0}, want: calculator.ErrDivisionByZero},
		{name: "division by negative zero", operation: "divide", operands: []float64{5, math.Copysign(0, -1)}, want: calculator.ErrDivisionByZero},
		{name: "square root of a negative number", operation: "sqrt", operands: []float64{-4}, want: calculator.ErrInvalidSquareRoot},
		{name: "zero to zero", operation: "power", operands: []float64{0, 0}, want: calculator.ErrInvalidPower},
		{name: "zero to a negative exponent", operation: "power", operands: []float64{0, -2}, want: calculator.ErrInvalidPower},
		{name: "negative base with fractional exponent", operation: "power", operands: []float64{-4, 0.5}, want: calculator.ErrInvalidPower},
		{name: "power overflow", operation: "power", operands: []float64{10, 400}, want: calculator.ErrNonFiniteResult},
		{name: "product overflow", operation: "multiply", operands: []float64{1e308, 2}, want: calculator.ErrNonFiniteResult},
		{name: "negative overflow", operation: "multiply", operands: []float64{-1e308, 2}, want: calculator.ErrNonFiniteResult},
		{name: "percentage overflow", operation: "percentage", operands: []float64{200, math.MaxFloat64}, want: calculator.ErrNonFiniteResult},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calculator.Calculate(tt.operation, tt.operands)
			if !errors.Is(err, tt.want) {
				t.Errorf("Calculate(%q, %v) = (%g, %v), want error %v", tt.operation, tt.operands, result, err, tt.want)
			}
		})
	}
}
