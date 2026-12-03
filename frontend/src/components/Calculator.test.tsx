import { act, cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from '../App'

const fetchMock = vi.fn<typeof fetch>()

beforeEach(() => {
  fetchMock.mockReset()
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

function enter(label: string, value: string) {
  fireEvent.change(screen.getByRole('textbox', { name: label }), { target: { value } })
}

function selectOperation(operation: string) {
  fireEvent.change(screen.getByRole('combobox', { name: 'Operation' }), { target: { value: operation } })
}

function submit() {
  fireEvent.click(screen.getByRole('button', { name: 'Calculate' }))
}

describe('Calculator', () => {
  it.each([
    { operation: 'add', fields: { 'First operand': '5', 'Second operand': '3' }, operands: [5, 3], result: 8, output: '5 + 3 = 8' },
    { operation: 'subtract', fields: { 'First operand': '3', 'Second operand': '5' }, operands: [3, 5], result: -2, output: '3 − 5 = -2' },
    { operation: 'multiply', fields: { 'First operand': '-2.5', 'Second operand': '4' }, operands: [-2.5, 4], result: -10, output: '-2.5 × 4 = -10' },
    { operation: 'divide', fields: { Dividend: '5', Divisor: '2' }, operands: [5, 2], result: 2.5, output: '5 ÷ 2 = 2.5' },
    { operation: 'power', fields: { Base: '-2', Exponent: '3' }, operands: [-2, 3], result: -8, output: '(-2) ^ 3 = -8' },
    { operation: 'sqrt', fields: { Radicand: '25' }, operands: [25], result: 5, output: '√(25) = 5' },
    { operation: 'percentage', fields: { 'Percentage (%)': '-10', 'Base amount': '200' }, operands: [-10, 200], result: -20, output: '-10% of 200 = -20' },
  ])('sends the operands and displays the returned result for $operation', async ({ operation, fields, operands, result, output }) => {
    fetchMock.mockResolvedValueOnce(Response.json({ result }))
    render(<App />)

    selectOperation(operation)
    expect(screen.getAllByRole('textbox')).toHaveLength(operands.length)
    for (const [label, value] of Object.entries(fields)) enter(label, value)
    submit()

    expect(fetchMock).toHaveBeenCalledExactlyOnceWith('/api/calculate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ operation, operands }),
    })
    await within(screen.getByRole('status')).findByText(String(result), { selector: 'strong' })
    expect(screen.getByRole('status').textContent).toBe(output)
  })

  it.each([
    ['blank', '', 'Enter a value.'],
    ['whitespace', '   ', 'Enter a value.'],
    ['malformed', '2x', 'Enter a finite decimal number.'],
    ['non-finite', '1e309', 'Enter a finite decimal number.'],
    ['hexadecimal', '0x10', 'Enter a finite decimal number.'],
  ])('does not send a request for a %s operand', (_name, value, message) => {
    render(<App />)
    enter('First operand', value)
    enter('Second operand', '2')
    submit()

    expect(screen.getByRole('alert').textContent).toBe(message)
    expect(screen.getByRole('textbox', { name: 'First operand' }).getAttribute('aria-invalid')).toBe('true')
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('ignores the hidden second operand in square root mode and accepts zero', async () => {
    fetchMock.mockResolvedValueOnce(Response.json({ result: 0 }))
    render(<App />)
    enter('First operand', '0')
    enter('Second operand', 'unused')
    selectOperation('sqrt')
    submit()

    expect(screen.getAllByRole('textbox')).toHaveLength(1)
    expect(fetchMock.mock.calls[0]?.[1]?.body).toBe('{"operation":"sqrt","operands":[0]}')
    await within(screen.getByRole('status')).findByText('0', { selector: 'strong' })
    expect(screen.getByRole('status').textContent).toBe('√(0) = 0')
  })

  it('announces loading, disables editing and blocks duplicate submissions', async () => {
    let complete!: (response: Response) => void
    fetchMock.mockReturnValueOnce(new Promise((resolve) => { complete = resolve }))
    render(<App />)
    enter('First operand', '5')
    enter('Second operand', '3')
    submit()

    expect(screen.getByRole('status').textContent).toBe('Calculating…')
    expect(screen.getByRole('button', { name: 'Calculate' }).matches(':disabled')).toBe(true)
    expect(screen.getByRole('combobox').matches(':disabled')).toBe(true)
    expect(screen.getByRole('textbox', { name: 'First operand' }).matches(':disabled')).toBe(true)

    fireEvent.submit(screen.getByRole('form', { name: 'Calculator' }))
    expect(fetchMock).toHaveBeenCalledTimes(1)

    await act(async () => { complete(Response.json({ result: 8 })) })
    expect(screen.getByRole('status').textContent).toBe('5 + 3 = 8')
    expect(screen.getByRole('button', { name: 'Calculate' }).matches(':disabled')).toBe(false)
  })

  it('clears the previous result when the user edits a value', async () => {
    fetchMock.mockResolvedValueOnce(Response.json({ result: 8 }))
    render(<App />)
    enter('First operand', '5')
    enter('Second operand', '3')
    submit()
    await within(screen.getByRole('status')).findByText('8')

    enter('First operand', '7')
    expect(screen.getByRole('status').textContent).toBe('')
  })

  it('shows the API error and removes the previous result on a failed resubmission', async () => {
    fetchMock.mockResolvedValueOnce(Response.json({ result: 2 }))
    fetchMock.mockResolvedValueOnce(Response.json({ error: 'DIVISION_BY_ZERO' }, { status: 400 }))
    render(<App />)
    selectOperation('divide')
    enter('Dividend', '4')
    enter('Divisor', '2')
    submit()
    await within(screen.getByRole('status')).findByText('2')

    submit()
    expect((await screen.findByRole('alert')).textContent).toBe('Cannot divide by zero.')
    expect(screen.getByRole('status').textContent).toBe('')
  })

  it('shows a connection error and allows retry after a network failure', async () => {
    fetchMock.mockRejectedValueOnce(new TypeError('Failed to fetch'))
    fetchMock.mockResolvedValueOnce(Response.json({ result: 8 }))
    render(<App />)
    enter('First operand', '5')
    enter('Second operand', '3')
    submit()

    expect((await screen.findByRole('alert')).textContent).toBe('Could not connect to the calculator API. Try again.')
    expect(screen.getByRole('status').textContent).toBe('')
    submit()
    await within(screen.getByRole('status')).findByText('8')
    expect(screen.getByRole('status').textContent).toBe('5 + 3 = 8')
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('reports that the API is unavailable when the proxy returns an empty 502', async () => {
    fetchMock.mockResolvedValueOnce(new Response(null, { status: 502 }))
    render(<App />)
    enter('First operand', '5')
    enter('Second operand', '3')
    submit()

    expect((await screen.findByRole('alert')).textContent).toBe('The calculator API is unavailable. Try again.')
    expect(screen.getByRole('status').textContent).toBe('')
  })
})
