# Full-Stack Calculator — Specification

Status: Approved requirements and API contract.

## 1. Objective

Build a full-stack calculator with a React and TypeScript frontend and a Go backend microservice. The frontend must consume the backend REST API to perform calculations. Prioritize correctness, readability, maintainability, and testability within the assignment's 2–4-hour time budget.

## 2. Scope

The application supports four basic and three advanced operations. Each calculation executes exactly one operation with one or two operands. The application does not support expression parsing, chained operations, complex numbers, or persistent calculation history. Docker-based deployment is optional.

## 3. Mathematical operations

Operands and results are represented as finite real numbers using Go's `float64` and JavaScript's `number`. Integers, decimals, positive numbers, negative numbers, and zero are supported. Floating-point rounding, loss of precision, and underflow are accepted limitations; arbitrary-precision arithmetic is out of scope.

| Operation | Identifier | Operand count | Definition |
| --- | --- | ---: | --- |
| Addition | `add` | 2 | a + b |
| Subtraction | `subtract` | 2 | a - b |
| Multiplication | `multiply` | 2 | a × b |
| Division | `divide` | 2 | a / b |
| Exponentiation | `power` | 2 | a raised to the power b |
| Square root | `sqrt` | 1 | Non-negative square root of a |
| Percentage | `percentage` | 2 | (a / 100) × b |

Operands are positional. For percentage, the first operand is the percentage and the second is the base amount. Percentages outside the interval [0, 100] are allowed. For example, `[20, 200]` returns `40`.

## 4. REST API contract

### Endpoint

`POST /api/calculate`

Request and response bodies use JSON (`Content-Type: application/json`). This is the single calculation endpoint.

### Request

```json
{
  "operation": "add",
  "operands": [5, 3]
}
```

- `operation`: required, non-null string matching a supported identifier (case-sensitive).
- `operands`: required, non-null array of one or two JSON numbers, as required by the operation. Numeric strings, null elements, booleans, and non-numeric values are not accepted.

### Successful response — HTTP 200 OK

```json
{
  "result": 8
}
```

The result is a finite JSON number, including when the result is zero.

### Invalid request or calculation — HTTP 400 Bad Request

```json
{
  "error": "DIVISION_BY_ZERO"
}
```

The `error` field is a string containing a stable error code. The frontend maps error codes to user-friendly messages.

### Error codes

| Code | Condition |
| --- | --- |
| `INVALID_REQUEST` | Malformed JSON, invalid top-level structure, incorrect field type (except operand elements), or more than one JSON value in the request body |
| `MISSING_REQUIRED_FIELD` | `operation` or `operands` is missing or null |
| `UNSUPPORTED_OPERATION` | The operation identifier is not supported |
| `INVALID_OPERAND_COUNT` | The operand count does not match the operation |
| `INVALID_OPERAND` | An operand is null, is not a JSON number, or cannot be represented as a finite `float64` |
| `DIVISION_BY_ZERO` | Division by zero |
| `INVALID_SQUARE_ROOT` | Square root of a negative number |
| `INVALID_POWER` | Zero raised to zero or to a negative exponent, or a negative base raised to a non-integer exponent |
| `NON_FINITE_RESULT` | A calculation would return NaN or positive or negative infinity outside an explicitly identified domain error |

Only one error needs to be returned per invalid request. The precedence of multiple simultaneous validation failures is unspecified. Unexpected server failures are not client errors and should not be reported as HTTP 400.

### Other HTTP responses

- Other methods on `/api/calculate` return HTTP 405 Method Not Allowed with `Allow: POST`.
- Unexpected server failures return HTTP 500 Internal Server Error with `{ "error": "INTERNAL_ERROR" }`.

## 5. Validation and edge cases

The backend is the authoritative validator, even if the frontend validates the same inputs.

- Reject malformed JSON, missing required fields, unsupported operations, and incorrect operand counts.
- Reject non-numeric and non-finite operands. Do not silently interpret null or missing values as zero.
- Reject division by zero, including negative zero.
- Reject square roots of negative numbers.
- Reject zero raised to zero or to any negative exponent.
- Reject negative bases raised to non-integer exponents under the supported `math.Pow` semantics. Special handling of rational exponents for negative bases is out of scope.
- Reject any calculation that produces NaN or infinity, including overflow from basic operations or exponentiation. Use `math.IsNaN` and `math.IsInf` where appropriate; explicitly validate domain restrictions before calculation.
- Accept zero, negative results, and finite decimal results. A finite result rounded to zero by floating-point underflow is not an error.

## 6. Frontend behavior

- Provide a responsive, accessible, operand-based interface with an operation selector and a calculate action.
- Render exactly one operand field for square root and two for every other operation. Label operands according to their meaning (especially percentage and exponentiation).
- Validate empty fields and invalid or non-finite numbers before submitting. An empty field must not be interpreted as zero.
- Submit valid inputs to the API and display the complete mathematical operation together with the returned result (e.g., `5 + 3 = 8`). The displayed expression must correspond to the submitted operands and operation.
- Perform the requested arithmetic on the backend, not in the frontend.
- Indicate when a request is in progress and prevent unintended duplicate submissions.
- Display understandable validation, mathematical, and network error messages. Handle an unavailable API without crashing or displaying a misleading successful result.
- Clear or distinguish previous results when inputs change or a new calculation fails.
- Support basic desktop and mobile layouts.

