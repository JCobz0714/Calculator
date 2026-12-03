import { useId } from 'react'

interface OperandInputProps {
  label: string
  value: string
  error?: string
  onChange: (value: string) => void
}

export function OperandInput({ label, value, error, onChange }: OperandInputProps) {
  const id = useId()
  const errorId = `${id}-error`

  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <input
        id={id}
        type="text"
        inputMode="decimal"
        value={value}
        required
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? errorId : undefined}
        onChange={(event) => onChange(event.currentTarget.value)}
      />
      {error && <p className="field-error" id={errorId} role="alert">{error}</p>}
    </div>
  )
}
