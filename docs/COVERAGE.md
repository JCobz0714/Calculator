# Test coverage and verification

Measured on December 3, 2026, with Go 1.27.4, Node.js 24.16.0, npm 11.13.0 and the committed npm lockfile.

## Backend

| Package | Statement coverage |
| --- | ---: |
| `internal/calculator` | 100.0% |
| `internal/handler` | 96.2% |
| `cmd/api` | 0.0% |
| **Total** | **92.0%** |

The calculator tests exercise all seven operations, input validation, domain errors and overflow. The HTTP tests verify AC-01 through AC-19 with `httptest`. The server entry point is included in the coverage total and was exercised separately in the browser check.

From `backend/`:

```sh
go fmt ./...
go vet ./...
go test ./...
go test -count=1 '-coverprofile=coverage.out' ./...
go tool cover '-func=coverage.out'
go tool cover '-html=coverage.out' '-o=coverage.html'
```

Open `backend/coverage.html` for the source report.

## Frontend

| Metric | Coverage | Covered / total |
| --- | ---: | ---: |
| Statements | 98.80% | 83 / 84 |
| Branches | 96.29% | 52 / 54 |
| Functions | 100.00% | 31 / 31 |
| Lines | 98.61% | 71 / 72 |

All 29 Vitest tests passed. V8 measures the TypeScript source under `frontend/src/`, including `main.tsx`. React Testing Library exercises the form and API client with mocked responses. The browser check exercises the React entry point and the live Go service.

From `frontend/`:

```sh
npm ci
npm run test
npm run test:coverage
npm run build
```

Open `frontend/coverage/index.html` for the source report. The verification used `npm ci --offline` with a populated npm cache.

## Browser checks

With Go on port `8080` and Vite on port `5173`, the browser displayed these results for real API requests through the proxy.

| Operation | Output |
| --- | --- |
| Addition | `5 + 3 = 8` |
| Subtraction | `3 − 5 = -2` |
| Multiplication | `-2.5 × 4 = -10` |
| Division | `5 ÷ 2 = 2.5` |
| Power | `(-2) ^ 3 = -8` |
| Square root | `√(25) = 5` |
| Percentage | `-10% of 200 = -20` |

At 320 and 390 CSS pixels, the controls remained within the viewport without horizontal scroll. At 390 pixels a long expression in scientific notation wrapped and kept its zero result visible. With Vite still running, stopping Go and resubmitting cleared the prior result, displayed `The calculator API is unavailable. Try again.`, and enabled the Calculate button again.
