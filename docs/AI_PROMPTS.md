# AI Prompt Log

This document records the prompts used during project planning with ChatGPT and implementation with Codex, in chronological order. The original Spanish prompts have been translated into English for review. Technical identifiers and the original English assessment requirements have been preserved.

## ChatGPT — Project Planning

### 1. Initial project planning and technical assessment requirements

```text
I need your help planning and discussing how I am going to approach this technical assessment for a job I am applying for. I need your help following the assessment guidelines and developing what they are asking me to build.

**Objective**\
Build a full-stack calculator application with a **React frontend** and a backend microservice. The frontend should consume the backend API to perform basic and advanced arithmetic operations. Focus on clean design, maintainable code, and testable architecture.**Requirements**\
**Functional**\
**Operations:**

- Addition, Subtraction, Multiplication, Division
- Optional: Exponentiation, Square Root, Percentage

**Frontend (React):**

- Intuitive UI for entering input and displaying results
- Input validation and error handling
- Responsive design (basic mobile support)

**Backend (REST API):**

- Expose endpoints for calculator operations
- Validate input and handle edge cases (division by zero, invalid data)
- Return results in JSON format

**Non-Functional**

- Clean, readable, and idiomatic code (frontend and backend)
- Unit tests covering key functionality for both layers
- Documentation: setup instructions, API usage, and design rationale
- Optional: Dockerfile for full-stack deployment

**Constraints**

- Frontend: React (TypeScript preferred)
- Backend: Go is perferred

**Deliverables**

1. Git repository with frontend and backend code
2. README with setup instructions, API examples, and design decisions
3. Unit tests and coverage report
4. Optional: Dockerfile to run frontend + backend together

**Instructions**

1. Use any AI tooling you would like
2. Spend \~**2–4 hours** on this assignment. Prioritize correctness, clarity, and maintainability over extra features.
3. Push your solution to **GitHub, GitLab, or another Git repository**.
4. Share the repository link with us for evaluation.
5. Share any prompts that you used in your work
6. Make sure your README includes:
   - Setup instructions
   - How to run the frontend and backend
   - Examples of API calls (if using REST)
   - Design decisions or assumptions
```

### 2. Technology stack, AI tooling, and initial design decisions

```text
We are going to use the following approach for development:

- As stated in the technical assessment, we are going to use Go for the backend and React with TypeScript for the frontend.
- The AI tool I am going to use for this project is Codex. I would also like us to maintain an agents.md and a memory.md file and include them in the repository so that the reviewers have evidence that I am not simply using AI without thinking through the process. I am not sure how common it is to push these files to a GitHub repository.
- We are going to use a single endpoint to handle all operations.
- We are going to build an interface based on operand inputs and operation selection rather than a traditional calculator.
```

### 3. Functional requirements, REST API contract, validation, and acceptance criteria

```text
All right, regarding the aspects you said we need to discuss:

- Scope: The project simply needs to perform basic operations (addition, subtraction, multiplication, and division) and advanced operations (exponentiation, square root, and percentage).
- Operation behavior: We are going to support a maximum of two operands per operation, depending on the selected operation. We are going to work with real numbers, including integers, decimals, positive and negative numbers, and zero. We are not going to support complex numbers, and we will use the float64 data type in Go. For percentage calculations, we are going to use two operands: the first will be the percentage, and the second will be the number from which we want to calculate that percentage.
- REST API contract: As discussed, we are going to use a single POST /api/calculate endpoint for all operations. The JSON request body will contain two fields: operation, which specifies the type of operation the user wants to perform, and operands, an array containing one or two numbers, depending on the operation, to which the operation will be applied. The response body will contain a single result field with the result of the operation submitted by the user. In the event of an error, the response will contain an error field indicating the type of error that occurred. For a successful response, the system must return HTTP 200 OK, and for an invalid operation, the system must return HTTP 400 Bad Request.
- Validation rules: The operation submitted by the user must be supported, the number of operands must match the selected operation, the operands must be valid and finite numeric values, the request body must have a valid JSON structure, and the operation and operands fields are required.
- Error handling: As stated in the assessment, we cannot allow division by zero or square roots of negative numbers. We also cannot allow zero raised to the power of zero because it is an indeterminate form in exponentiation. We are going to handle these cases by explicitly identifying the error and returning an error response that the frontend will display to indicate that the operation was invalid. Examples we need to consider include division by zero, square roots of negative numbers, zero raised to the power of zero or any negative number, a negative number raised to the power of 0.5, and numbers raised to excessively large powers, using built-in Go functions such as math.IsNaN() and math.IsInf().
- Expected behavior: The complete mathematical expression and its result must be displayed, depending on the selected operation and the response returned by the API.
- Acceptance criteria: When an operation is submitted, the API must return the response body, which the frontend will immediately consume and display in the calculator application. For example, if the user selects addition and submits 5 and 3, the application must display 8 as the result. If the user attempts to divide by zero, the application must display an error message. If the user selects square root, only one operand can be submitted. If the API is unavailable, the interface must be able to notify the user of the problem. All operations must have unit tests covering valid cases, invalid cases where applicable, and edge cases.
- Non-functional requirements: The logic must be testable independently of the REST API and the frontend. The architecture must make it easy to introduce new mathematical operations without modifying the logic of existing operations, and the code must be readable and follow the separation of concerns principle.
```

