package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"calculator/internal/calculator"
)

const (
	invalidRequest       = "INVALID_REQUEST"
	missingRequiredField = "MISSING_REQUIRED_FIELD"
	invalidOperand       = "INVALID_OPERAND"
	internalError        = "INTERNAL_ERROR"
)

type resultResponse struct {
	Result float64 `json:"result"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// Calculator handles JSON calculation requests.
func Calculator(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	operation, operands, code := decodeRequest(r.Body)
	if code != "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: code})
		return
	}

	result, err := calculator.Calculate(operation, operands)
	if err != nil {
		status, code := calculationError(err)
		writeJSON(w, status, errorResponse{Error: code})
		return
	}
	writeJSON(w, http.StatusOK, resultResponse{Result: result})
}

func decodeRequest(body io.Reader) (string, []float64, string) {
	decoder := json.NewDecoder(body)
	var fields map[string]json.RawMessage
	if err := decoder.Decode(&fields); err != nil || fields == nil {
		return "", nil, invalidRequest
	}
	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); err != io.EOF {
		return "", nil, invalidRequest
	}

	operationField, operandsField := fields["operation"], fields["operands"]
	if isMissing(operationField) || isMissing(operandsField) {
		return "", nil, missingRequiredField
	}

	var operation string
	if err := json.Unmarshal(operationField, &operation); err != nil {
		return "", nil, invalidRequest
	}
	var elements []json.RawMessage
	if err := json.Unmarshal(operandsField, &elements); err != nil {
		return "", nil, invalidRequest
	}

	operands := make([]float64, len(elements))
	for i, element := range elements {
		// A pointer keeps JSON null distinct from a numeric zero.
		var operand *float64
		if err := json.Unmarshal(element, &operand); err != nil || operand == nil {
			return "", nil, invalidOperand
		}
		operands[i] = *operand
	}
	return operation, operands, ""
}

func isMissing(field json.RawMessage) bool {
	return len(field) == 0 || string(field) == "null"
}

func calculationError(err error) (int, string) {
	switch {
	case errors.Is(err, calculator.ErrUnsupportedOperation):
		return http.StatusBadRequest, "UNSUPPORTED_OPERATION"
	case errors.Is(err, calculator.ErrInvalidOperandCount):
		return http.StatusBadRequest, "INVALID_OPERAND_COUNT"
	case errors.Is(err, calculator.ErrInvalidOperand):
		return http.StatusBadRequest, invalidOperand
	case errors.Is(err, calculator.ErrDivisionByZero):
		return http.StatusBadRequest, "DIVISION_BY_ZERO"
	case errors.Is(err, calculator.ErrInvalidSquareRoot):
		return http.StatusBadRequest, "INVALID_SQUARE_ROOT"
	case errors.Is(err, calculator.ErrInvalidPower):
		return http.StatusBadRequest, "INVALID_POWER"
	case errors.Is(err, calculator.ErrNonFiniteResult):
		return http.StatusBadRequest, "NON_FINITE_RESULT"
	default:
		log.Printf("Calculation failed: %v", err)
		return http.StatusInternalServerError, internalError
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("Writing calculation response: %v", err)
	}
}
