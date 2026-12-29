// Quality measures the search. It takes random pieces of the books, spoils
// them like a person who remembers badly, and looks if the search finds the
// place they were taken from. Then the same without each part of the engine.
package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"polka/search/internal/engine"
)

type sample struct {
	book, chapter, paragraph int
	words                    []string
	across                   []string // words around the end of the paragraph
}

type spoil struct {
	name string
	do   func(*rand.Rand, *engine.Index, []string) []string
}

func forget(r *rand.Rand, _ *engine.Index, w []string) []string {
	out := slices.Clone(w)
	for range max(1, len(w)/4) {
		i := r.IntN(len(out))
		out = slices.Delete(out, i, i+1)
	}
	return out
}

// bend changes a third of the words to another form of the same word.
func bend(r *rand.Rand, x *engine.Index, w []string) []string {
	out := slices.Clone(w)
	for i := range out {
		if r.IntN(3) == 0 {
			if u, ok := x.Used(out[i]); ok {
				out[i] = u.Forms[r.IntN(len(u.Forms))].Text
			}
		}
	}
	return out
}

// slip makes a typing mistake in half of the long words.
func slip(r *rand.Rand, _ *engine.Index, w []string) []string {
	out := slices.Clone(w)
	alphabet := []rune("абвгдеєжзиіїйклмнопрстуфхцчшщьюя")
	for n, word := range out {
		l := []rune(word)
		if len(l) < 5 || r.IntN(2) == 0 {
			continue
		}
		i := r.IntN(len(l) - 1)
		switch r.IntN(4) {
		case 0:
			l[i] = alphabet[r.IntN(len(alphabet))]
		case 1:
			l = slices.Delete(l, i, i+1)
		case 2:
			l = slices.Insert(l, i, alphabet[r.IntN(len(alphabet))])
		default:
			l[i], l[i+1] = l[i+1], l[i]
		}
		out[n] = string(l)
	}
	return out
}

func main() {
	dir := flag.String("books", "/data", "folder with the books")
	n := flag.Int("n", 400, "pieces for every kind of mistakes")
	flag.Parse()
	x, err := engine.Open(*dir)
	if err != nil {
		log.Fatal(err)
	}
	r := rand.New(rand.NewPCG(11, 7))
	var samples []sample
	for len(samples) < *n {
		b := r.IntN(len(x.Books))
		c := r.IntN(len(x.Books[b].Chapters))
		all := x.Books[b].Chapters[c].Paragraphs
		if len(all) == 0 {
			continue
		}
		p := r.IntN(len(all))
		tokens := engine.Tokens(all[p])
		size := 5 + r.IntN(4)
		if len(tokens) < size+2 {
			continue
		}
		from := r.IntN(len(tokens) - size)
		s := sample{b, c, p, nil, nil}
		for _, t := range tokens[from : from+size] {
			s.words = append(s.words, t.Word)
		}
		if p+1 < len(all) {
			if after := engine.Tokens(all[p+1]); len(after) >= 4 {
				for _, t := range append(tokens[len(tokens)-4:], after[:4]...) {
					s.across = append(s.across, t.Word)
				}
			}
		}
		samples = append(samples, s)
	}
	spoils := []spoil{
		{"слово в слово", func(_ *rand.Rand, _ *engine.Index, w []string) []string { return w }},
		{"забуті слова", forget},
		{"інші форми", bend},
		{"помилки", slip},
		{"усе разом", func(r *rand.Rand, x *engine.Index, w []string) []string {
			return slip(r, x, bend(r, x, forget(r, x, w)))
		}},
	}
	modes := []struct {
		name string
		mode engine.Mode
	}{
		{"увесь пошук", engine.Mode{}},
		{"без форм слів", engine.Mode{NoForms: true}},
		{"без помилок", engine.Mode{NoTypos: true}},
		{"без порядку слів", engine.Mode{NoOrder: true}},
	}
	fmt.Printf("Потрібне місце перше / у першій десятці, %% із %d\n\n| Що пам’ятає людина |", *n)
	for _, m := range modes {
		fmt.Printf(" %s |", m.name)
	}
	fmt.Print("\n|---|" + strings.Repeat("---|", len(modes)) + "\n")
	var times []time.Duration
	good := true
	for si, s := range spoils {
		fmt.Printf("| %s |", s.name)
		queries := make([]string, len(samples))
		for i, one := range samples {
			queries[i] = strings.Join(s.do(rand.New(rand.NewPCG(uint64(i), uint64(si))), x, one.words), " ")
		}
		for mi, m := range modes {
			first, ten := make([]bool, len(samples)), make([]bool, len(samples))
			took := make([]time.Duration, len(samples))
			var all sync.WaitGroup
			next := make(chan int)
			for range max(1, runtime.GOMAXPROCS(0)/2) {
				all.Go(func() {
					for i := range next {
						start := time.Now()
						a := x.Search(engine.Query{Text: queries[i], Limit: 10, Mode: m.mode})
						took[i] = time.Since(start)
						want := x.Books[samples[i].book].Chapters[samples[i].chapter].Paragraphs[samples[i].paragraph]
						for place, f := range a.Results {
							// The same words can be printed twice, both places are right.
							if x.Books[f.Book].Chapters[f.Chapter].Paragraphs[f.Paragraph] == want {
								first[i], ten[i] = place == 0, true
								break
							}
						}
					}
				})
			}
			for i := range samples {
				next <- i
			}
			close(next)
			all.Wait()
			count := func(b []bool) (n int) {
				for _, v := range b {
					if v {
						n++
					}
				}
				return n * 100 / len(b)
			}
			fmt.Printf(" %d / %d |", count(first), count(ten))
			if mi == 0 {
				times = append(times, took...)
				good = good && count(ten) >= []int{97, 90, 90, 85, 60}[si]
			}
		}
		fmt.Println()
	}
	for _, quotes := range []string{"", `"`} {
		all, right := 0, 0
		for _, s := range samples {
			if s.across == nil {
				continue
			}
			all++
			start := time.Now()
			a := x.Search(engine.Query{Text: quotes + strings.Join(s.across, " ") + quotes, Limit: 10})
			times = append(times, time.Since(start))
			paragraphs := x.Books[s.book].Chapters[s.chapter].Paragraphs
			if slices.ContainsFunc(a.Results, func(r engine.Result) bool {
				found := x.Books[r.Book].Chapters[r.Chapter].Paragraphs
				return r.Across && found[r.Paragraph] == paragraphs[s.paragraph] && found[r.Paragraph+1] == paragraphs[s.paragraph+1]
			}) {
				right++
			}
		}
		name := map[bool]string{true: "без лапок", false: "у лапках"}[quotes == ""]
		fmt.Printf("\nФраза на стику двох абзаців, %s: %d із %d у першій десятці", name, right, all)
		good = good && right*100 >= all*95
	}
	fmt.Println()
	slices.Sort(times)
	at := func(q float64) time.Duration {
		return times[int(q*float64(len(times)-1))].Round(100 * time.Microsecond)
	}
	fmt.Printf("\nЧас відповіді: зазвичай %v, у найгіршому 1%% випадків %v\n", at(.5), at(.99))
	if !good {
		fmt.Println("CHECK FAILED")
		os.Exit(1)
	}
	fmt.Println("CHECK PASSED")
}
