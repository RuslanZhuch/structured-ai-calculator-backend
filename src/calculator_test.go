package main

import (
	"math"
	"testing"
)

// Helper function to compare float64 values with precision tolerance
func floatEquals(a, b float64) bool {
	return math.Abs(a-b) < 0.001
}

// TestBasicOperations tests fundamental arithmetic operations from Section 10.2
func TestBasicOperations(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
		hasError bool
	}{
		// Simple addition
		{"Simple Addition", "2 + 3", 5.0, false},
		// Simple subtraction
		{"Simple Subtraction", "10 - 4", 6.0, false},
		// Simple multiplication
		{"Simple Multiplication", "3 * 4", 12.0, false},
		// Simple division
		{"Simple Division", "15 / 3", 5.0, false},
		// Single numeric values
		{"Single Numeric Value", "42", 42.0, false},
		// Negative single values
		{"Negative Single Value", "-5", -5.0, false},
		// Decimal number expressions
		{"Decimal Operations", "2.5 + 3.7", 6.2, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error but got result: %v", result)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if !floatEquals(result, tt.expected) {
					t.Errorf("Expected %v, got %v", tt.expected, result)
				}
			}
		})
	}
}

// TestComplexExpressions tests complex nested expressions from Section 10.1
func TestComplexExpressions(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
		hasError bool
	}{
		{"Complex Expression 1", "((2 + 3) * 4) - 5", 15.0, false},
		{"Complex Expression 2", "10 + ((8 - 3) * 2)", 20.0, false},
		{"Complex Expression 3", "(5 + (3 * 2)) / 11", 1.0, false},
		{"Complex Expression 4", "((20 - 5) / 3) + 2", 7.0, false},
		{"Complex Expression 5", "(2 + (3 * (4 - 1)))", 11.0, false},
		{"Complex Expression 6", "((10 + 5) * 2) - (8 / 4)", 28.0, false},
		{"Complex Expression 7", "(((2 + 1) * 3) - 4) + 5", 10.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error but got result: %v", result)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if !floatEquals(result, tt.expected) {
					t.Errorf("Expected %v, got %v", tt.expected, result)
				}
			}
		})
	}
}

// TestOperatorPrecedence tests PEMDAS compliance from Section 10.3
func TestOperatorPrecedence(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
		hasError bool
	}{
		// Mixed precedence - multiplication first
		{"Multiplication Precedence", "2 + 3 * 4", 14.0, false},
		// Mixed precedence - division first
		{"Division Precedence", "10 - 6 / 2", 7.0, false},
		// Same precedence - left-to-right evaluation
		{"Left-to-Right Evaluation", "8 / 2 * 3", 12.0, false},
		// Complex precedence expression
		{"Complex Precedence 1", "2 * 3 + 4 * 5 - 6 / 2", 23.0, false},
		{"Complex Precedence 2", "2 + 3 * 4 - 5 / 5", 13.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error but got result: %v", result)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if !floatEquals(result, tt.expected) {
					t.Errorf("Expected %v, got %v", tt.expected, result)
				}
			}
		})
	}
}

// TestValidOperatorCombinations tests multi-sign sequences from Section 10.4
func TestValidOperatorCombinations(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
		hasError bool
	}{
		{"Double Plus", "5 + +3", 8.0, false},
		{"Double Minus", "5 - -3", 8.0, false},
		{"Plus-Minus", "5 + -3", 2.0, false},
		{"Minus-Plus", "5 - +3", 2.0, false},
		{"Multiple Positive Signs", "++5", 5.0, false},
		{"Multiple Negative Signs", "--5", 5.0, false},
		{"Mixed Sign Sequence 1", "+-5", -5.0, false},
		{"Mixed Sign Sequence 2", "-+5", -5.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error but got result: %v", result)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if !floatEquals(result, tt.expected) {
					t.Errorf("Expected %v, got %v", tt.expected, result)
				}
			}
		})
	}
}

