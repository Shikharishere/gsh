package main

import (
	"errors"
	"os"
	"strings"
	"unicode"
)

func ParseInput(input string, aliases map[string]string) ([]string, error) {
	tokens, err := tokenize(input)
	if err != nil || len(tokens) == 0 {
		return tokens, err
	}

	// Expand alias if the command matches one in config
	if expansion, ok := aliases[tokens[0]]; ok {
		aliasTokens, err := tokenize(expansion)
		if err != nil {
			return nil, err
		}
		tokens = append(aliasTokens, tokens[1:]...)
	}

	return tokens, nil
}

func tokenize(input string) ([]string, error) {
	var tokens []string
	var cur strings.Builder

	runes := []rune(input)
	inSingle := false
	inDouble := false
	hasToken := false

	for i := 0; i < len(runes); i++ {
		ch := runes[i]

		if inSingle {
			if ch == '\'' {
				inSingle = false
			} else {
				cur.WriteRune(ch)
			}
			continue
		}

		if inDouble {
			switch ch {
			case '"':
				inDouble = false
			case '\\':
				if i+1 < len(runes) {
					next := runes[i+1]
					if next == '"' || next == '\\' || next == '$' {
						cur.WriteRune(next)
						i++
						continue
					}
				}
				cur.WriteRune(ch)
			case '$':
				val, nextIdx := expandEnvVar(runes, i)
				cur.WriteString(val)
				i = nextIdx
			default:
				cur.WriteRune(ch)
			}
			continue
		}

		// Normal (unquoted) mode
		switch {
		case unicode.IsSpace(ch):
			if hasToken {
				tokens = append(tokens, cur.String())
				cur.Reset()
				hasToken = false
			}
		case ch == '\'':
			inSingle = true
			hasToken = true
		case ch == '"':
			inDouble = true
			hasToken = true
		case ch == '\\':
			hasToken = true
			if i+1 < len(runes) {
				i++
				cur.WriteRune(runes[i])
			} else {
				return nil, errors.New("trailing backslash")
			}
		case ch == '$':
			hasToken = true
			val, nextIdx := expandEnvVar(runes, i)
			cur.WriteString(val)
			i = nextIdx
		case ch == '~' && !hasToken && (i+1 == len(runes) || runes[i+1] == '/'):
			hasToken = true
			if home, err := os.UserHomeDir(); err == nil {
				cur.WriteString(home)
			} else {
				cur.WriteRune(ch)
			}
		default:
			hasToken = true
			cur.WriteRune(ch)
		}
	}

	if inSingle || inDouble {
		return nil, errors.New("unclosed quote")
	}

	if hasToken {
		tokens = append(tokens, cur.String())
	}

	return tokens, nil
}

// expandEnvVar reads $VAR or ${VAR} starting at runes[start] == '$'.
// Returns the expanded value and the last index consumed.
func expandEnvVar(runes []rune, start int) (string, int) {
	if start+1 >= len(runes) {
		return "$", start
	}

	// Handle ${VAR}
	if runes[start+1] == '{' {
		end := start + 2
		for end < len(runes) && runes[end] != '}' {
			end++
		}
		if end < len(runes) && runes[end] == '}' {
			name := string(runes[start+2 : end])
			return os.Getenv(name), end
		}
		return "$", start
	}

	// Handle $VAR
	end := start + 1
	for end < len(runes) && (unicode.IsLetter(runes[end]) || unicode.IsDigit(runes[end]) || runes[end] == '_') {
		end++
	}
	if end == start+1 {
		return "$", start
	}

	name := string(runes[start+1 : end])
	return os.Getenv(name), end - 1
}