# Calculator Backend - Design Specification

## 1. System Overview

Calculator-backend is a library written in Go that provides an interface to compute the result of arbitrary mathematical formulas provided as strings. The system handles basic arithmetic operations (+, -, *, /) and supports parentheses for complex expressions.

## 2. System Architecture

- **Language**: Go (Golang)
- **Package**: Single package implementation
- **Thread Safety**: Not required to be thread-safe
- **Execution Model**: Blocking operations

## 3. API Interface

### 3.1 Function Signature
All functions are located inside `calculator.go`:

```go
func Calculate(formula string) (float64, error)
```

### 3.2 Function Behavior
- **Input**: String containing mathematical formula
- **Output**: Tuple of float64 (result) and error
- **Execution**: Blocking function call
- **Thread Safety**: Not required

## 4. Supported Operations

### 4.1 Arithmetic Operators
- **Addition** (+): Standard addition of numeric values
- **Subtraction** (-): Standard subtraction, including handling of negative results
- **Multiplication** (*): Standard multiplication with proper precedence
- **Division** (/): Standard division with zero-division protection

### 4.2 Grouping Operators
- **Parentheses** ( ): Support for nested grouping operations of arbitrary depth

### 4.3 Operator Combinations
- **Valid Combinations**: ++, --, +-, -+, ect. are considered well-formed
- **Invalid Combinations**: //, **, */, +*, -/, ect. are considered malformed

## 5. Mathematical Behavior

### 5.1 Operator Precedence
The function follows standard mathematical operator precedence rules:
- Multiplication (*) and Division (/) have higher precedence than Addition (+) and Subtraction (-)
- Operations of equal precedence are evaluated left-to-right
- Parentheses override precedence rules

**Examples:**
- `"2 + 3 * 4"` evaluates to 14 (not 20)
- `"8 / 2 * 3"` evaluates to 12 (left-to-right: (8/2)*3)
- `"2 * 3 + 4 * 5 - 6 / 2"` evaluates to 23.0 (6 + 20 - 3)

### 5.2 Expression Evaluation
- **Nested Parentheses**: Evaluated from innermost to outermost
- **Operator Precedence**: Maintained within parenthetical groups
- **Complex Expressions**: Mixed precedence operations evaluate correctly

### 5.3 Number Handling
- **Single Values**: Numeric values returned as-is (e.g., "42" returns 42.0)
- **Negative Numbers**: Properly handled (e.g., "-5" returns -5.0)
- **Sign Resolution**: Multiple sign operators resolve correctly (e.g., "--5" returns 5.0)
- **Expression Integration**: Negative numbers in expressions work correctly (e.g., "10 + -5" returns 5.0)

### 5.4 Single Value and Simple Expression Requirements
The system must handle minimal valid expressions correctly:

1. **Single Digit Values**: Individual digits must be parsed and returned as valid numeric results
2. **Single Numeric Values**: Any valid numeric input (integer or decimal) must be processed correctly when provided alone
3. **Simple Binary Operations**: Basic two-operand expressions must be handled efficiently
4. **Minimal Expression Validation**: Even the simplest valid expressions must undergo full validation

### 5.5 Zero Value Handling Requirements
The system must correctly handle zero values in all operational contexts:

1. **Zero as Operand**: Zero must function correctly as both left and right operands in all operations
2. **Additive Identity**: Adding zero to any value must preserve the original value
3. **Multiplicative Absorption**: Multiplying any value by zero must result in zero
4. **Zero Results**: Operations that mathematically result in zero must return exactly zero
5. **Subtraction with Zero**: Subtracting zero from any value must preserve the original value
6. **Zero Sign Handling**: Negative zero and positive zero must be handled consistently

## 6. Input Requirements

### 6.1 Supported Input Formats
- **Integer Numbers**: 1, 42, -5
- **Decimal Numbers**: 2.5, -3.14, 0.001  
- **Signed Numbers**: +5, -10
- **Whitespace**: Spaces, tabs, and other whitespace characters are allowed throughout expressions

