export type CalculationFeedback =
  | { kind: 'loading' }
  | { kind: 'success'; expression: string; result: number }
  | { kind: 'error'; message: string }

export function CalculationResult({ feedback }: { feedback?: CalculationFeedback }) {
  return (
    <>
      <div role="status" aria-atomic="true">
        {feedback?.kind === 'loading' && <p className="feedback">Calculating…</p>}
        {feedback?.kind === 'success' && (
          <p className="feedback calculation-result">
            {feedback.expression} = <strong>{feedback.result}</strong>
          </p>
        )}
      </div>
      {feedback?.kind === 'error' && <p className="feedback api-error" role="alert">{feedback.message}</p>}
    </>
  )
}
