package calculator

import "math"

type operation struct {
	operandCount int
	execute      func([]float64) (float64, error)
}

var operations = map[string]operation{
	"add":        {operandCount: 2, execute: Add},
	"subtract":   {operandCount: 2, execute: Subtract},
	"multiply":   {operandCount: 2, execute: Multiply},
	"divide":     {operandCount: 2, execute: Divide},
	"power":      {operandCount: 2, execute: Power},
	"sqrt":       {operandCount: 1, execute: Sqrt},
	"percentage": {operandCount: 2, execute: Percentage},
}

// Calculate validates the operands and returns a finite result for the named operation.
func Calculate(operationName string, operands []float64) (float64, error) {
	selected, ok := operations[operationName]
	if !ok {
		return 0, ErrUnsupportedOperation
	}
	if len(operands) != selected.operandCount {
		return 0, ErrInvalidOperandCount
	}
	for _, operand := range operands {
		if !isFinite(operand) {
			return 0, ErrInvalidOperand
		}
	}

	result, err := selected.execute(operands)
	if err != nil {
		return 0, err
	}
	if !isFinite(result) {
		return 0, ErrNonFiniteResult
	}
	return result, nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
