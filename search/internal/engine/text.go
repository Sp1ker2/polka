// Package engine is a search engine for Ukrainian books that forgives mistakes.
package engine

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Token is a word of a text: its bytes and its plain form.
type Token struct {
	Start, End int
	Word       string // small letters, "г" instead of "ґ", no accents and apostrophes
}

const accent = '\u0301'

// Everybody types the apostrophe in his own way, or not at all: "п'ять", "п’ять", "пять".
func apostrophe(r rune) bool { return strings.ContainsRune("'’ʼ‘`", r) }

// Tokens splits a text into words. "Будь-який" is two words.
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
		case apostrophe(r) && start >= 0 && letterAt(s[i+utf8.RuneLen(r):]):
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if start < 0 {
				start = i
			}
			r = unicode.ToLower(r)
			if r == 'ґ' {
				r = 'г'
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
	latinKeys     = "qwertyuiop[]asdfghjkl;'zxcvbnm,.`"
	ukrainianKeys = "йцукенгшщзхїфівапролджєячсмитьбю'"
)

var layout = func() map[rune]rune {
	m := map[rune]rune{'{': 'х', '}': 'ї', ':': 'ж', '<': 'б', '>': 'ю', '~': '\''}
	keys := []rune(ukrainianKeys)
	for i, r := range latinKeys { // one byte each
		m[r] = keys[i]
	}
	return m
}()

// otherLayout reads a text typed with the English keyboard on: "ghbdsn" → "привіт".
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

func letterAt(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsLetter(r)
}

func letters(s string) int { return utf8.RuneCountInString(s) }
