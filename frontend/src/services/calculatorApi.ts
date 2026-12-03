import type { CalculationRequest } from '../types/calculator'

export type CalculationOutcome =
  | { ok: true; result: number }
  | { ok: false; message: string }

const errorMessages = new Map([
  ['INVALID_REQUEST', 'The calculator could not read the request.'],
  ['MISSING_REQUIRED_FIELD', 'Choose an operation and enter all required operands.'],
  ['UNSUPPORTED_OPERATION', 'Choose a supported operation.'],
  ['INVALID_OPERAND_COUNT', 'Enter the required number of operands.'],
  ['INVALID_OPERAND', 'Each operand must be a finite number.'],
  ['DIVISION_BY_ZERO', 'Cannot divide by zero.'],
  ['INVALID_SQUARE_ROOT', 'Enter a non-negative number for square root.'],
  ['INVALID_POWER', 'This base and exponent do not have a supported real result.'],
  ['NON_FINITE_RESULT', 'The result is outside the supported numeric range.'],
  ['INTERNAL_ERROR', 'The calculator API could not complete the calculation. Try again.'],
])

export async function calculate(request: CalculationRequest): Promise<CalculationOutcome> {
  let response: Response
  try {
    response = await fetch('/api/calculate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(request),
    })
  } catch {
    return { ok: false, message: 'Could not connect to the calculator API. Try again.' }
  }

  const payload: unknown = await response.json().catch(() => null)
  if (!response.ok) {
    if (payload && typeof payload === 'object' && 'error' in payload && typeof payload.error === 'string') {
      const message = errorMessages.get(payload.error) ?? 'The calculator API rejected the request.'
      return { ok: false, message }
    }
    if (response.status >= 500) {
      return { ok: false, message: 'The calculator API is unavailable. Try again.' }
    }
  } else if (
    payload && typeof payload === 'object' && 'result' in payload && !('error' in payload) &&
    typeof payload.result === 'number' && Number.isFinite(payload.result)
  ) {
    return { ok: true, result: payload.result }
  }

  return { ok: false, message: 'The calculator API returned an unexpected response.' }
}
