// Package engine is a search engine for Russian books that forgives mistakes.
package engine

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Token is a word of a text: its bytes and its plain form.
type Token struct {
	Start, End int
	Word       string // small letters, "е" instead of "ё", no accents
}

const accent = '\u0301'

// Tokens splits a text into words. "Из-за" is two words.
func Tokens(s string) []Token {
	var out []Token
	var word strings.Builder
	start := -1
	flush := func(end int) {
		if start >= 0 && word.Len() > 0 {
			out = append(out, Token{start, end, word.String()})
		}
		word.Reset()
		start = -1
	}
	for i, r := range s {
		switch {
		case r == accent && start >= 0:
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if start < 0 {
				start = i
			}
			r = unicode.ToLower(r)
			if r == 'ё' {
				r = 'е'
			}
			word.WriteRune(r)
		default:
			flush(i)
		}
	}
	flush(len(s))
	return out
}

const (
	latinKeys   = "qwertyuiop[]asdfghjkl;'zxcvbnm,.`"
	russianKeys = "йцукенгшщзхъфывапролджэячсмитьбюё"
)

var layout = func() map[rune]rune {
	m := map[rune]rune{'{': 'х', '}': 'ъ', ':': 'ж', '<': 'б', '>': 'ю', '~': 'ё'}
	keys := []rune(russianKeys)
	for i, r := range latinKeys { // one byte each
		m[r] = keys[i]
	}
	return m
}()

// otherLayout reads a text typed with the English keyboard on: "vjhjp" → "мороз".
func otherLayout(s string) (string, bool) {
	latin := false
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.Is(unicode.Cyrillic, r) {
			return s, false
		}
		latin = latin || r >= 'a' && r <= 'z'
		if other, ok := layout[r]; ok {
			r = other
		}
		b.WriteRune(r)
	}
	return b.String(), latin
}

func letters(s string) int { return utf8.RuneCountInString(s) }
