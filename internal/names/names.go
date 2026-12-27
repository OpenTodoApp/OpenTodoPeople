// Package names finds the people someone knows in what they write: by their whole name, a nickname, or a first name when
// only one of them has it.
package names

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Person is someone to look for.
type Person struct {
	ID     int64
	Name   string
	Given  string
	Family string
	// Nicknames are the other names, as the person wrote them, separated by commas.
	Nicknames string
}

// Match is someone found in a text, from one byte to another. Others are the people the same word may mean.
type Match struct {
	ID         int64
	Start, End int
	Others     []int64
}

// Fold is a word as it is compared: without case, accents and marks.
func Fold(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, s)
	if err != nil {
		out = s
	}
	return strings.Map(func(r rune) rune {
		if r == '’' {
			return '\''
		}
		return unicode.ToLower(r)
	}, out)
}

// Known finds people in texts. It is safe for several goroutines.
type Known struct {
	byFirst map[string][]phrase
}

type phrase struct {
	words []string
	ids   []int64
	// loose says that it is one word, which must be written as a name: with a capital.
	loose bool
}

// New prepares to look for everyone. When a name is of several people, they are in the order given.
func New(people []Person) *Known {
	all := map[string]*phrase{}
	add := func(id int64, s string) {
		words := strings.Fields(Fold(strings.NewReplacer(",", " ", "(", " ", ")", " ").Replace(s)))
		if len(words) == 0 || len(words) == 1 && len([]rune(words[0])) < 2 {
			return
		}
		key := strings.Join(words, " ")
		p := all[key]
		if p == nil {
			p = &phrase{words: words, loose: len(words) == 1}
			all[key] = p
		}
		if !slices.Contains(p.ids, id) {
			p.ids = append(p.ids, id)
		}
	}
	for _, p := range people {
		add(p.ID, p.Name)
		if p.Given != "" && p.Family != "" {
			add(p.ID, p.Given+" "+p.Family)
			add(p.ID, p.Family+" "+p.Given)
		}
		for n := range strings.SplitSeq(p.Nicknames, ",") {
			add(p.ID, n)
		}
		if p.Given != "" {
			add(p.ID, p.Given)
		} else if first, _, more := strings.Cut(strings.TrimSpace(p.Name), " "); more {
			add(p.ID, first)
		}
	}
	k := &Known{byFirst: map[string][]phrase{}}
	for _, p := range all {
		k.byFirst[p.words[0]] = append(k.byFirst[p.words[0]], *p)
	}
	for _, list := range k.byFirst {
		slices.SortFunc(list, func(a, b phrase) int { return cmp.Compare(len(b.words), len(a.words)) })
	}
	return k
}

type word struct {
	text       string
	start, end int
	capital    bool
}

func split(s string) (words []word) {
	start := -1
	flush := func(end int) {
		if start < 0 {
			return
		}
		raw := strings.TrimRight(s[start:end], "'’-")
		if raw != "" {
			// "Marta's" is Marta.
			if cut, ok := strings.CutSuffix(raw, "'s"); ok {
				raw = cut
			} else if cut, ok := strings.CutSuffix(raw, "’s"); ok {
				raw = cut
			}
			first := []rune(raw)[0]
			words = append(words, word{text: Fold(raw), start: start, end: start + len(raw), capital: unicode.IsUpper(first) || !unicode.IsLower(first)})
		}
		start = -1
	}
	for i, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) || start >= 0 && strings.ContainsRune("'’-", r) {
			if start < 0 {
				start = i
			}
			continue
		}
		flush(i)
	}
	flush(len(s))
	return words
}

// Find lists who is named in a text, in order, the longest name first where several could be.
func (k *Known) Find(text string) []Match {
	words := split(text)
	var out []Match
	for i := 0; i < len(words); {
		n := 1
		for _, p := range k.byFirst[words[i].text] {
			if len(p.words) > len(words)-i || p.loose && !words[i].capital {
				continue
			}
			if !slices.EqualFunc(p.words, words[i:i+len(p.words)], func(a string, w word) bool { return a == w.text }) {
				continue
			}
			n = len(p.words)
			out = append(out, Match{ID: p.ids[0], Start: words[i].start, End: words[i+n-1].end, Others: p.ids[1:]})
			break
		}
		i += n
	}
	return out
}

// Named says whose name a label is: all of it, with or without an @ before it, however it is written.
func (k *Known) Named(label string) (int64, bool) {
	words := split(strings.ReplaceAll(strings.TrimLeft(strings.TrimSpace(label), "@#"), "_", " "))
	if len(words) == 0 {
		return 0, false
	}
	for _, p := range k.byFirst[words[0].text] {
		if len(p.ids) == 1 && slices.EqualFunc(p.words, words, func(a string, w word) bool { return a == w.text }) {
			return p.ids[0], true
		}
	}
	return 0, false
}

// Sure lists the people who are named without a doubt, each once.
func (k *Known) Sure(text string) []int64 {
	var ids []int64
	for _, m := range k.Find(text) {
		if len(m.Others) == 0 && !slices.Contains(ids, m.ID) {
			ids = append(ids, m.ID)
		}
	}
	return ids
}
