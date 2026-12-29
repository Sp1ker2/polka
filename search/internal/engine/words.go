package engine

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Words is a dictionary: every form of a word knows its base words. "Стали"
// has two: "стать" and "сталь". Forms are sorted and lie in one string, so a
// million of them takes tens of megabytes, not hundreds.
type Words struct {
	blob   string
	at     []uint32 // where a form starts, one more at the end
	lemmas []uint32 // base words of all the forms, one after another
	from   []uint32 // where the base words of a form start
	names  []string // base words
}

func (w *Words) Len() int              { return len(w.at) - 1 }
func (w *Words) Form(id uint32) string { return w.blob[w.at[id]:w.at[id+1]] }
func (w *Words) Lemmas(id uint32) []uint32 {
	return w.lemmas[w.from[id]:w.from[id+1]]
}

func (w *Words) Find(form string) (uint32, bool) {
	i := sort.Search(w.Len(), func(i int) bool { return w.Form(uint32(i)) >= form })
	return uint32(i), i < w.Len() && w.Form(uint32(i)) == form
}

// entry is one line of the dictionary file.
type entry struct {
	form   string
	lemmas []uint32
}

// ReadWords reads the file made by books/words.py: the base words on the first
// line, then "form 12 34" sorted by form. Words of the books that are not
// there are added with themselves as the base word.
func ReadWords(r io.Reader, more []string) (*Words, error) {
	in := bufio.NewReaderSize(r, 1<<20)
	line, err := in.ReadString('\n')
	if err != nil && err != io.EOF {
		return nil, err
	}
	w := &Words{names: strings.Fields(line)}
	var entries []entry
	known := make(map[string]bool, len(more))
	for _, m := range more {
		known[m] = false
	}
	for {
		line, err := in.ReadString('\n')
		if fields := strings.Fields(line); len(fields) > 0 {
			e := entry{form: fields[0]}
			for _, f := range fields[1:] {
				n, err := strconv.ParseUint(f, 10, 32)
				if err != nil || n >= uint64(len(w.names)) {
					return nil, fmt.Errorf("dictionary: bad line %q", line)
				}
				e.lemmas = append(e.lemmas, uint32(n))
			}
			entries = append(entries, e)
			if _, ok := known[e.form]; ok {
				known[e.form] = true
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(more) // the same books always give the same index
	for _, form := range more {
		if !known[form] {
			known[form] = true
			entries = append(entries, entry{form, []uint32{uint32(len(w.names))}})
			w.names = append(w.names, form)
		}
	}
	slices.SortFunc(entries, func(a, b entry) int { return strings.Compare(a.form, b.form) })
	var blob strings.Builder
	for _, e := range entries {
		w.at = append(w.at, uint32(blob.Len()))
		w.from = append(w.from, uint32(len(w.lemmas)))
		blob.WriteString(e.form)
		w.lemmas = append(w.lemmas, e.lemmas...)
	}
	w.at = append(w.at, uint32(blob.Len()))
	w.from = append(w.from, uint32(len(w.lemmas)))
	w.blob = blob.String()
	return w, nil
}
