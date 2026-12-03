# AGENTS.md — Repository instructions

These instructions apply to the entire repository. This is a small technical assessment, not a production-scale platform. Prioritize correctness, readability, maintainability and testability within the 2–4-hour assignment scope.

## Context and sources of truth

Before implementing a task, read `docs/SPEC.md`, `docs/DESIGN.md` and `MEMORY.md`, then inspect the relevant existing code and tests.

- `docs/SPEC.md`: required behavior, API contract and acceptance criteria.
- `docs/DESIGN.md`: agreed implementation approach and proposed conventions.
- `MEMORY.md`: confirmed decisions, current progress, blockers and next steps.
- `docs/AI_PROMPTS.md`: record of actual AI prompts used, maintained transparently by the developer.

If requirements conflict or a task requires a material change to the contract, scope or architecture, explain the conflict and request developer approval before changing it. Do not silently rewrite the specification or treat a proposed decision as confirmed. Do not let old memory override the approved specification or current code.

## Development workflow

1. Identify the requested task, relevant acceptance criteria and files affected.
2. Explain the intended changes briefly before a substantial edit; keep the change focused.
3. Implement the requested behavior and corresponding tests. Do not implement unrelated features or future phases without instruction.
4. Run the relevant checks, inspect the diff and fix regressions introduced by the change.
5. Report what changed, tests actually executed and their results, remaining issues and any assumptions. Update `MEMORY.md` with factual progress and proposed next steps when appropriate.

Do not claim that a command ran, a test passed, or coverage was achieved without evidence. If execution is unavailable, state which checks remain unverified. Do not create commits, push, install unrelated dependencies, or change external resources unless the developer requests it. Preserve existing user changes and avoid destructive Git or filesystem commands.

## Engineering standards

- Use English for code, names, UI text, comments and repository documentation. Preserve the original language of recorded prompts.
- Prefer idiomatic Go and React/TypeScript. Use meaningful names and small, focused functions; comment non-obvious decisions rather than restating code.
- Respect single responsibility and keep the math package independent of HTTP and frontend concerns. New operation functions must not require rewriting existing math functions.
- Prefer the simplest adequate design. Avoid unnecessary interfaces, class hierarchies, frameworks, state management packages and dependencies.
- Keep the API contract stable: one `POST /api/calculate` endpoint, positional `operands`, finite numeric `result` or a stable string `error`.
- Never add databases, authentication, calculation history, expression parsing or extra endpoints without an approved scope change.
- Do not embed credentials, tokens, private paths or employer-sensitive information in code, prompts, logs or documentation.

## Backend rules

- Use standard-library Go packages for HTTP, JSON, math and errors.
- Follow the package layout in `docs/DESIGN.md`. Implement the seven mathematical operations as independent functions registered in a private, read-only map with operand count metadata.
- Route arbitrary input through `Calculate`, which validates arity and finite operands before dispatch and validates the result afterward. Never index unvalidated input.
- Use the agreed sentinel errors from `errors.go` and `errors.Is`; do not compare message strings.
- Keep JSON decoding, missing-field checks, HTTP status codes and error-code mapping in the handler. Reject null operand elements and invalid numbers; do not silently coerce them to zero.
- Explicitly reject division by zero, negative square roots, zero raised to zero or a negative exponent, and invalid negative-base powers. Reject NaN or infinity from any calculation.
- Use `gofmt`/`go fmt`, `go vet` and native tests. Do not create `go.sum` manually if the module has no dependency checksums.

## Frontend rules

- Use React, TypeScript, Vite and CSS; follow the component responsibilities in `docs/DESIGN.md`.
- Keep raw inputs as strings until validated; never treat empty input as zero. Submit exactly the required number of operands.
- Call the backend through `calculatorApi.ts`. Do not implement requested arithmetic locally, including advanced operations.
- Show the submitted expression and returned result together. Provide clear errors and loading feedback; avoid duplicate submissions and stale results.
- Use accessible labeled controls and a basic responsive layout. Keep state local unless a clear requirement justifies otherwise.
- Avoid `any` and unnecessary type assertions; validate untrusted API responses sufficiently to avoid displaying misleading results.

## Tests and definition of done

A task is done only when its acceptance criteria are met and relevant tests have been written and run, or when unverified checks are explicitly reported.

- Go: use table-driven `testing` tests for mathematical logic, `errors.Is` for errors and `net/http/httptest` for the API. Use appropriate floating-point tolerances.
- React: use Vitest, React Testing Library and jsdom. Test visible behavior, API integration boundaries and failure states; avoid tests coupled to internal component state.
- Run relevant commands from the correct directory: `go test ./...`, `go vet ./...`, `npm run test`, `npm run build`. Run coverage commands when completing the test phases.
- Do not weaken or delete meaningful tests to make the suite pass. Report actual coverage only and keep its reproduction commands documented.
- Mandatory deliverables and working tests take priority over Docker or cosmetic enhancements.

## Documentation and AI transparency

Update affected documentation when approved behavior or setup changes. Keep `MEMORY.md` concise and factual; record actual verification, not intentions as completed work. The developer must retain the real prompts used in ChatGPT and Codex in `docs/AI_PROMPTS.md` (or an equivalent export). Never invent or reconstruct a prompt and present it as verbatim. If a prompt is summarized, label it as a summary rather than the original. Do not store secrets or private personal data.
