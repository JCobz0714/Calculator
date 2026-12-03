# Full-Stack Calculator

A React and TypeScript calculator backed by a Go REST service. Choose an operation, enter its operands, and submit to see the expression alongside the result returned by the API.

## Prerequisites

- Go 1.22 or later.
- Node.js 24.15 or later in the 24.x series, with npm. This is the recommended runtime for the frontend and its locked test dependencies.
- Ports `8080` and `5173` available.

## Run locally

From the repository root, start the backend in one terminal.

```sh
cd backend
go run ./cmd/api
```

Start the frontend from the repository root in a second terminal.

```sh
cd frontend
npm ci
npm run dev
```

**Windows PowerShell Note:** If PowerShell blocks npm
commands due to script execution policies, use `npm.cmd`
instead of `npm`. This does not require changing your
system's execution policy.
>
> Examples:
> - `npm.cmd ci`
> - `npm.cmd run dev`
> - `npm.cmd run test`
> - `npm.cmd run test:coverage`
> - `npm.cmd run build`
>  
Open [http://localhost:5173](http://localhost:5173). Vite forwards `/api` requests to the Go server on port `8080`. Stop each service with Ctrl+C.

## REST API

Send `POST /api/calculate` with `Content-Type: application/json`. The `operation` identifier is case-sensitive and `operands` is a positional array of finite JSON numbers.

| Identifier | Operands in order |
| --- | --- |
| `add` | First operand, second operand |
| `subtract` | First operand, second operand |
| `multiply` | First operand, second operand |
| `divide` | Dividend, divisor |
| `power` | Base, exponent |
| `sqrt` | Radicand |
| `percentage` | Percentage, base amount |

```sh
curl -i http://localhost:8080/api/calculate \
  -H 'Content-Type: application/json' \
  --data '{"operation":"percentage","operands":[20,200]}'
```

PowerShell equivalent:

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/calculate `
  -ContentType 'application/json' -Body '{"operation":"percentage","operands":[20,200]}'
```

The percentage request returns HTTP `200` with `{"result":40}`. A division request with `{"operation":"divide","operands":[5,0]}` returns HTTP `400` with `{"error":"DIVISION_BY_ZERO"}`. A null `operands` field returns `MISSING_REQUIRED_FIELD`. A null item in the array returns `INVALID_OPERAND`. See the [specification](docs/SPEC.md) for the full error table and domain rules.

## Design and assumptions

- `backend/internal/calculator` registers independent operations with their operand counts. `Calculate` validates input, applies the operation and checks that the result is finite. A new operation can be added through a registry entry and its own function.
- `backend/internal/handler` validates the JSON structure and translates calculation errors into stable HTTP responses. The handler uses Go's standard library and calls the same `Calculate` function exercised by the math tests.
- `frontend/src` keeps operands as editable text until validation. React local state coordinates the form and the API client, and the returned result stays paired with the submitted expression.
- Calculations use Go `float64` and JavaScript `number`. Normal floating-point rounding and underflow apply. Percentage is computed as `(percentage / 100) × base`, with negative percentages and values above 100 allowed.

The [technical design](docs/DESIGN.md) describes the package and component responsibilities.

## Tests and build

Run these from `backend/`.

```sh
go fmt ./...
go vet ./...
go test ./...
```

Run these from `frontend/` after `npm ci`.

```sh
npm run test
npm run build
```

The production build writes to `frontend/dist/`. When serving those files, forward `/api/*` to the Go service on the same origin, as the development proxy does. The [coverage report](docs/COVERAGE.md) includes measured results, reproduction commands and the browser checklist. The [AI prompt log](docs/AI_PROMPTS.md) preserves the original prompts available for this work.
