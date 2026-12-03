type OperationDefinition = {
  label: string
  operandLabels: readonly [string, string?]
  format: (operands: number[]) => string
}

export const operations = {
  add: {
    label: 'Addition',
    operandLabels: ['First operand', 'Second operand'],
    format: ([a, b]) => `${a} + ${b}`,
  },
  subtract: {
    label: 'Subtraction',
    operandLabels: ['First operand', 'Second operand'],
    format: ([a, b]) => `${a} − ${b}`,
  },
  multiply: {
    label: 'Multiplication',
    operandLabels: ['First operand', 'Second operand'],
    format: ([a, b]) => `${a} × ${b}`,
  },
  divide: {
    label: 'Division',
    operandLabels: ['Dividend', 'Divisor'],
    format: ([a, b]) => `${a} ÷ ${b}`,
  },
  power: {
    label: 'Power',
    operandLabels: ['Base', 'Exponent'],
    format: ([base, exponent]) => `${base < 0 ? `(${base})` : base} ^ ${exponent}`,
  },
  sqrt: {
    label: 'Square root',
    operandLabels: ['Radicand'],
    format: ([value]) => `√(${value})`,
  },
  percentage: {
    label: 'Percentage',
    operandLabels: ['Percentage (%)', 'Base amount'],
    format: ([percentage, base]) => `${percentage}% of ${base}`,
  },
} satisfies Record<string, OperationDefinition>

export type Operation = keyof typeof operations

export interface CalculationRequest {
  operation: Operation
  operands: number[]
}
