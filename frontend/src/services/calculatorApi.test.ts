import { afterEach, describe, expect, it, vi } from 'vitest'
import type { CalculationRequest } from '../types/calculator'
import { calculate } from './calculatorApi'

const request: CalculationRequest = { operation: 'sqrt', operands: [0] }

function reply(response: Response) {
  vi.stubGlobal('fetch', vi.fn<typeof fetch>().mockResolvedValueOnce(response))
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('calculate', () => {
  it('accepts a numeric zero result', async () => {
    reply(Response.json({ result: 0 }))
    expect(await calculate(request)).toEqual({ ok: true, result: 0 })
  })

  it.each([
    '<html>Invalid response</html>',
    'null',
    '{}',
    '{"result":null}',
    '{"result":"0"}',
    '{"result":1e309}',
    '{"result":0,"error":"DIVISION_BY_ZERO"}',
  ])('rejects an invalid success response: %s', async (body) => {
    reply(new Response(body))
    expect(await calculate(request)).toEqual({ ok: false, message: 'The calculator API returned an unexpected response.' })
  })

  it('does not display a result from an HTTP error', async () => {
    reply(Response.json({ result: 0 }, { status: 400 }))
    expect(await calculate(request)).toEqual({ ok: false, message: 'The calculator API returned an unexpected response.' })
  })

  it('shows a fallback for an unknown API error code', async () => {
    reply(Response.json({ error: 'NEW_ERROR' }, { status: 400 }))
    expect(await calculate(request)).toEqual({ ok: false, message: 'The calculator API rejected the request.' })
  })

  it('reports an unavailable API when the proxy responds without JSON', async () => {
    reply(new Response('Bad Gateway', { status: 502 }))
    expect(await calculate(request)).toEqual({ ok: false, message: 'The calculator API is unavailable. Try again.' })
  })
})