// TestWhitespaceHandling tests whitespace tolerance from Section 10.5
func TestWhitespaceHandling(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
		hasError bool
	}{
		{"Spaces Around Operators", " 2 + 3 ", 5.0, false},
		{"Multiple Spaces", "2    +    3", 5.0, false},
		{"Tabs", "2\t+\t3", 5.0, false},
		{"Mixed Whitespace", " 2  + 3\t", 5.0, false},
		{"Complex With Spaces", " ( 2 + 3 ) * 4 ", 20.0, false},
		{"No Spaces", "2+3*4", 14.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error but got result: %v", result)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if !floatEquals(result, tt.expected) {
					t.Errorf("Expected %v, got %v", tt.expected, result)
				}
			}
		})
	}
}

// TestPrecisionAndRounding tests 3-decimal precision from Section 10.6
func TestPrecisionAndRounding(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
		hasError bool
	}{
		{"Repeating Decimal", "1 / 3", 0.333, false},
		{"Input Precision Handling", "2.1234 * 2", 4.247, false},
		{"Complex Rounding", "10 / 3 + 1", 4.333, false},
		{"Exact Results", "2.5 + 1.5", 4.0, false},
		{"Large Number Rounding", "1000.1234 + 2000.5678", 3000.691, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error but got result: %v", result)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if !floatEquals(result, tt.expected) {
					t.Errorf("Expected %v, got %v", tt.expected, result)
				}
			}
		})
	}
}

// TestZeroValueHandling tests zero in all operational contexts from Section 5.5
func TestZeroValueHandling(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
		hasError bool
	}{
		// Zero as left operand
		{"Zero as Left Operand Addition", "0 + 5", 5.0, false},
		{"Zero as Left Operand Multiplication", "0 * 5", 0.0, false},
		// Zero as right operand
		{"Zero as Right Operand Addition", "5 + 0", 5.0, false},
		{"Zero as Right Operand Multiplication", "5 * 0", 0.0, false},
		// Additive identity
		{"Additive Identity", "42 + 0", 42.0, false},
		// Multiplicative absorption
		{"Multiplicative Absorption", "999 * 0", 0.0, false},
		// Zero results
		{"Zero Result from Subtraction", "5 - 5", 0.0, false},
		{"Zero Result from Multiplication", "0 * 100", 0.0, false},
		// Subtracting zero
		{"Subtracting Zero", "10 - 0", 10.0, false},
		// Zero in complex expressions
		{"Zero in Complex Expression", "(5 + 0) * (3 - 0)", 15.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error but got result: %v", result)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if !floatEquals(result, tt.expected) {
					t.Errorf("Expected %v, got %v", tt.expected, result)
				}
			}
		})
	}
}

// TestMathematicalProperties tests commutativity and identity from Section 9.1.1
func TestMathematicalProperties(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
		hasError bool
	}{
		// Commutativity of addition
		{"Addition Commutativity 1", "3 + 5", 8.0, false},
		{"Addition Commutativity 2", "5 + 3", 8.0, false},
		// Commutativity of multiplication
		{"Multiplication Commutativity 1", "4 * 7", 28.0, false},
		{"Multiplication Commutativity 2", "7 * 4", 28.0, false},
		// Multiplicative identity
		{"Multiplicative Identity 1", "15 * 1", 15.0, false},
		{"Multiplicative Identity 2", "1 * 15", 15.0, false},
		// Additive identity
		{"Additive Identity 1", "25 + 0", 25.0, false},
		{"Additive Identity 2", "0 + 25", 25.0, false},
		// Distributive property
		{"Distributive Property", "3 * (4 + 5)", 27.0, false},
		{"Distributive Expansion", "3 * 4 + 3 * 5", 27.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error but got result: %v", result)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if !floatEquals(result, tt.expected) {
					t.Errorf("Expected %v, got %v", tt.expected, result)
				}
			}
		})
	}
}

