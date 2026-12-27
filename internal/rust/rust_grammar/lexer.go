package rust_grammar

import (
	"io"
	"unicode"
	"unicode/utf8"

	"github.com/alecthomas/participle/v2/lexer"
)

const (
	tokEOF lexer.TokenType = lexer.EOF
	tokALL lexer.TokenType = iota + 1
	tokPathSep
	tokPunct
	tokString
	tokIdent
	tokANY
)

type rustLexerDef struct{}

func (rustLexerDef) Symbols() map[string]lexer.TokenType {
	return map[string]lexer.TokenType{
		"EOF":     tokEOF,
		"ALL":     tokALL,
		"PathSep": tokPathSep,
		"Punct":   tokPunct,
		"String":  tokString,
		"Ident":   tokIdent,
		"ANY":     tokANY,
	}
}

func (rustLexerDef) Lex(filename string, r io.Reader) (lexer.Lexer, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return newRustLexer(filename, data), nil
}

func (rustLexerDef) LexBytes(filename string, b []byte) (lexer.Lexer, error) {
	return newRustLexer(filename, b), nil
}

type rustLexer struct {
	src      []byte
	pos      int
	line     int
	col      int
	filename string
}

func newRustLexer(filename string, src []byte) *rustLexer {
	return &rustLexer{
		src:      src,
		line:     1,
		col:      1,
		filename: filename,
	}
}

func (l *rustLexer) currentPos() lexer.Position {
	return lexer.Position{
		Filename: l.filename,
		Offset:   l.pos,
		Line:     l.line,
		Column:   l.col,
	}
}

func (l *rustLexer) advance(n int) {
	for i := 0; i < n && l.pos < len(l.src); i++ {
		if l.src[l.pos] == '\n' {
			l.line++
			l.col = 1
		} else {
			l.col++
		}
		l.pos++
	}
}

func isASCIIWhitespace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '\f' || ch == '\v'
}

func (l *rustLexer) skipNestedBlockComment() {
	l.advance(2)
	depth := 1
	for l.pos < len(l.src) && depth > 0 {
		if l.pos+1 < len(l.src) && l.src[l.pos] == '/' && l.src[l.pos+1] == '*' {
			depth++
			l.advance(2)
		} else if l.pos+1 < len(l.src) && l.src[l.pos] == '*' && l.src[l.pos+1] == '/' {
			depth--
			l.advance(2)
		} else {
			l.advance(1)
		}
	}
}

func (l *rustLexer) skipWhitespaceAndComments() {
	for l.pos < len(l.src) {
		ch := l.src[l.pos]
		if isASCIIWhitespace(ch) {
			l.advance(1)
			continue
		}
		if ch != '/' || l.pos+1 >= len(l.src) {
			break
		}
		switch l.src[l.pos+1] {
		case '/':
			l.advance(2)
			for l.pos < len(l.src) && l.src[l.pos] != '\n' {
				l.advance(1)
			}
		case '*':
			l.skipNestedBlockComment()
		default:
			return
		}
	}
}

func isIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentContinue(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func (l *rustLexer) scanQuotedString(startOffset int, startPos lexer.Position) lexer.Token {
	l.advance(1)
	for l.pos < len(l.src) {
		if l.src[l.pos] == '\\' && l.pos+1 < len(l.src) {
			l.advance(2)
			continue
		}
		if l.src[l.pos] == '"' {
			l.advance(1)
			break
		}
		l.advance(1)
	}
	return lexer.Token{Type: tokString, Value: string(l.src[startOffset:l.pos]), Pos: startPos}
}

func (l *rustLexer) tryScanRawString(prefixLen int, startOffset int, startPos lexer.Position) (lexer.Token, bool) {
	i := l.pos + prefixLen
	if i >= len(l.src) || l.src[i] != 'r' {
		return lexer.Token{}, false
	}
	i++
	hashes := 0
	for i < len(l.src) && l.src[i] == '#' {
		hashes++
		i++
	}
	if i >= len(l.src) || l.src[i] != '"' {
		return lexer.Token{}, false
	}
	l.advance((i - l.pos) + 1)
	for l.pos < len(l.src) {
		if l.src[l.pos] == '"' {
			l.advance(1)
			matched := 0
			for matched < hashes && l.pos+matched < len(l.src) && l.src[l.pos+matched] == '#' {
				matched++
			}
			if matched == hashes {
				l.advance(hashes)
				break
			}
			continue
		}
		l.advance(1)
	}
	return lexer.Token{Type: tokString, Value: string(l.src[startOffset:l.pos]), Pos: startPos}, true
}

func scanEscapeEnd(src []byte, i int) int {
	if i >= len(src) {
		return -1
	}
	switch src[i] {
	case 'n', 'r', 't', '\\', '0', '\'', '"':
		return i + 1
	case 'x':
		if i+2 >= len(src) {
			return -1
		}
		return i + 3
	case 'u':
		if i+1 >= len(src) || src[i+1] != '{' {
			return -1
		}
		j := i + 2
		for j < len(src) && src[j] != '}' && src[j] != '\n' {
			j++
		}
		if j >= len(src) || src[j] != '}' {
			return -1
		}
		return j + 1
	default:
		return -1
	}
}

func charLiteralLen(src []byte, idx int) int {
	if idx+2 >= len(src) || src[idx] != '\'' {
		return 0
	}
	i := idx + 1
	if src[i] == '\'' || src[i] == '\n' || src[i] == '\r' {
		return 0
	}
	if src[i] == '\\' {
		i = scanEscapeEnd(src, i+1)
		if i < 0 {
			return 0
		}
	} else {
		_, size := utf8.DecodeRune(src[i:])
		i += size
	}
	if i < len(src) && src[i] == '\'' {
		return (i + 1) - idx
	}
	return 0
}

func (l *rustLexer) scanIdentRest() {
	for l.pos < len(l.src) {
		nr, nsize := utf8.DecodeRune(l.src[l.pos:])
		if !isIdentContinue(nr) {
			break
		}
		l.advance(nsize)
	}
}

func (l *rustLexer) tryScanPrefixedLiteral(ch byte, start int, pos lexer.Position) (lexer.Token, bool) {
	if ch == 'r' {
		if tok, ok := l.tryScanRawString(0, start, pos); ok {
			return tok, true
		}
		if l.pos+2 < len(l.src) && l.src[l.pos+1] == '#' {
			r, size := utf8.DecodeRune(l.src[l.pos+2:])
			if isIdentStart(r) {
				l.advance(2 + size)
				l.scanIdentRest()
				return lexer.Token{Type: tokIdent, Value: string(l.src[start:l.pos]), Pos: pos}, true
			}
		}
		return lexer.Token{}, false
	}
	if (ch != 'b' && ch != 'c') || l.pos+1 >= len(l.src) {
		return lexer.Token{}, false
	}
	switch l.src[l.pos+1] {
	case '"':
		l.advance(1)
		return l.scanQuotedString(start, pos), true
	case 'r':
		return l.tryScanRawString(1, start, pos)
	case '\'':
		if ch == 'b' {
			if n := charLiteralLen(l.src, l.pos+1); n > 0 {
				l.advance(1 + n)
				return lexer.Token{Type: tokString, Value: string(l.src[start:l.pos]), Pos: pos}, true
			}
		}
	}
	return lexer.Token{}, false
}

func (l *rustLexer) Next() (lexer.Token, error) {
	l.skipWhitespaceAndComments()
	pos := l.currentPos()
	if l.pos >= len(l.src) {
		return lexer.EOFToken(pos), nil
	}

	start := l.pos
	ch := l.src[l.pos]

	switch ch {
	case '*':
		l.advance(1)
		return lexer.Token{Type: tokALL, Value: "*", Pos: pos}, nil
	case ':':
		if l.pos+1 < len(l.src) && l.src[l.pos+1] == ':' {
			l.advance(2)
			return lexer.Token{Type: tokPathSep, Value: "::", Pos: pos}, nil
		}
		l.advance(1)
		return lexer.Token{Type: tokANY, Value: ":", Pos: pos}, nil
	case ',', '{', '}', '(', ')', ';', '#', '[', ']', '=':
		l.advance(1)
		return lexer.Token{Type: tokPunct, Value: string(ch), Pos: pos}, nil
	case '"':
		return l.scanQuotedString(start, pos), nil
	case '\'':
		if n := charLiteralLen(l.src, l.pos); n > 0 {
			l.advance(n)
			return lexer.Token{Type: tokString, Value: string(l.src[start:l.pos]), Pos: pos}, nil
		}
		l.advance(1)
		return lexer.Token{Type: tokANY, Value: "'", Pos: pos}, nil
	}

	if tok, ok := l.tryScanPrefixedLiteral(ch, start, pos); ok {
		return tok, nil
	}

	r, size := utf8.DecodeRune(l.src[l.pos:])
	if isIdentStart(r) {
		l.advance(size)
		l.scanIdentRest()
		return lexer.Token{Type: tokIdent, Value: string(l.src[start:l.pos]), Pos: pos}, nil
	}

	l.advance(size)
	return lexer.Token{Type: tokANY, Value: string(l.src[start:l.pos]), Pos: pos}, nil
}
