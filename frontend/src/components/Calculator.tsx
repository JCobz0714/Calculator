import { useRef, useState, type FormEvent } from 'react'
import { calculate } from '../services/calculatorApi'
import { operations, type Operation } from '../types/calculator'
import { CalculationResult, type CalculationFeedback } from './CalculationResult'
import { OperandInput } from './OperandInput'
import { OperationSelector } from './OperationSelector'

const decimalPattern = /^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:e[+-]?\d+)?$/i

function parseOperand(input: string): number | string {
  const text = input.trim()
  if (text === '') return 'Enter a value.'

  const value = Number(text)
  if (!decimalPattern.test(text) || !Number.isFinite(value)) return 'Enter a finite decimal number.'
  return value
}

export function Calculator() {
  const [operation, setOperation] = useState<Operation>('add')
  const [inputs, setInputs] = useState(['', ''])
  const [fieldErrors, setFieldErrors] = useState<(string | undefined)[]>([])
  const [feedback, setFeedback] = useState<CalculationFeedback>()
  const inFlight = useRef(false)
  const { operandLabels, format } = operations[operation]

  function changeOperation(next: Operation) {
    setOperation(next)
    setFieldErrors([])
    setFeedback(undefined)
  }

  function changeOperand(index: number, value: string) {
    setInputs((previous) => previous.map((input, i) => i === index ? value : input))
    setFieldErrors((previous) => previous.map((error, i) => i === index ? undefined : error))
    setFeedback(undefined)
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (inFlight.current) return

    const values = operandLabels.map((_, index) => parseOperand(inputs[index]))
    const operands = values.filter((value) => typeof value === 'number')
    setFieldErrors(values.map((value) => typeof value === 'string' ? value : undefined))

    if (operands.length !== operandLabels.length) {
      setFeedback(undefined)
      return
    }

    const expression = format(operands)
    inFlight.current = true
    setFeedback({ kind: 'loading' })
    try {
      const outcome = await calculate({ operation, operands })
      if (outcome.ok) {
        setFeedback({ kind: 'success', expression, result: outcome.result })
      } else {
        setFeedback({ kind: 'error', message: outcome.message })
      }
    } finally {
      inFlight.current = false
    }
  }

  return (
    <form className="calculator" aria-label="Calculator" noValidate onSubmit={submit}>
      <fieldset disabled={feedback?.kind === 'loading'}>
        <OperationSelector value={operation} onChange={changeOperation} />
        <div className="operands">
          {operandLabels.map((label, index) => (
            <OperandInput
              key={index}
              label={label}
              value={inputs[index]}
              error={fieldErrors[index]}
              onChange={(value) => changeOperand(index, value)}
            />
          ))}
        </div>
        <button type="submit">Calculate</button>
      </fieldset>
      <CalculationResult feedback={feedback} />
    </form>
  )
}