// TestErrorHandling tests all mandatory error cases from Section 10.7
func TestErrorHandling(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedError string
	}{
		// Empty string
		{"Empty String", "", "no result. Empty string provided"},
		// Braces mismatch
		{"Mismatched Opening Brace", "((2 + 3)", "no result. Input data is ill formed"},
		{"Extra Closing Brace", "(2 + 3))", "no result. Input data is ill formed"},
		// Invalid characters
		{"Invalid Character Letter", "2 + a", "no result. Input data is ill formed"},
		{"Invalid Character Symbol", "2 @ 3", "no result. Input data is ill formed"},
		{"Invalid Character Hash", "5 # 2", "no result. Input data is ill formed"},
		// Invalid operator combinations
		{"Double Division", "2 // 3", "no result. Input data is ill formed"},
		{"Double Asterisk", "2 ** 3", "no result. Input data is ill formed"},
		{"Mixed Invalid Operators 1", "2 */ 3", "no result. Input data is ill formed"},
		{"Mixed Invalid Operators 2", "2 +* 3", "no result. Input data is ill formed"},
		{"Mixed Invalid Operators 3", "2 -/ 3", "no result. Input data is ill formed"},
		// Structural errors
		{"Starting with Multiplication", "* 2 + 3", "no result. Input data is ill formed"},
		{"Starting with Division", "/ 2 + 3", "no result. Input data is ill formed"},
		{"Ending with Plus", "2 +", "no result. Input data is ill formed"},
		{"Ending with Minus", "2 -", "no result. Input data is ill formed"},
		{"Ending with Multiplication", "2 *", "no result. Input data is ill formed"},
		{"Ending with Division", "2 /", "no result. Input data is ill formed"},
		// Multiple decimal points
		{"Multiple Decimal Points", "2.5.3 + 1", "no result. Input data is ill formed"},
		// Whitespace-only input
		{"Whitespace Only", "   ", "no result. Empty string provided"},
		{"Tabs Only", "\t\t", "no result. Empty string provided"},
		// Division by zero
		{"Simple Division by Zero", "5 / 0", "division by zero"},
		{"Complex Division by Zero", "(2 + 3) / (4 - 4)", "division by zero"},
		{"Nested Division by Zero", "10 / (2 - 2)", "division by zero"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Calculate(tt.input)
			if err == nil {
				t.Errorf("Expected error '%s' but got no error", tt.expectedError)
			} else if err.Error() != tt.expectedError {
				t.Errorf("Expected error '%s', got '%s'", tt.expectedError, err.Error())
			}
		})
	}
}

// TestEnhancedValidation tests extended validation from Section 9.3.1
func TestEnhancedValidation(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedError string
	}{
		// Extended invalid characters
		{"Percent Symbol", "50 % 10", "no result. Input data is ill formed"},
		{"Ampersand", "5 & 3", "no result. Input data is ill formed"},
		{"Caret", "2 ^ 3", "no result. Input data is ill formed"},
		{"Dollar Sign", "5 $ 2", "no result. Input data is ill formed"},
		{"Exclamation", "5 ! 2", "no result. Input data is ill formed"},
		// Empty parentheses
		{"Empty Parentheses", "5 + ()", "no result. Input data is ill formed"},
		// Standalone decimal points
		{"Standalone Decimal Point", "5 + .", "no result. Input data is ill formed"},
		{"Decimal at Start", ". + 5", "no result. Input data is ill formed"},
		// Nested empty parentheses
		{"Nested Empty Parentheses", "5 + (())", "no result. Input data is ill formed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Calculate(tt.input)
			if err == nil {
				t.Errorf("Expected error '%s' but got no error", tt.expectedError)
			} else if err.Error() != tt.expectedError {
				t.Errorf("Expected error '%s', got '%s'", tt.expectedError, err.Error())
			}
		})
	}
}

// TestEdgeCases tests additional edge cases for robustness
func TestEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
		hasError bool
	}{
		// Very simple expressions
		{"Single Digit", "7", 7.0, false},
		{"Single Zero", "0", 0.0, false},
		{"Negative Zero", "-0", 0.0, false},
		// Parentheses around single values
		{"Parentheses Single Value", "(42)", 42.0, false},
		{"Nested Parentheses Single", "((5))", 5.0, false},
		// Large numbers within reasonable range
		{"Large Addition", "999999 + 1", 1000000.0, false},
		// Very small decimals
		{"Small Decimals", "0.001 + 0.002", 0.003, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.input)
			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error but got result: %v", result)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if !floatEquals(result, tt.expected) {
					t.Errorf("Expected %v, got %v", tt.expected, result)
				}
			}
		})
	}
}
