package calculator

import (
	"math"
	"testing"
)

// Helper function to compare floats with precision
func floatEquals(a, b float64, precision float64) bool {
	return math.Abs(a-b) < precision
}

// TestBasicOperations tests fundamental arithmetic operations
func TestBasicOperations(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
	}{
		{"Simple Addition", "2 + 3", 5.0},
		{"Simple Subtraction", "10 - 4", 6.0},
		{"Simple Multiplication", "3 * 4", 12.0},
		{"Simple Division", "15 / 3", 5.0},
		{"Single Numeric Value", "42", 42.0},
		{"Negative Single Value", "-5", -5.0},
		{"Decimal Addition", "2.5 + 3.7", 6.2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if err != nil {
				t.Errorf("Calculate(%q) returned error: %v", tt.input, err)
				return
			}
			if !floatEquals(result, tt.expected, 0.001) {
				t.Errorf("Calculate(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestComplexExpressions tests expressions with nested parentheses
func TestComplexExpressions(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
	}{
		{"Expression 1", "((2 + 3) * 4) - 5", 15.0},
		{"Expression 2", "10 + ((8 - 3) * 2)", 20.0},
		{"Expression 3", "(5 + (3 * 2)) / 11", 1.0},
		{"Expression 4", "((20 - 5) / 3) + 2", 7.0},
		{"Expression 5", "(2 + (3 * (4 - 1)))", 11.0},
		{"Expression 6", "((10 + 5) * 2) - (8 / 4)", 28.0},
		{"Expression 7", "(((2 + 1) * 3) - 4) + 5", 10.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if err != nil {
				t.Errorf("Calculate(%q) returned error: %v", tt.input, err)
				return
			}
			if !floatEquals(result, tt.expected, 0.001) {
				t.Errorf("Calculate(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestOperatorPrecedence tests mathematical operator precedence rules
func TestOperatorPrecedence(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
	}{
		{"Multiplication before Addition", "2 + 3 * 4", 14.0},
		{"Division before Subtraction", "10 - 6 / 2", 7.0},
		{"Left-to-right Same Precedence", "8 / 2 * 3", 12.0},
		{"Complex Precedence 1", "2 * 3 + 4 * 5 - 6 / 2", 23.0},
		{"Complex Precedence 2", "2 + 3 * 4 - 5 / 5", 13.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if err != nil {
				t.Errorf("Calculate(%q) returned error: %v", tt.input, err)
				return
			}
			if !floatEquals(result, tt.expected, 0.001) {
				t.Errorf("Calculate(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestValidOperatorCombinations tests valid multi-sign operator sequences
func TestValidOperatorCombinations(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
	}{
		{"Double Plus", "5 + +3", 8.0},
		{"Double Minus", "5 - -3", 8.0},
		{"Plus-Minus", "5 + -3", 2.0},
		{"Minus-Plus", "5 - +3", 2.0},
		{"Multiple Positive Signs", "++5", 5.0},
		{"Multiple Negative Signs", "--5", 5.0},
		{"Plus-Minus Sign Sequence", "+-5", -5.0},
		{"Minus-Plus Sign Sequence", "-+5", -5.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if err != nil {
				t.Errorf("Calculate(%q) returned error: %v", tt.input, err)
				return
			}
			if !floatEquals(result, tt.expected, 0.001) {
				t.Errorf("Calculate(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestWhitespaceHandling tests tolerance for various whitespace patterns
func TestWhitespaceHandling(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
	}{
		{"Spaces Around Operators", " 2 + 3 ", 5.0},
		{"Multiple Spaces", "2    +    3", 5.0},
		{"Tabs", "2\t+\t3", 5.0},
		{"Mixed Whitespace", " 2  + 3\t", 5.0},
		{"Complex Expression with Spaces", " ( 2 + 3 ) * 4 ", 20.0},
		{"No Spaces", "2+3*4", 14.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if err != nil {
				t.Errorf("Calculate(%q) returned error: %v", tt.input, err)
				return
			}
			if !floatEquals(result, tt.expected, 0.001) {
				t.Errorf("Calculate(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestPrecisionAndRounding tests decimal precision and rounding behavior
func TestPrecisionAndRounding(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
	}{
		{"Repeating Decimal", "1 / 3", 0.333},
		{"Excessive Precision Input", "2.1234 * 2", 4.247},
		{"Complex Rounding", "10 / 3 + 1", 4.333},
		{"Exact Results", "2.5 + 1.5", 4.0},
		{"Large Number Rounding", "1000.1234 + 2000.5678", 3000.691},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if err != nil {
				t.Errorf("Calculate(%q) returned error: %v", tt.input, err)
				return
			}
			if !floatEquals(result, tt.expected, 0.001) {
				t.Errorf("Calculate(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestZeroValueHandling tests zero values in all operational contexts
func TestZeroValueHandling(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
	}{
		{"Zero as Left Operand Addition", "0 + 5", 5.0},
		{"Zero as Right Operand Addition", "5 + 0", 5.0},
		{"Zero as Left Operand Subtraction", "0 - 5", -5.0},
		{"Zero as Right Operand Subtraction", "5 - 0", 5.0},
		{"Zero as Left Operand Multiplication", "0 * 5", 0.0},
		{"Zero as Right Operand Multiplication", "5 * 0", 0.0},
		{"Zero Result from Subtraction", "5 - 5", 0.0},
		{"Zero Result from Addition", "-5 + 5", 0.0},
		{"Negative Zero Handling", "-0", 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if err != nil {
				t.Errorf("Calculate(%q) returned error: %v", tt.input, err)
				return
			}
			if !floatEquals(result, tt.expected, 0.001) {
				t.Errorf("Calculate(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestMathematicalProperties tests mathematical properties like commutativity
func TestMathematicalProperties(t *testing.T) {
	// Commutativity tests
	commutativeTests := []struct {
		name  string
		expr1 string
		expr2 string
	}{
		{"Addition Commutativity", "3 + 5", "5 + 3"},
		{"Multiplication Commutativity", "4 * 7", "7 * 4"},
		{"Complex Addition Commutativity", "(2 + 3) + 4", "4 + (2 + 3)"},
		{"Complex Multiplication Commutativity", "(2 * 3) * 4", "4 * (2 * 3)"},
	}

	for _, tt := range commutativeTests {
		t.Run(tt.name, func(t *testing.T) {
			result1, err1 := Calculate(tt.expr1)
			result2, err2 := Calculate(tt.expr2)

			if err1 != nil || err2 != nil {
				t.Errorf("Calculate returned errors: %v, %v", err1, err2)
				return
			}

			if !floatEquals(result1, result2, 0.001) {
				t.Errorf("Commutativity failed: %s = %v, %s = %v", tt.expr1, result1, tt.expr2, result2)
			}
		})
	}

	// Identity element tests
	identityTests := []struct {
		name     string
		input    string
		expected float64
	}{
		{"Additive Identity Left", "0 + 7", 7.0},
		{"Additive Identity Right", "7 + 0", 7.0},
		{"Multiplicative Identity Left", "1 * 7", 7.0},
		{"Multiplicative Identity Right", "7 * 1", 7.0},
	}

	for _, tt := range identityTests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if err != nil {
				t.Errorf("Calculate(%q) returned error: %v", tt.input, err)
				return
			}
			if !floatEquals(result, tt.expected, 0.001) {
				t.Errorf("Calculate(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}

	// Distributive property tests
	distributiveTests := []struct {
		name  string
		expr1 string
		expr2 string
	}{
		{"Distributive Property 1", "2 * (3 + 4)", "2 * 3 + 2 * 4"},
		{"Distributive Property 2", "5 * (6 - 2)", "5 * 6 - 5 * 2"},
		{"Complex Distributive", "(2 + 1) * (3 + 4)", "(2 + 1) * 3 + (2 + 1) * 4"},
	}

	for _, tt := range distributiveTests {
		t.Run(tt.name, func(t *testing.T) {
			result1, err1 := Calculate(tt.expr1)
			result2, err2 := Calculate(tt.expr2)

			if err1 != nil || err2 != nil {
				t.Errorf("Calculate returned errors: %v, %v", err1, err2)
				return
			}

			if !floatEquals(result1, result2, 0.001) {
				t.Errorf("Distributive property failed: %s = %v, %s = %v", tt.expr1, result1, tt.expr2, result2)
			}
		})
	}
}

// TestSingleValueHandling tests minimal valid expressions
func TestSingleValueHandling(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
	}{
		{"Single Digit", "5", 5.0},
		{"Single Integer", "123", 123.0},
		{"Single Decimal", "3.14", 3.14},
		{"Single Negative", "-42", -42.0},
		{"Single Zero", "0", 0.0},
		{"Single Negative Zero", "-0", 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if err != nil {
				t.Errorf("Calculate(%q) returned error: %v", tt.input, err)
				return
			}
			if !floatEquals(result, tt.expected, 0.001) {
				t.Errorf("Calculate(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestErrorHandling tests all error conditions
func TestErrorHandling(t *testing.T) {
	// Empty input test
	t.Run("Empty String", func(t *testing.T) {
		_, err := Calculate("")
		if err == nil {
			t.Error("Calculate(\"\") should return an error")
			return
		}
		expectedError := "no result. Empty string provided"
		if err.Error() != expectedError {
			t.Errorf("Calculate(\"\") error = %v, expected %v", err.Error(), expectedError)
		}
	})

	// Malformed input tests
	malformedTests := []struct {
		name  string
		input string
	}{
		{"Mismatched Parentheses 1", "((2 + 3)"},
		{"Mismatched Parentheses 2", "(2 + 3))"},
		{"Invalid Characters", "2 + a"},
		{"Double Slash", "2 // 3"},
		{"Double Asterisk", "2 ** 3"},
		{"Mixed Invalid Operators", "2 */ 3"},
		{"Starting with Multiplication", "* 2 + 3"},
		{"Ending with Operator", "2 +"},
		{"Multiple Decimal Points", "2.5.3 + 1"},
		{"Invalid Character @", "2 @ 3"},
		{"Invalid Character &", "2 & 3"},
		{"Invalid Character ^", "2 ^ 3"},
		{"Invalid Character %", "2 % 3"},
		{"Invalid Character #", "2 # 3"},
		{"Orphaned Opening Parenthesis", "(2 + 3"},
		{"Orphaned Closing Parenthesis", "2 + 3)"},
		{"Empty Parentheses", "2 + () + 3"},
		{"Standalone Decimal Point", "2 + . + 3"},
		{"Whitespace Only", "   "},
		{"Starting with Division", "/ 2 + 3"},
		{"Consecutive Binary Operators", "2 +* 3"},
		{"Consecutive Division", "2 // 3"},
		{"Mixed Operator Chaos", "2 +*/ 3"},
	}

	expectedError := "no result. Input data is ill formed"
	for _, tt := range malformedTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Calculate(tt.input)
			if err == nil {
				t.Errorf("Calculate(%q) should return an error", tt.input)
				return
			}
			if err.Error() != expectedError {
				t.Errorf("Calculate(%q) error = %v, expected %v", tt.input, err.Error(), expectedError)
			}
		})
	}

	// Division by zero tests
	divisionByZeroTests := []struct {
		name  string
		input string
	}{
		{"Simple Division by Zero", "5 / 0"},
		{"Complex Division by Zero", "(2 + 3) / (4 - 4)"},
		{"Zero Result Division", "0 / 0"},
		{"Complex Expression with Zero Division", "10 + (5 / (3 - 3))"},
	}

	expectedDivZeroError := "division by zero"
	for _, tt := range divisionByZeroTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Calculate(tt.input)
			if err == nil {
				t.Errorf("Calculate(%q) should return division by zero error", tt.input)
				return
			}
			if err.Error() != expectedDivZeroError {
				t.Errorf("Calculate(%q) error = %v, expected %v", tt.input, err.Error(), expectedDivZeroError)
			}
		})
	}
}

// TestComplexInputValidation tests comprehensive input validation
func TestComplexInputValidation(t *testing.T) {
	// Test nested parentheses validation
	nestedTests := []struct {
		name     string
		input    string
		expected float64
	}{
		{"Deep Nesting Level 3", "(((2 + 3)))", 5.0},
		{"Deep Nesting Level 4", "((((5 * 2))))", 10.0},
		{"Mixed Deep Nesting", "(((2 + 3) * 4))", 20.0},
		{"Complex Deep Nesting", "((2 + (3 * (4 + 5))))", 29.0},
	}

	for _, tt := range nestedTests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if err != nil {
				t.Errorf("Calculate(%q) returned error: %v", tt.input, err)
				return
			}
			if !floatEquals(result, tt.expected, 0.001) {
				t.Errorf("Calculate(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}

	// Test cross-boundary parentheses detection
	crossBoundaryTests := []string{
		")2 + 3(",
		"2 + (3 * 4()",
		"2 + )3 * 4(",
	}

	expectedError := "no result. Input data is ill formed"
	for _, input := range crossBoundaryTests {
		t.Run("Cross Boundary: "+input, func(t *testing.T) {
			_, err := Calculate(input)
			if err == nil {
				t.Errorf("Calculate(%q) should return an error for cross-boundary parentheses", input)
				return
			}
			if err.Error() != expectedError {
				t.Errorf("Calculate(%q) error = %v, expected %v", input, err.Error(), expectedError)
			}
		})
	}
}

// TestStructuralValidation tests expression structure requirements
func TestStructuralValidation(t *testing.T) {
	// Valid structural tests
	validStructuralTests := []struct {
		name     string
		input    string
		expected float64
	}{
		{"Proper Binary Operator Placement", "2 + 3 * 4", 14.0},
		{"Unary at Start", "-5 + 3", -2.0},
		{"Unary after Opening Parenthesis", "2 + (-3)", -1.0},
		{"Complete Expression", "2 + 3 * 4 - 1", 13.0},
		{"Balanced Nested Parentheses", "((2 + 3) * (4 - 1))", 15.0},
	}

	for _, tt := range validStructuralTests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if err != nil {
				t.Errorf("Calculate(%q) returned error: %v", tt.input, err)
				return
			}
			if !floatEquals(result, tt.expected, 0.001) {
				t.Errorf("Calculate(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}

	// Invalid structural tests
	invalidStructuralTests := []string{
		"2 3",       // Missing operator
		"+ 2",       // Binary operator at start (not unary context)
		"2 + + + 3", // Too many consecutive operators
		"2 (3 + 4)", // Missing operator before parenthesis
		"(2 + 3) 4", // Missing operator after parenthesis
	}

	expectedError := "no result. Input data is ill formed"
	for _, input := range invalidStructuralTests {
		t.Run("Invalid Structure: "+input, func(t *testing.T) {
			_, err := Calculate(input)
			if err == nil {
				t.Errorf("Calculate(%q) should return an error for invalid structure", input)
				return
			}
			if err.Error() != expectedError {
				t.Errorf("Calculate(%q) error = %v, expected %v", input, err.Error(), expectedError)
			}
		})
	}
}

// TestPerformanceAndRobustness tests edge cases and boundary conditions
func TestPerformanceAndRobustness(t *testing.T) {
	// Test with reasonable expression complexity
	complexExpressionTests := []struct {
		name     string
		input    string
		expected float64
	}{
		{"Long Expression", "1 + 2 + 3 + 4 + 5 + 6 + 7 + 8 + 9 + 10", 55.0},
		{"Deep Arithmetic", "((((1 + 2) * 3) + 4) * 5)", 65.0},
		{"Mixed Long Expression", "1 * 2 + 3 * 4 + 5 * 6 + 7 * 8", 100.0},
	}

	for _, tt := range complexExpressionTests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if err != nil {
				t.Errorf("Calculate(%q) returned error: %v", tt.input, err)
				return
			}
			if !floatEquals(result, tt.expected, 0.001) {
				t.Errorf("Calculate(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}

	// Test deterministic behavior - same input should always produce same output
	deterministicTests := []string{
		"2 + 3 * 4",
		"((2 + 3) * 4) - 5",
		"1 / 3",
		"-5 + ++3",
	}

	for _, input := range deterministicTests {
		t.Run("Deterministic: "+input, func(t *testing.T) {
			result1, err1 := Calculate(input)
			result2, err2 := Calculate(input)

			// Both should have same error state
			if (err1 == nil) != (err2 == nil) {
				t.Errorf("Inconsistent error state for %q: %v vs %v", input, err1, err2)
				return
			}

			// If no errors, results should be identical
			if err1 == nil && !floatEquals(result1, result2, 0.0001) {
				t.Errorf("Non-deterministic results for %q: %v vs %v", input, result1, result2)
			}

			// If errors, messages should be identical
			if err1 != nil && err1.Error() != err2.Error() {
				t.Errorf("Non-deterministic error messages for %q: %v vs %v", input, err1.Error(), err2.Error())
			}
		})
	}
}