### 6.2 Valid Characters
Allowed characters in input strings:
- Digits: 0-9
- Operators: +, -, *, /
- Grouping: (, )
- Decimal point: .
- Whitespace: spaces, tabs

## 7. Data Precision Requirements

### 7.1 Input Precision
- Input numbers with more than 3 decimal places are rounded to 3 decimal places before calculation

### 7.2 Output Precision  
- Final results are rounded to 3 decimal places
- Intermediate calculations may maintain higher precision
- Example: `"1 / 3"` returns 0.333

## 8. Error Handling

### 8.1 Empty Input
- **Condition**: Empty string provided
- **Error Message**: `"no result. Empty string provided"`

### 8.2 Malformed Input
All malformed input cases return: `"no result. Input data is ill formed"`

**Conditions:**
- **Braces Mismatch**: Mismatched or improperly nested parentheses
- **Invalid Characters**: Characters other than digits, +, -, *, /, (, ), decimal points, or whitespace
- **Invalid Operator Combinations**: Impossible operator sequences like //, **, */, +*, -/
- **Structural Errors**: Expressions starting with * or /, expressions ending with operators

### 8.3 Division by Zero
- **Condition**: Any division operation where divisor equals zero
- **Error Message**: `"division by zero"`

## 9. General Behavioral Requirements

### 9.1 Arithmetic Operation Behavior
All arithmetic operations must follow these general principles:

1. **Commutative Operations**: Addition and multiplication must be commutative (a + b = b + a, a * b = b * a)
2. **Associative Operations**: Addition and multiplication must be associative when parentheses are used
3. **Identity Elements**: Adding zero or multiplying by one must return the original value
4. **Inverse Operations**: Subtraction must be the inverse of addition, division must be the inverse of multiplication
5. **Closure Property**: All valid arithmetic operations on valid numbers must produce valid numeric results
6. **Distributive Property**: Multiplication must distribute over addition (a * (b + c) = a * b + a * c)

### 9.1.1 Mathematical Property Validation Requirements
The system must demonstrably validate and maintain mathematical properties:

1. **Explicit Commutativity Validation**: The system must produce identical results for commutative operations regardless of operand order
2. **Explicit Identity Validation**: Operations with identity elements must demonstrably preserve the non-identity operand
3. **Explicit Inverse Validation**: Inverse operations must demonstrably cancel each other out
4. **Property Consistency**: Mathematical properties must be maintained across all supported expression types

### 9.2 Expression Structure Requirements  
All valid mathematical expressions must conform to these structural rules:

1. **Balanced Parentheses**: Every opening parenthesis must have a corresponding closing parenthesis
2. **Proper Nesting**: Parentheses must be properly nested without crossing boundaries  
3. **Operator Placement**: Binary operators (+, -, *, /) must appear between operands
4. **Unary Operator Placement**: Unary operators (+, -) may appear at expression start or after opening parentheses
5. **Operand Requirements**: Every binary operator must have both left and right operands
6. **Expression Completeness**: Expressions must not end with binary operators
7. **Number Format**: Numeric values must follow standard decimal notation with optional single decimal point

### 9.2.1 Enhanced Parentheses Validation Requirements
The system must perform thorough parentheses validation beyond basic balanced checking:

1. **Nested Depth Validation**: The system must handle arbitrarily deep parentheses nesting while validating structure
2. **Cross-Boundary Detection**: Parentheses that cross logical boundaries must be detected and rejected
3. **Orphaned Parentheses Detection**: Both orphaned opening and orphaned closing parentheses must be identified
4. **Context-Sensitive Validation**: Parentheses must be validated within the context of surrounding mathematical expressions
5. **Empty Parentheses Handling**: The system must properly handle or reject empty parentheses pairs

### 9.3 Input Validation Requirements
The system must validate all input according to these general rules:

