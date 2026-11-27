package dsl

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxSourceBytes bounds a program.
const MaxSourceBytes = 1 << 20

var punctuation = map[rune]Kind{
	'(': LParen, ')': RParen, '[': LBracket, ']': RBracket, ',': Comma, '=': Assign,
	'+': Plus, '-': Minus, '*': Star, '/': Slash,
}

// lex splits the source into tokens, ending with EOF.
//
// A newline ends a statement, so it is a token. Inside ( ) or [ ] it is plain
// space, which lets a long list span lines. The lexer tracks that depth, and
// the parser never has to think about it.
func lex(source string) ([]Token, error) {
	if len(source) > MaxSourceBytes {
		return nil, errorf(Pos{1, 1}, "the program is larger than %d bytes", MaxSourceBytes)
	}
	if !utf8.ValidString(source) {
		return nil, errorf(Pos{1, 1}, "the program is not valid UTF-8")
	}
	var tokens []Token
	runes := []rune(source)
	line, col, depth := 1, 1, 0
	i := 0
	peek := func() rune {
		if i < len(runes) {
			return runes[i]
		}
		return 0
	}
	next := func() rune {
		r := runes[i]
		i++
		if r == '\n' {
			line, col = line+1, 1
		} else {
			col++
		}
		return r
	}
	emit := func(kind Kind, text string, pos Pos) { tokens = append(tokens, Token{kind, text, pos}) }

	for i < len(runes) {
		pos := Pos{line, col}
		r := next()
		switch {
		case r == '\n':
			if depth == 0 {
				emit(Newline, "", pos)
			}
		case unicode.IsSpace(r):
		case r == '#': // a comment runs to the end of the line
			for i < len(runes) && peek() != '\n' {
				next()
			}
		case r == '"':
			var b strings.Builder
			for {
				if i >= len(runes) || peek() == '\n' {
					return nil, errorf(pos, "this string is never closed")
				}
				c := next()
				if c == '"' {
					break
				}
				if c == '\\' {
					if i >= len(runes) {
						return nil, errorf(pos, "this string is never closed")
					}
					switch e := next(); e {
					case '"', '\\':
						c = e
					case 'n':
						c = '\n'
					case 't':
						c = '\t'
					default:
						return nil, errorf(pos, "unknown escape \\%c", e)
					}
				}
				b.WriteRune(c)
			}
			emit(String, b.String(), pos)
		case isDigit(r):
			start := i - 1
			for isDigit(peek()) {
				next()
			}
			if isLetter(peek()) {
				return nil, errorf(pos, "a number cannot be followed directly by letters")
			}
			emit(Int, string(runes[start:i]), pos)
		case isLetter(r):
			start := i - 1
			for isLetter(peek()) || isDigit(peek()) {
				next()
			}
			word := string(runes[start:i])
			if kind, ok := keywords[word]; ok {
				emit(kind, word, pos)
			} else {
				emit(Ident, word, pos)
			}
		default:
			kind, ok := punctuation[r]
			if !ok {
				return nil, errorf(pos, "unexpected character %q", r)
			}
			switch kind {
			case LParen, LBracket:
				depth++
			case RParen, RBracket:
				depth = max(0, depth-1)
			}
			emit(kind, string(r), pos)
		}
	}
	emit(EOF, "", Pos{line, col})
	return tokens, nil
}

func isDigit(r rune) bool  { return r >= '0' && r <= '9' }
func isLetter(r rune) bool { return r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') }
