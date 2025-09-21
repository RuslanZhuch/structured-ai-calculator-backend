package calculator

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// Token types
type TokenType int

const (
	NUMBER TokenType = iota
	PLUS
	MINUS
	MULTIPLY
	DIVIDE
	LPAREN
	RPAREN
	EOF
)

// Token represents a parsed token
type Token struct {
	Type  TokenType
	Value string
}

// Lexer tokenizes the input string
type Lexer struct {
	input string
	pos   int
	char  rune
}

// NewLexer creates a new lexer instance
func NewLexer(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

// readChar advances position and reads next character
func (l *Lexer) readChar() {
	if l.pos >= len(l.input) {
		l.char = 0 // EOF
	} else {
		l.char = rune(l.input[l.pos])
	}
	l.pos++
}

// peekChar returns next character without advancing position
func (l *Lexer) peekChar() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	return rune(l.input[l.pos])
}

// skipWhitespace skips whitespace characters
func (l *Lexer) skipWhitespace() {
	for unicode.IsSpace(l.char) {
		l.readChar()
	}
}

// readNumber reads a complete number (including decimals)
func (l *Lexer) readNumber() string {
	start := l.pos - 1
	decimalCount := 0

	for unicode.IsDigit(l.char) || l.char == '.' {
		if l.char == '.' {
			decimalCount++
			if decimalCount > 1 {
				// Multiple decimal points - invalid
				break
			}
		}
		l.readChar()
	}

	return l.input[start : l.pos-1]
}

// NextToken returns the next token
func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	switch l.char {
	case '+':
		l.readChar()
		return Token{PLUS, "+"}
	case '-':
		l.readChar()
		return Token{MINUS, "-"}
	case '*':
		l.readChar()
		return Token{MULTIPLY, "*"}
	case '/':
		l.readChar()
		return Token{DIVIDE, "/"}
	case '(':
		l.readChar()
		return Token{LPAREN, "("}
	case ')':
		l.readChar()
		return Token{RPAREN, ")"}
	case 0:
		return Token{EOF, ""}
	default:
		if unicode.IsDigit(l.char) {
			return Token{NUMBER, l.readNumber()}
		}
		// Invalid character
		char := string(l.char)
		l.readChar()
		return Token{EOF, char} // Use EOF type to signal error, store invalid char in value
	}
}

// Parser parses tokens into expressions
type Parser struct {
	lexer        *Lexer
	currentToken Token
	peekToken    Token
}

// NewParser creates a new parser instance
func NewParser(lexer *Lexer) *Parser {
	p := &Parser{lexer: lexer}
	p.nextToken()
	p.nextToken()
	return p
}

// nextToken advances to next token
func (p *Parser) nextToken() {
	p.currentToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
}

// parseExpression parses a complete expression
func (p *Parser) parseExpression() (float64, error) {
	return p.parseAddSubtract()
}

// parseAddSubtract parses addition and subtraction (lowest precedence)
func (p *Parser) parseAddSubtract() (float64, error) {
	left, err := p.parseMultiplyDivide()
	if err != nil {
		return 0, err
	}

	for p.currentToken.Type == PLUS || p.currentToken.Type == MINUS {
		op := p.currentToken.Type
		p.nextToken()
		right, err := p.parseMultiplyDivide()
		if err != nil {
			return 0, err
		}

		if op == PLUS {
			left += right
		} else {
			left -= right
		}
	}

	return left, nil
}

// parseMultiplyDivide parses multiplication and division (higher precedence)
func (p *Parser) parseMultiplyDivide() (float64, error) {
	left, err := p.parseUnary()
	if err != nil {
		return 0, err
	}

	for p.currentToken.Type == MULTIPLY || p.currentToken.Type == DIVIDE {
		op := p.currentToken.Type
		p.nextToken()
		right, err := p.parseUnary()
		if err != nil {
			return 0, err
		}

		if op == MULTIPLY {
			left *= right
		} else {
			if right == 0 {
				return 0, errors.New("division by zero")
			}
			left /= right
		}
	}

	return left, nil
}

// parseUnary parses unary operators (+ and -)
func (p *Parser) parseUnary() (float64, error) {
	if p.currentToken.Type == PLUS || p.currentToken.Type == MINUS {
		op := p.currentToken.Type
		p.nextToken()
		value, err := p.parseUnary()
		if err != nil {
			return 0, err
		}
		if op == MINUS {
			return -value, nil
		}
		return value, nil
	}

	return p.parsePrimary()
}

// parsePrimary parses primary expressions (numbers and parenthesized expressions)
func (p *Parser) parsePrimary() (float64, error) {
	switch p.currentToken.Type {
	case NUMBER:
		value, err := strconv.ParseFloat(p.currentToken.Value, 64)
		if err != nil {
			return 0, errors.New("no result. Input data is ill formed")
		}
		p.nextToken()
		return value, nil

	case LPAREN:
		p.nextToken() // consume '('
		value, err := p.parseExpression()
		if err != nil {
			return 0, err
		}
		if p.currentToken.Type != RPAREN {
			return 0, errors.New("no result. Input data is ill formed")
		}
		p.nextToken() // consume ')'
		return value, nil

	default:
		return 0, errors.New("no result. Input data is ill formed")
	}
}

