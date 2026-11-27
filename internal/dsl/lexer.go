package dsl

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxSourceBytes bounds a program.
const MaxSourceBytes = 1 << 20

var punctuation = map[string]Kind{
	"(": LParen, ")": RParen, "[": LBracket, "]": RBracket, "{": LBrace, "}": RBrace,
	",": Comma, ":": Colon, "=": Assign, "+": Plus, "-": Minus, "*": Star, "/": Slash, "%": Percent,
	"->": Arrow, "==": Eq, "!=": Ne, "<": Lt, "<=": Le, ">": Gt, ">=": Ge, "&&": And, "||": Or, "!": Not,
}

// units are the suffixes a duration may have, in milliseconds.
var units = map[string]int64{"ms": 1, "s": 1000, "m": 60_000, "h": 3_600_000}

// lex splits the source into tokens, ending with EOF.
//
// A newline ends a statement, so it is a token. Directly inside ( ) or [ ] it
// is plain space, which lets a long list span lines. Inside { } statements
// resume, so newlines count again. A stack of open brackets answers which
// applies, and the parser never has to think about it.
func lex(source string) ([]Token, error) {
	if len(source) > MaxSourceBytes {
		return nil, errorf(Pos{1, 1}, "the program is larger than %d bytes", MaxSourceBytes)
	}
	if !utf8.ValidString(source) {
		return nil, errorf(Pos{1, 1}, "the program is not valid UTF-8")
	}
	var tokens []Token
	runes := []rune(source)
	line, col := 1, 1
	var open []Kind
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
	emit := func(kind Kind, text string, pos Pos) {
		tokens = append(tokens, Token{Kind: kind, Text: text, Pos: pos})
	}

	for i < len(runes) {
		pos := Pos{line, col}
		r := next()
		switch {
		case r == '\n':
			if len(open) == 0 || open[len(open)-1] == LBrace {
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
			digits := string(runes[start:i])
			if !isLetter(peek()) {
				emit(Int, digits, pos)
				break
			}
			unitStart := i
			for isLetter(peek()) || isDigit(peek()) {
				next()
			}
			unit := string(runes[unitStart:i])
			if _, ok := units[unit]; !ok {
				return nil, errorf(pos, "unknown unit %q: use ms, s, m or h", unit)
			}
			tokens = append(tokens, Token{Kind: Duration, Text: digits, Unit: unit, Pos: pos})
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
			// Try two characters first, so "<=" is not read as "<" then "=".
			text := string(r) + string(peek())
			kind, ok := punctuation[text]
			if ok && peek() != 0 {
				next()
			} else {
				text = string(r)
				if kind, ok = punctuation[text]; !ok {
					return nil, errorf(pos, "unexpected character %q", r)
				}
			}
			switch kind {
			case LParen, LBracket, LBrace:
				open = append(open, kind)
			case RParen, RBracket, RBrace:
				if len(open) > 0 {
					open = open[:len(open)-1]
				}
			}
			emit(kind, text, pos)
		}
	}
	emit(EOF, "", Pos{line, col})
	return tokens, nil
}

func isDigit(r rune) bool  { return r >= '0' && r <= '9' }
func isLetter(r rune) bool { return r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') }
