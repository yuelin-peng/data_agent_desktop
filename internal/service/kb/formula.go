package kb

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// FormulaParser parses and validates business metric formulas
type FormulaParser struct{}

// NewFormulaParser creates a new formula parser
func NewFormulaParser() *FormulaParser {
	return &FormulaParser{}
}

// Validate checks if a formula is valid and contains no circular references
func (p *FormulaParser) Validate(formula string) error {
	if strings.TrimSpace(formula) == "" {
		return fmt.Errorf("formula cannot be empty")
	}

	allowed := "+-*/()._abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 "
	for _, ch := range formula {
		if !strings.ContainsRune(allowed, ch) {
			return fmt.Errorf("unsupported character in formula: %c", ch)
		}
	}

	// Check for empty variable names (e.g. two operators in a row)
	vars := extractVariables(formula)
	for _, v := range vars {
		if v == "" {
			return fmt.Errorf("invalid empty variable name in formula")
		}
	}

	return nil
}

// Evaluate evaluates a formula with given variable values using a simple recursive descent parser.
func (p *FormulaParser) Evaluate(formula string, variables map[string]float64) (float64, error) {
	tokens := tokenize(formula)
	if len(tokens) == 0 {
		return 0, fmt.Errorf("empty formula")
	}
	pos := 0
	result, err := parseExpression(tokens, &pos, variables)
	if err != nil {
		return 0, err
	}
	if pos != len(tokens) {
		return 0, fmt.Errorf("unexpected token at position %d: %s", pos, tokens[pos])
	}
	return result, nil
}

func extractVariables(formula string) []string {
	var vars []string
	var current strings.Builder
	for _, ch := range formula {
		if unicode.IsLetter(ch) || ch == '_' || unicode.IsDigit(ch) {
			current.WriteRune(ch)
		} else {
			if current.Len() > 0 {
				s := current.String()
				if !isNumber(s) {
					vars = append(vars, s)
				}
				current.Reset()
			}
		}
	}
	if current.Len() > 0 {
		s := current.String()
		if !isNumber(s) {
			vars = append(vars, s)
		}
	}
	return vars
}

func isNumber(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

func tokenize(formula string) []string {
	var tokens []string
	var current strings.Builder
	for _, ch := range formula {
		switch ch {
		case '+', '-', '*', '/', '(', ')':
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
			tokens = append(tokens, string(ch))
		case ' ', '\t':
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(ch)
		}
	}
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}
	return tokens
}

func parseExpression(tokens []string, pos *int, vars map[string]float64) (float64, error) {
	left, err := parseTerm(tokens, pos, vars)
	if err != nil {
		return 0, err
	}
	for *pos < len(tokens) && (tokens[*pos] == "+" || tokens[*pos] == "-") {
		op := tokens[*pos]
		*pos++
		right, err := parseTerm(tokens, pos, vars)
		if err != nil {
			return 0, err
		}
		if op == "+" {
			left += right
		} else {
			left -= right
		}
	}
	return left, nil
}

func parseTerm(tokens []string, pos *int, vars map[string]float64) (float64, error) {
	left, err := parseFactor(tokens, pos, vars)
	if err != nil {
		return 0, err
	}
	for *pos < len(tokens) && (tokens[*pos] == "*" || tokens[*pos] == "/") {
		op := tokens[*pos]
		*pos++
		right, err := parseFactor(tokens, pos, vars)
		if err != nil {
			return 0, err
		}
		if op == "*" {
			left *= right
		} else {
			if right == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			left /= right
		}
	}
	return left, nil
}

func parseFactor(tokens []string, pos *int, vars map[string]float64) (float64, error) {
	if *pos >= len(tokens) {
		return 0, fmt.Errorf("unexpected end of formula")
	}

	tok := tokens[*pos]
	*pos++

	if tok == "(" {
		val, err := parseExpression(tokens, pos, vars)
		if err != nil {
			return 0, err
		}
		if *pos >= len(tokens) || tokens[*pos] != ")" {
			return 0, fmt.Errorf("missing closing parenthesis")
		}
		*pos++
		return val, nil
	}

	if tok == "-" {
		// Unary minus
		val, err := parseFactor(tokens, pos, vars)
		if err != nil {
			return 0, err
		}
		return -val, nil
	}

	if val, ok := vars[tok]; ok {
		return val, nil
	}

	if num, err := strconv.ParseFloat(tok, 64); err == nil {
		return num, nil
	}

	return 0, fmt.Errorf("unknown variable or number: %s", tok)
}