// validateInput performs comprehensive input validation
func validateInput(input string) error {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		if input == "" {
			return errors.New("no result. Empty string provided")
		} else {
			// Whitespace only input
			return errors.New("no result. Input data is ill formed")
		}
	}

	// Check for invalid characters
	for _, char := range input {
		if !unicode.IsDigit(char) && !unicode.IsSpace(char) &&
			char != '+' && char != '-' && char != '*' && char != '/' &&
			char != '(' && char != ')' && char != '.' {
			return errors.New("no result. Input data is ill formed")
		}
	}

	// Check for invalid operator combinations using simple string checking
	invalidCombos := []string{"//", "**", "*/", "+*", "-/", "*+", "/*", "+/", "-*"}
	for _, combo := range invalidCombos {
		if strings.Contains(input, combo) {
			return errors.New("no result. Input data is ill formed")
		}
	}

	// Remove whitespace for structural checks
	cleaned := strings.ReplaceAll(input, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "\t", "")

	// Check for too many consecutive + or - operators (more than 2 in a row)
	for i := 0; i < len(cleaned)-2; i++ {
		if (cleaned[i] == '+' || cleaned[i] == '-') &&
			(cleaned[i+1] == '+' || cleaned[i+1] == '-') &&
			(cleaned[i+2] == '+' || cleaned[i+2] == '-') {
			return errors.New("no result. Input data is ill formed")
		}
	}

	// Special case: single + or - at start with space should be invalid
	// This catches cases like "+ 2" which should be binary but has no left operand
	if len(cleaned) >= 2 && (cleaned[0] == '+') &&
		(unicode.IsDigit(rune(cleaned[1])) || cleaned[1] == '(') {
		// Check if original input has space after the +
		if len(input) > 0 && input[0] == '+' && len(input) > 1 && unicode.IsSpace(rune(input[1])) {
			return errors.New("no result. Input data is ill formed")
		}
	}

	// Check for starting/ending with binary operators
	if len(cleaned) > 0 {
		if cleaned[0] == '*' || cleaned[0] == '/' {
			return errors.New("no result. Input data is ill formed")
		}
		lastChar := cleaned[len(cleaned)-1]
		if lastChar == '+' || lastChar == '-' || lastChar == '*' || lastChar == '/' {
			return errors.New("no result. Input data is ill formed")
		}
	}

	// Check parentheses balance
	openCount := 0
	for _, char := range cleaned {
		if char == '(' {
			openCount++
		} else if char == ')' {
			openCount--
			if openCount < 0 {
				return errors.New("no result. Input data is ill formed")
			}
		}
	}
	if openCount != 0 {
		return errors.New("no result. Input data is ill formed")
	}

	// Check for empty parentheses
	if strings.Contains(cleaned, "()") {
		return errors.New("no result. Input data is ill formed")
	}

	// Check for standalone decimal points
	if strings.Contains(input, " . ") || strings.Contains(input, ".+") ||
		strings.Contains(input, ".-") || strings.Contains(input, ".*") ||
		strings.Contains(input, "./") {
		return errors.New("no result. Input data is ill formed")
	}

	// Check for numbers with multiple decimal points
	parts := strings.FieldsFunc(cleaned, func(r rune) bool {
		return r == '+' || r == '-' || r == '*' || r == '/' || r == '(' || r == ')'
	})
	for _, part := range parts {
		if part == "" {
			continue
		}
		decimalCount := strings.Count(part, ".")
		if decimalCount > 1 {
			return errors.New("no result. Input data is ill formed")
		}
		// Check for standalone decimal point
		if part == "." {
			return errors.New("no result. Input data is ill formed")
		}
	}

	return nil
}

// roundTo3Decimals rounds a float64 to 3 decimal places
func roundTo3Decimals(val float64) float64 {
	return math.Round(val*1000) / 1000
}

// Calculate takes a string formula and returns the computed result and any error
// This function handles basic arithmetic operations: +, -, *, /
// It also handles parentheses for complex expressions
func Calculate(formula string) (float64, error) {
	// Input validation
	if err := validateInput(formula); err != nil {
		return 0, err
	}

	// Create lexer and parser
	lexer := NewLexer(formula)
	parser := NewParser(lexer)

	// Parse and evaluate expression
	result, err := parser.parseExpression()
	if err != nil {
		return 0, err
	}

	// Check if we consumed all tokens
	if parser.currentToken.Type != EOF {
		// Check if we have an invalid character stored in EOF token value
		if parser.currentToken.Value != "" && parser.currentToken.Value != "EOF" {
			return 0, errors.New("no result. Input data is ill formed")
		}
		return 0, errors.New("no result. Input data is ill formed")
	}

	// Round result to 3 decimal places
	return roundTo3Decimals(result), nil
}