### 4. Backend and frontend architecture, testing strategy, and planning documents

```text
The structure is going to be as follows:

backend/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── calculator/
│   │   ├── operations.go
│   │   ├── calculator.go
│   │   ├── errors.go
│   │   └── calculator_test.go
│   └── handler/
│       ├── calculator.go
│       └── calculator_test.go
├── go.mod
└── go.sum

We are going to implement each mathematical operation as a function: Add, Substract, Multiply, Divide, Power, Sqrt, and Percentage. We are going to use a map of functions to create a registry of supported operations.

We are going to handle errors through the errors.go file, which will contain the following:

var (
    ErrUnsupportedOperation = errors.New("unsupported operation")
    ErrInvalidOperandCount  = errors.New("invalid operand count")
    ErrInvalidOperand      = errors.New("invalid operand")
    ErrDivisionByZero      = errors.New("cannot divide by zero")
    ErrInvalidSquareRoot   = errors.New("invalid square root")
    ErrInvalidPower        = errors.New("invalid power operation")
    ErrNonFiniteResult     = errors.New("non-finite result")
)

This will allow us to identify specific errors using errors.Is() and test them without relying on the error message text.

The frontend will have the following structure:

frontend/
├── src/
│   ├── components/
│   │   ├── Calculator.tsx
│   │   ├── OperationSelector.tsx
│   │   ├── OperandInput.tsx
│   │   └── CalculationResult.tsx
│   ├── services/
│   │   └── calculatorApi.ts
│   ├── types/
│   │   └── calculator.ts
│   ├── App.tsx
│   ├── main.tsx
│   └── index.css
├── package.json
├── tsconfig.json
└── vite.config.ts

For testing, we are going to use Go's standard library packages, such as testing for the backend and net/http/httptest for the API, as well as Vitest, React Testing Library, and jsdom for testing the frontend.

Now that all the project specifications have been defined, we can start creating the files we need for project development: agents.md, memory.md, spec.md, and design.md.
```

## Codex — Implementation

### 1. Review the planning documents

```text
I need you to read the SPEC.md, DESIGN.md, AGENTS.md, and MEMORY.md files located in the project root directory in their entirety.

Analyze the requirements, technical design, and development instructions. Identify any significant contradictions or ambiguities between the documents.

If everything is consistent, propose a straightforward implementation plan divided into stages, respecting the established technical decisions and avoiding overengineering.

Do not write any code yet. First, present the implementation plan so that I can review and approve it.
```

### 2. Prepare the project

```text
All right, let's start with the first stage of implementation: prepare the project by aligning the paths and recording the approved decisions, initialize backend/ with Go and frontend/ with React, TypeScript, and Vite, create the .gitignore file, and start the prompt log with the available original prompts.
```

### 3. Implement and test the calculator package

```text
Let's now start implementing the second stage: create the seven independent functions, the private registry, and the sentinel errors. Test the operand count, finite values, domain restrictions, and overflow through Calculate. Also verify valid cases that could easily be rejected by mistake, such as (-2)^3, zero as a result, and negative percentages.
```

### 4. Connect and test the HTTP endpoint

```text
Let's now start implementing the third stage: connect the single endpoint to the core calculator logic. Distinguish, for example, operands: null (MISSING_REQUIRED_FIELD) from operands: [null, 2] (INVALID_OPERAND). Use httptest to verify the HTTP status codes, error codes, and numeric results for cases AC-01 through AC-19.
```

### 5. Implement and test the calculator frontend

```text
Let's now start implementing the fourth stage: create the planned components and calculatorApi.ts. Keep the inputs as text until they have been validated, submit only one operand for square root, and clearly label percentage and exponentiation. Use Vitest and React Testing Library to verify the submitted request, the displayed expression, the loading state, duplicate submissions, and API or network failures.
```

### 6. Verify the application and complete the documentation

```text
Let's now start implementing the fifth and final stage: run both services, test all seven operations, simulate an API outage, and review the interface on mobile. Run code formatting, go vet, tests for both layers, and npm run build. Document the measured test coverage and how to reproduce it in docs/COVERAGE.md. Complete the README, the prompt log, and the memory file. Docker remains an optional improvement after verifying the mandatory deliverables.
```

### 7. Redesigning the application's frontend part

````text
I want to redesign the frontend to give it a darker appearance. First, the color palette we will use is the following:

- General background: #0F172A
- Main card: #111827
- Result card: #172033
- Primary button: #00E1FF
- Button hover: #00CBE6
- Primary text: #F8FAFC
- Secondary text: #94A3B8
- Input fields: #1E293B
- Borders: #334155

For the button design, I would like you to use the following CSS code I found on Uiverse.io as a reference for implementing the button's behavior:

```css
/* From Uiverse.io by krlozCJ */
button {
  border: none;
  outline: none;
  background-color: #6c5ce7;
  padding: 10px 20px;
  font-size: 12px;
  font-weight: 700;
  color: #fff;
  border-radius: 5px;
  transition: all ease 0.1s;
  box-shadow: 0px 5px 0px 0px #a29bfe;
}

button:active {
  transform: translateY(5px);
  box-shadow: 0px 0px 0px 0px #a29bfe;
}
```

When implementing these frontend design changes:

- Ensure that the frontend continues to run successfully.
- Run the frontend tests and ensure they all pass.
- Update the tests only if the user interface changes require it.
````