1. **Character Set Validation**: Only digits (0-9), operators (+, -, *, /), parentheses, decimal points, and whitespace are permitted
2. **Number Format Validation**: Numeric values must be valid decimal numbers with at most one decimal point
3. **Operator Sequence Validation**: Invalid operator combinations must be rejected systematically  
4. **Structure Validation**: Malformed expressions must be identified and rejected consistently
5. **Empty Input Handling**: Any empty or whitespace-only input must be treated as an error
6. **Length Validation**: The system must handle expressions of reasonable length without arbitrary limits

### 9.3.1 Enhanced Input Validation Requirements
The system must perform comprehensive validation beyond basic requirements:

1. **Extended Invalid Character Detection**: The system must systematically reject all non-mathematical characters including special symbols (@, &, ^, %, #, etc.)
2. **Multiple Decimal Point Detection**: Numbers with more than one decimal point must be identified and rejected
3. **Comprehensive Operator Sequence Validation**: All mathematically invalid operator combinations must be detected and rejected systematically
4. **Structural Completeness Validation**: The system must verify that expressions form complete mathematical statements
5. **Whitespace-Only Input Handling**: Input containing only whitespace characters must be treated equivalent to empty input
6. **Enhanced Number Format Validation**: Malformed numbers (e.g., standalone decimal points, multiple decimals) must be properly identified

### 9.4 Mathematical Correctness Requirements
All mathematical operations must maintain mathematical correctness:

1. **Precedence Compliance**: Must follow standard mathematical operator precedence (PEMDAS/BODMAS)
2. **Left-to-Right Evaluation**: Equal precedence operators must evaluate left-to-right
3. **Parentheses Override**: Parentheses must override standard precedence rules
4. **Sign Resolution**: Multiple consecutive signs must resolve according to mathematical rules
5. **Precision Consistency**: All calculations must maintain consistent precision throughout
6. **Range Handling**: Must handle reasonable numeric ranges without overflow/underflow errors

### 9.5 Error Handling Requirements
Error handling must be comprehensive and consistent:

1. **Error Classification**: All errors must be classified into specific categories with appropriate messages
2. **Early Detection**: Input validation errors must be detected before computation begins
3. **Runtime Error Detection**: Mathematical errors (like division by zero) must be caught during computation
4. **Error Message Consistency**: Same error conditions must always produce identical error messages
5. **Error State Handling**: Error conditions must not leave the system in an inconsistent state
6. **Graceful Degradation**: Invalid parts of expressions must not prevent validation of other parts

### 9.6 Performance and Robustness Requirements
The system must meet these general performance and robustness criteria:

1. **Deterministic Behavior**: Identical inputs must always produce identical outputs
2. **Memory Efficiency**: Expression evaluation must not consume excessive memory
3. **Processing Efficiency**: Simple expressions must be processed quickly
4. **Input Size Handling**: Must handle expressions of varying complexity gracefully
5. **Edge Case Handling**: Must handle boundary conditions and edge cases consistently
6. **State Independence**: Each function call must be independent of previous calls

## 10. Specific Functional Requirements and Test Cases

### 10.1 Complex Expression Requirements
All details in this section relate to mandatory behavior for complex mathematical expressions:

1. The expression `"((2 + 3) * 4) - 5"` must return exactly 15.0
2. The expression `"10 + ((8 - 3) * 2)"` must return exactly 20.0  
3. The expression `"(5 + (3 * 2)) / 11"` must return exactly 1.0
4. The expression `"((20 - 5) / 3) + 2"` must return exactly 7.0
5. The expression `"(2 + (3 * (4 - 1)))"` must return exactly 11.0
6. The expression `"((10 + 5) * 2) - (8 / 4)"` must return exactly 28.0
7. The expression `"(((2 + 1) * 3) - 4) + 5"` must return exactly 10.0

### 10.2 Basic Operation Requirements  
All details in this section relate to fundamental arithmetic operation behavior:

1. Simple addition expressions like `"2 + 3"` must return exactly 5.0
2. Simple subtraction expressions like `"10 - 4"` must return exactly 6.0
3. Simple multiplication expressions like `"3 * 4"` must return exactly 12.0
4. Simple division expressions like `"15 / 3"` must return exactly 5.0
5. Single numeric values like `"42"` must return exactly 42.0
6. Negative single values like `"-5"` must return exactly -5.0
7. Decimal number expressions like `"2.5 + 3.7"` must return exactly 6.2

### 10.3 Operator Precedence Requirements
All details in this section relate to mandatory operator precedence behavior:

1. Mixed precedence expression `"2 + 3 * 4"` must return exactly 14.0 (multiplication first)
2. Mixed precedence expression `"10 - 6 / 2"` must return exactly 7.0 (division first)  
3. Same precedence expression `"8 / 2 * 3"` must return exactly 12.0 (left-to-right evaluation)
4. Complex precedence expression `"2 * 3 + 4 * 5 - 6 / 2"` must return exactly 23.0
5. Complex precedence expression `"2 + 3 * 4 - 5 / 5"` must return exactly 13.0

### 10.4 Valid Operator Combination Requirements
All details in this section relate to valid multi-sign operator sequences:

1. Double plus expression `"5 + +3"` must return exactly 8.0
2. Double minus expression `"5 - -3"` must return exactly 8.0
3. Plus-minus expression `"5 + -3"` must return exactly 2.0
4. Minus-plus expression `"5 - +3"` must return exactly 2.0
5. Multiple positive signs `"++5"` must return exactly 5.0
6. Multiple negative signs `"--5"` must return exactly 5.0
7. Mixed sign sequence `"+-5"` must return exactly -5.0
8. Mixed sign sequence `"-+5"` must return exactly -5.0

### 10.5 Whitespace Handling Requirements
All details in this section relate to mandatory whitespace tolerance:

1. Expressions with spaces around operators like `" 2 + 3 "` must return exactly 5.0
2. Expressions with multiple spaces like `"2    +    3"` must return exactly 5.0
3. Expressions with tabs like `"2\t+\t3"` must return exactly 5.0
4. Expressions with mixed whitespace like `" 2  + 3\t"` must return exactly 5.0
5. Complex expressions with spaces like `" ( 2 + 3 ) * 4 "` must return exactly 20.0
6. Expressions without spaces like `"2+3*4"` must return exactly 14.0

### 10.6 Precision and Rounding Requirements
All details in this section relate to mandatory precision handling:

1. Division resulting in repeating decimal like `"1 / 3"` must return exactly 0.333
2. Input with excessive precision like `"2.1234 * 2"` must handle rounding and return 4.247
3. Complex rounding case like `"10 / 3 + 1"` must return exactly 4.333
4. Exact results like `"2.5 + 1.5"` must return exactly 4.0
5. Large number rounding like `"1000.1234 + 2000.5678"` must return 3000.691

### 10.7 Mandatory Error Case Requirements
All details in this section relate to required error responses:

1. Empty string input `""` must return error `"no result. Empty string provided"`
2. Braces mismatch like `"((2 + 3)"` must return error `"no result. Input data is ill formed"`
3. Extra closing brace like `"(2 + 3))"` must return error `"no result. Input data is ill formed"`
4. Invalid characters like `"2 + a"` must return error `"no result. Input data is ill formed"`
5. Invalid operator combinations like `"2 // 3"` must return error `"no result. Input data is ill formed"`
6. Double asterisk like `"2 ** 3"` must return error `"no result. Input data is ill formed"`
7. Mixed operators like `"2 */ 3"` must return error `"no result. Input data is ill formed"`
8. Starting with multiplication like `"* 2 + 3"` must return error `"no result. Input data is ill formed"`
9. Ending with operator like `"2 +"` must return error `"no result. Input data is ill formed"`
10. Division by zero like `"5 / 0"` must return error `"division by zero"`
11. Complex division by zero like `"(2 + 3) / (4 - 4)"` must return error `"division by zero"`
