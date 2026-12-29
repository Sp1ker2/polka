package engine

import (
	"cmp"
	"math"
	"slices"
	"strings"
)

// Typos finds words that look like a given one. All the words are sorted, so
// neighbours begin the same. The table of the edit distance is built letter by
// letter: for the common beginning it is ready, and when a beginning is already
// too far, all the words with it are skipped at once.
type Typos struct {
	ids     []uint32 // forms that are met in the books
	letters []byte   // one byte for a letter
	at      []uint32
	common  []uint8 // letters shared with the word before
	freq    func(uint32) uint32
}

const maxWord = 40

// code gives a letter its number: 1..32 for "а".."я", then the letters that stand apart in Unicode.
func code(r rune) byte {
	switch {
	case r >= 'а' && r <= 'я':
		return byte(r-'а') + 1
	case r == 'і':
		return 33
	case r == 'ї':
		return 34
	case r == 'є':
		return 35
	case r >= 'a' && r <= 'z':
		return byte(r-'a') + 40
	case r >= '0' && r <= '9':
		return byte(r-'0') + 70
	}
	return 90
}

func encode(s string) []byte {
	out := make([]byte, 0, len(s)/2)
	for _, r := range s {
		out = append(out, code(r))
	}
	return out
}

// similar are letters that people mix up by ear.
var similar = func() (t [128][128]bool) {
	for _, pair := range strings.Fields("ао еи иі їі єе яа ую оу ву бп вф гк гх хк дт дз зж жш зс сш щш чщ шч цс цт ьй йі йї") {
		p := encode(pair)
		t[p[0]][p[1]], t[p[1]][p[0]] = true, true
	}
	return
}()

// neighbours are keys that are next to each other.
var neighbours = func() (t [128][128]bool) {
	rows := []string{"йцукенгшщзхї", "фівапролджє", "ячсмитьбю"}
	for y, row := range rows {
		keys := encode(row)
		for x, k := range keys {
			near := []byte{}
			if x+1 < len(keys) {
				near = append(near, keys[x+1])
			}
			if y+1 < len(rows) {
				next := encode(rows[y+1])
				for _, d := range []int{x - 1, x} {
					if d >= 0 && d < len(next) {
						near = append(near, next[d])
					}
				}
			}
			for _, n := range near {
				t[k][n], t[n][k] = true, true
			}
		}
	}
	return
}()

func change(a, b byte) float32 {
	switch {
	case a == b:
		return 0
	case similar[a][b]:
		return 0.5
	case neighbours[a][b]:
		return 0.7
	}
	return 1
}

// lost is the price of a letter that is missing. A double letter is cheap.
func lost(word []byte, i int) float32 {
	if i > 0 && word[i] == word[i-1] {
		return 0.4
	}
	if word[i] == 29 { // "ь"
		return 0.5
	}
	return 0.9
}

func newTypos(w *Words, freq []uint32) *Typos {
	t := &Typos{freq: func(id uint32) uint32 { return freq[id] }}
	var before []byte
	for id := range freq {
		if freq[id] == 0 {
			continue
		}
		word := encode(w.Form(uint32(id)))
		if len(word) > maxWord {
			continue
		}
		n := 0
		for n < len(word) && n < len(before) && word[n] == before[n] {
			n++
		}
		t.ids = append(t.ids, uint32(id))
		t.at = append(t.at, uint32(len(t.letters)))
		t.common = append(t.common, uint8(n))
		t.letters = append(t.letters, word...)
		before = word
	}
	t.at = append(t.at, uint32(len(t.letters)))
	return t
}

// Guess is a word that could have been meant.
type Guess struct {
	Form uint32
	Cost float32
}

// allowed is how far from the word we look. Short words have too many
// neighbours to guess.
func allowed(length int) float32 {
	switch {
	case length < 4:
		return 0
	case length < 6:
		return 1
	case length < 9:
		return 1.6
	}
	return 2
}

// Near returns the nearest words, the best ones first.
func (t *Typos) Near(word string, limit float32, count int) []Guess {
	want := encode(word)
	n := len(want)
	if n == 0 || n > maxWord || limit <= 0 {
		return nil
	}
	var rows [maxWord + 1][maxWord + 1]float32
	for j := 1; j <= n; j++ {
		rows[0][j] = rows[0][j-1] + lost(want, j-1)
	}
	var out []Guess
	bad := math.MaxInt // from this depth on nothing can fit
	for w := range t.ids {
		same := int(t.common[w])
		if same >= bad {
			continue
		}
		bad = math.MaxInt
		have := t.letters[t.at[w]:t.at[w+1]]
		for i := same + 1; i <= len(have); i++ {
			row, up := &rows[i], &rows[i-1]
			row[0] = up[0] + lost(have, i-1)
			least := row[0]
			for j := 1; j <= n; j++ {
				best := min(up[j-1]+change(have[i-1], want[j-1]), up[j]+lost(have, i-1), row[j-1]+lost(want, j-1))
				if i > 1 && j > 1 && have[i-1] == want[j-2] && have[i-2] == want[j-1] {
					best = min(best, rows[i-2][j-2]+0.6)
				}
				row[j] = best
				least = min(least, best)
			}
			// Swapped letters look one row further back, that is why +0.6.
			if least > limit+0.6 {
				bad = i
				break
			}
		}
		if bad == math.MaxInt && rows[len(have)][n] <= limit {
			out = append(out, Guess{t.ids[w], rows[len(have)][n]})
		}
	}
	slices.SortFunc(out, func(a, b Guess) int {
		return cmp.Or(cmp.Compare(t.rank(a), t.rank(b)), cmp.Compare(a.Form, b.Form))
	})
	return out[:min(len(out), count)]
}

// rank: a frequent word may be a little further.
func (t *Typos) rank(g Guess) float64 {
	return float64(g.Cost) - 0.08*math.Log(float64(t.freq(g.Form)))
}