## 7. Non-functional requirements

- Use idiomatic Go and React with TypeScript.
- Separate mathematical logic, HTTP request handling, and frontend presentation/API consumption.
- Mathematical logic must be independently testable without an HTTP server or frontend.
- New operations should be implementable without changing the mathematical implementation of existing operations. Updating operation registration, UI options, and tests is acceptable.
- Avoid unnecessary dependencies, frameworks, and architectural abstractions.
- Provide readable code, meaningful names, and consistent error handling.
- Write unit tests for both frontend and backend, and provide reproducible coverage commands and measured coverage results.

## 8. Acceptance criteria

### Mathematical logic and API

| ID | Input or scenario | Expected outcome |
| --- | --- | --- |
| AC-01 | `add`, `[5, 3]` | HTTP 200, result 8 |
| AC-02 | `subtract`, `[3, 5]` | HTTP 200, result -2 |
| AC-03 | `multiply`, `[-2.5, 4]` | HTTP 200, result -10 |
| AC-04 | `divide`, `[5, 2]` | HTTP 200, result 2.5 |
| AC-05 | `power`, `[2, 3]` | HTTP 200, result 8 |
| AC-06 | `sqrt`, `[25]` | HTTP 200, result 5 |
| AC-07 | `percentage`, `[20, 200]` | HTTP 200, result 40 |
| AC-08 | Division by zero | HTTP 400, `DIVISION_BY_ZERO` |
| AC-09 | `sqrt`, `[-4]` | HTTP 400, `INVALID_SQUARE_ROOT` |
| AC-10 | `power`, `[0, 0]` or `[0, -2]` | HTTP 400, `INVALID_POWER` |
| AC-11 | `power`, `[-4, 0.5]` | HTTP 400, `INVALID_POWER` |
| AC-12 | `power`, `[10, 400]` or `multiply`, `[1e308, 2]` | HTTP 400, `NON_FINITE_RESULT` |
| AC-13 | Unsupported operation | HTTP 400, `UNSUPPORTED_OPERATION` |
| AC-14 | `sqrt`, `[25, 4]`, or a binary operation with one operand | HTTP 400, `INVALID_OPERAND_COUNT` |
| AC-15 | Missing or null required field | HTTP 400, `MISSING_REQUIRED_FIELD` |
| AC-16 | Malformed JSON | HTTP 400, `INVALID_REQUEST` |
| AC-17 | Operands containing null, strings, booleans, or numbers outside finite `float64` range | HTTP 400, `INVALID_OPERAND` |
| AC-18 | `multiply`, `[5, 0]`; `sqrt`, `[0]`; `power`, `[-2, 3]` | HTTP 200, results 0, 0, and -8 respectively |
| AC-19 | `percentage`, `[150, 200]` or `[-10, 200]` | HTTP 200, results 300 or -20 respectively |

### Frontend and quality

| ID | Scenario | Expected outcome |
| --- | --- | --- |
| AC-20 | Select addition, enter 5 and 3, submit | API is called and `5 + 3 = 8` is displayed |
| AC-21 | Select square root | Only one operand field is rendered and one operand is submitted |
| AC-22 | Empty or invalid operand input | Feedback is displayed; invalid input is not submitted |
| AC-23 | Division by zero or another calculation error | A readable error is displayed, using API error handling when a request is sent |
| AC-24 | API unavailable | A connection error is displayed without crashing |
| AC-25 | Request in progress | Loading feedback is visible and duplicate submissions are prevented |
| AC-26 | Mobile viewport | Controls and results remain usable without horizontal overflow |
| AC-27 | Automated tests | All seven operations have valid and boundary tests, plus invalid cases where applicable; HTTP and frontend behavior are tested |
| AC-28 | Coverage | Actual coverage reports and reproduction commands are provided for both layers |

Floating-point results should be compared using appropriate tolerances when exact equality is not reliable.

## 9. Deliverables

- Git repository containing the frontend and backend source code.
- README with prerequisites, setup, run instructions, REST examples, design rationale, assumptions, and test/coverage instructions.
- Automated tests and actual coverage reports for both layers.
- Record of actual AI prompts used during development (`docs/AI_PROMPTS.md`).
- Versioned agent instructions (`AGENTS.md`), project context (`MEMORY.md`), and technical design (`docs/DESIGN.md`) as agreed by the developer.
- Optional Docker configuration for running the complete application.

## 10. Scope and design boundaries

Implementation decisions are maintained in [DESIGN.md](DESIGN.md). The agreed backend layout, function registry, sentinel errors, frontend components, and test tools are described there rather than duplicated in this specification. Docker remains optional; complete and verify the mandatory deliverables first.

