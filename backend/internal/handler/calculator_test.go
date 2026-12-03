package handler

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCalculatorSuccess(t *testing.T) {
	tests := []struct {
		name string
		body string
		want float64
	}{
		{"AC-01 addition", `{"operation":"add","operands":[5,3]}`, 8},
		{"AC-02 subtraction", `{"operation":"subtract","operands":[3,5]}`, -2},
		{"AC-03 multiplication", `{"operation":"multiply","operands":[-2.5,4]}`, -10},
		{"AC-04 division", `{"operation":"divide","operands":[5,2]}`, 2.5},
		{"AC-05 power", `{"operation":"power","operands":[2,3]}`, 8},
		{"AC-06 square root", `{"operation":"sqrt","operands":[25]}`, 5},
		{"AC-07 percentage", `{"operation":"percentage","operands":[20,200]}`, 40},
		{"AC-18 zero product", `{"operation":"multiply","operands":[5,0]}`, 0},
		{"AC-18 square root of zero", `{"operation":"sqrt","operands":[0]}`, 0},
		{"AC-18 negative base", `{"operation":"power","operands":[-2,3]}`, -8},
		{"AC-19 percentage above 100", `{"operation":"percentage","operands":[150,200]}`, 300},
		{"AC-19 negative percentage", `{"operation":"percentage","operands":[-10,200]}`, -20},
		{"extra field and trailing whitespace", "{\"operation\":\"add\",\"operands\":[5,3],\"extra\":true}\n ", 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := postCalculation(tt.body)
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200; body = %s", response.Code, response.Body)
			}
			var got *float64
			if err := json.Unmarshal(responseField(t, response, "result"), &got); err != nil || got == nil {
				t.Fatalf("expected a numeric result, got %s", response.Body)
			}
			if math.Abs(*got-tt.want) > 1e-12 {
				t.Errorf("result = %g, want %g", *got, tt.want)
			}
		})
	}
}

func TestCalculatorClientErrors(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{"AC-08 division by zero", `{"operation":"divide","operands":[5,0]}`, "DIVISION_BY_ZERO"},
		{"AC-08 division by negative zero", `{"operation":"divide","operands":[5,-0]}`, "DIVISION_BY_ZERO"},
		{"AC-09 negative square root", `{"operation":"sqrt","operands":[-4]}`, "INVALID_SQUARE_ROOT"},
		{"AC-10 zero to zero", `{"operation":"power","operands":[0,0]}`, "INVALID_POWER"},
		{"AC-10 zero to negative power", `{"operation":"power","operands":[0,-2]}`, "INVALID_POWER"},
		{"AC-11 noninteger exponent", `{"operation":"power","operands":[-4,0.5]}`, "INVALID_POWER"},
		{"AC-12 power overflow", `{"operation":"power","operands":[10,400]}`, "NON_FINITE_RESULT"},
		{"AC-12 multiplication overflow", `{"operation":"multiply","operands":[1e308,2]}`, "NON_FINITE_RESULT"},
		{"AC-13 unsupported operation", `{"operation":"modulo","operands":[5,2]}`, "UNSUPPORTED_OPERATION"},
		{"AC-13 case-sensitive operation", `{"operation":"Add","operands":[5,2]}`, "UNSUPPORTED_OPERATION"},
		{"AC-14 extra unary operand", `{"operation":"sqrt","operands":[25,4]}`, "INVALID_OPERAND_COUNT"},
		{"AC-14 missing binary operand", `{"operation":"add","operands":[5]}`, "INVALID_OPERAND_COUNT"},
		{"AC-14 empty operand array", `{"operation":"sqrt","operands":[]}`, "INVALID_OPERAND_COUNT"},
		{"AC-15 missing operation", `{"operands":[5,2]}`, "MISSING_REQUIRED_FIELD"},
		{"AC-15 null operation", `{"operation":null,"operands":[5,2]}`, "MISSING_REQUIRED_FIELD"},
		{"AC-15 missing operands", `{"operation":"add"}`, "MISSING_REQUIRED_FIELD"},
		{"AC-15 null operands", `{"operation":"add","operands": null }`, "MISSING_REQUIRED_FIELD"},
		{"AC-16 malformed JSON", `{"operation":"add","operands":[5,2]`, "INVALID_REQUEST"},
		{"AC-16 empty body", ``, "INVALID_REQUEST"},
		{"AC-16 null top level", `null`, "INVALID_REQUEST"},
		{"AC-16 array top level", `[]`, "INVALID_REQUEST"},
		{"AC-16 wrong operation type", `{"operation":5,"operands":[5,2]}`, "INVALID_REQUEST"},
		{"AC-16 wrong operands type", `{"operation":"add","operands":5}`, "INVALID_REQUEST"},
		{"AC-16 second JSON value", `{"operation":"add","operands":[5,2]} null`, "INVALID_REQUEST"},
		{"AC-16 trailing junk", `{"operation":"add","operands":[5,2]} x`, "INVALID_REQUEST"},
		{"AC-17 null operand", `{"operation":"add","operands":[null,2]}`, "INVALID_OPERAND"},
		{"AC-17 numeric string", `{"operation":"add","operands":["5",2]}`, "INVALID_OPERAND"},
		{"AC-17 boolean operand", `{"operation":"add","operands":[true,2]}`, "INVALID_OPERAND"},
		{"AC-17 object operand", `{"operation":"add","operands":[{},2]}`, "INVALID_OPERAND"},
		{"AC-17 out-of-range operand", `{"operation":"add","operands":[1e400,2]}`, "INVALID_OPERAND"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := postCalculation(tt.body)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body = %s", response.Code, response.Body)
			}
			var got string
			if err := json.Unmarshal(responseField(t, response, "error"), &got); err != nil {
				t.Fatalf("expected a string error code, got %s", response.Body)
			}
			if got != tt.want {
				t.Errorf("error = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCalculatorMethodNotAllowed(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/calculate", nil)
	response := httptest.NewRecorder()
	Calculator(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", response.Code)
	}
	if got := response.Header().Get("Allow"); got != http.MethodPost {
		t.Errorf("Allow = %q, want POST", got)
	}
}

func TestCalculationErrorUnexpected(t *testing.T) {
	status, code := calculationError(errors.New("unexpected calculation failure"))
	if status != http.StatusInternalServerError || code != "INTERNAL_ERROR" {
		t.Errorf("unexpected failure mapped to (%d, %q), want (500, INTERNAL_ERROR)", status, code)
	}
}

func postCalculation(body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/api/calculate", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	Calculator(response, request)
	return response
}

func responseField(t *testing.T, response *httptest.ResponseRecorder, key string) json.RawMessage {
	t.Helper()
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(response.Body.Bytes(), &fields); err != nil {
		t.Fatalf("invalid JSON response %q: %v", response.Body, err)
	}
	field, exists := fields[key]
	if !exists || len(fields) != 1 {
		t.Fatalf("expected only the %q field, got %s", key, response.Body)
	}
	return field
}
