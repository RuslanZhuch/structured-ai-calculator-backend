package main

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Calculate computes the result of arbitrary mathematical formulas provided as strings
func Calculate(formula string) (float64, error) {
	// Phase 1: Input validation
	if err := validateInput(formula); err != nil {
		return 0, err
	}

	// Phase 2: Preprocessing - remove whitespace
	cleaned := strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(formula, " ", ""), "\t", ""), "\n", "")

	// Phase 3: Additional structural validation
	if err := validateStructure(cleaned); err != nil {
		return 0, err
	}

	// Phase 4: Parse and evaluate expression
	result, err := parseExpression(cleaned, 0)
	if err != nil {
		return 0, err
	}

	// Phase 5: Ensure entire input was consumed
	if result.pos != len(cleaned) {
		return 0, errors.New("no result. Input data is ill formed")
	}

	// Phase 6: Round to 3 decimal places
	return roundTo3Decimals(result.value), nil
}

// parseResult holds parsing result and position
type parseResult struct {
	value float64
	pos   int
}

// validateInput performs initial input validation
func validateInput(input string) error {
	// Check for empty input
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return errors.New("no result. Empty string provided")
	}

	// Check for valid characters only
	validChars := regexp.MustCompile(`^[0-9+\-*/.() \t\n]*$`)
	if !validChars.MatchString(input) {
		return errors.New("no result. Input data is ill formed")
	}

	return nil
}

// validateStructure performs detailed structural validation
func validateStructure(input string) error {
	if len(input) == 0 {
		return errors.New("no result. Empty string provided")
	}

	// Check for starting with * or /
	if input[0] == '*' || input[0] == '/' {
		return errors.New("no result. Input data is ill formed")
	}

	// Check for ending with operators
	lastChar := input[len(input)-1]
	if lastChar == '+' || lastChar == '-' || lastChar == '*' || lastChar == '/' {
		return errors.New("no result. Input data is ill formed")
	}

	// Check for balanced parentheses and empty parentheses
	parenCount := 0
	for i, char := range input {
		if char == '(' {
			parenCount++
			// Check for empty parentheses
			if i+1 < len(input) && input[i+1] == ')' {
				return errors.New("no result. Input data is ill formed")
			}
		} else if char == ')' {
			parenCount--
			if parenCount < 0 {
				return errors.New("no result. Input data is ill formed")
			}
		}
	}
	if parenCount != 0 {
		return errors.New("no result. Input data is ill formed")
	}

	// Check for invalid operator combinations
	for i := 0; i < len(input)-1; i++ {
		char := input[i]
		next := input[i+1]

		// Invalid two-character operator combinations
		if char == '/' && next == '/' {
			return errors.New("no result. Input data is ill formed")
		}
		if char == '*' && next == '*' {
			return errors.New("no result. Input data is ill formed")
		}
		if char == '*' && next == '/' {
			return errors.New("no result. Input data is ill formed")
		}
		if char == '+' && next == '*' {
			return errors.New("no result. Input data is ill formed")
		}
		if char == '-' && next == '/' {
			return errors.New("no result. Input data is ill formed")
		}
		if char == '/' && next == '*' {
			return errors.New("no result. Input data is ill formed")
		}
		if char == '*' && next == '+' {
			return errors.New("no result. Input data is ill formed")
		}
	}

	// Check for multiple decimal points in numbers
	inNumber := false
	hasDecimal := false
	for _, char := range input {
		if char >= '0' && char <= '9' {
			if !inNumber {
				inNumber = true
				hasDecimal = false
			}
		} else if char == '.' {
			if !inNumber {
				inNumber = true
				hasDecimal = true
			} else if hasDecimal {
				return errors.New("no result. Input data is ill formed")
			} else {
				hasDecimal = true
			}
		} else {
			inNumber = false
			hasDecimal = false
		}
	}

	return nil
}

// parseExpression parses addition and subtraction (lowest precedence)
func parseExpression(input string, startPos int) (parseResult, error) {
	left, err := parseTerm(input, startPos)
	if err != nil {
		return parseResult{}, err
	}

	pos := left.pos
	for pos < len(input) && (input[pos] == '+' || input[pos] == '-') {
		op := input[pos]
		pos++

		right, err := parseTerm(input, pos)
		if err != nil {
			return parseResult{}, err
		}

		if op == '+' {
			left.value += right.value
		} else { // op == '-'
			left.value -= right.value
		}
		pos = right.pos
	}

	return parseResult{value: left.value, pos: pos}, nil
}

// parseTerm parses multiplication and division (higher precedence)
func parseTerm(input string, startPos int) (parseResult, error) {
	left, err := parseFactor(input, startPos)
	if err != nil {
		return parseResult{}, err
	}

	pos := left.pos
	for pos < len(input) && (input[pos] == '*' || input[pos] == '/') {
		op := input[pos]
		pos++

		right, err := parseFactor(input, pos)
		if err != nil {
			return parseResult{}, err
		}

		if op == '*' {
			left.value *= right.value
		} else { // op == '/'
			if right.value == 0 {
				return parseResult{}, errors.New("division by zero")
			}
			left.value /= right.value
		}
		pos = right.pos
	}

	return parseResult{value: left.value, pos: pos}, nil
}

// parseFactor parses parentheses, numbers, and signs (highest precedence)
func parseFactor(input string, startPos int) (parseResult, error) {
	pos := startPos

	// Skip any leading signs and accumulate them
	sign := 1
	for pos < len(input) && (input[pos] == '+' || input[pos] == '-') {
		if input[pos] == '-' {
			sign *= -1
		}
		pos++
	}

	if pos >= len(input) {
		return parseResult{}, errors.New("no result. Input data is ill formed")
	}

	// Handle parentheses
	if input[pos] == '(' {
		pos++ // skip '('
		result, err := parseExpression(input, pos)
		if err != nil {
			return parseResult{}, err
		}
		pos = result.pos
		if pos >= len(input) || input[pos] != ')' {
			return parseResult{}, errors.New("no result. Input data is ill formed")
		}
		pos++ // skip ')'
		return parseResult{value: float64(sign) * result.value, pos: pos}, nil
	}

	// Handle numbers
	if (input[pos] >= '0' && input[pos] <= '9') || input[pos] == '.' {
		numStart := pos
		hasDecimal := false

		// Handle leading decimal point
		if input[pos] == '.' {
			hasDecimal = true
			pos++
			// Must have digits after decimal
			if pos >= len(input) || input[pos] < '0' || input[pos] > '9' {
				return parseResult{}, errors.New("no result. Input data is ill formed")
			}
		}

		for pos < len(input) && ((input[pos] >= '0' && input[pos] <= '9') || (input[pos] == '.' && !hasDecimal)) {
			if input[pos] == '.' {
				hasDecimal = true
			}
			pos++
		}

		numStr := input[numStart:pos]
		val, err := strconv.ParseFloat(numStr, 64)
		if err != nil {
			return parseResult{}, errors.New("no result. Input data is ill formed")
		}

		// Round input to 3 decimal places as per specification
		val = roundTo3Decimals(val)
		return parseResult{value: float64(sign) * val, pos: pos}, nil
	}

	return parseResult{}, errors.New("no result. Input data is ill formed")
}

// roundTo3Decimals rounds a float64 to 3 decimal places
func roundTo3Decimals(val float64) float64 {
	return math.Round(val*1000) / 1000
}
