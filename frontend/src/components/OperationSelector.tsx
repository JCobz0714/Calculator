import { useId } from 'react'
import { operations, type Operation } from '../types/calculator'

interface OperationSelectorProps {
  value: Operation
  onChange: (value: Operation) => void
}

function isOperation(value: string): value is Operation {
  return Object.hasOwn(operations, value)
}

export function OperationSelector({ value, onChange }: OperationSelectorProps) {
  const id = useId()

  return (
    <div className="field">
      <label htmlFor={id}>Operation</label>
      <select
        id={id}
        value={value}
        onChange={(event) => {
          const selected = event.currentTarget.value
          if (isOperation(selected)) onChange(selected)
        }}
      >
        {Object.entries(operations).map(([id, { label }]) => (
          <option key={id} value={id}>{label}</option>
        ))}
      </select>
    </div>
  )
}
