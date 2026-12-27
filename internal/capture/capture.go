// Package capture reads what someone writes in one line, in English or Italian, into what it is about: a moment, a
// promise, something to remember, to speak of next time, a gift idea, a birthday. By rules, on the server: nothing is
// kept before the person sees how it was read.
package capture

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/names"
)

// Item is one thing read. Kind is moment, promise, remember, next, gift or birthday.
type Item struct {
	Kind string `json:"kind"`
	// People are those named; Unsure the words that may be one of several, New the names of nobody known.
	People []int64  `json:"people"`
	Unsure []Choice `json:"unsure"`
	New    []string `json:"new"`
	Text   string   `json:"text"`
	Day    string   `json:"day,omitempty"`
	Time   string   `json:"time,omitempty"`
	// Moment is the kind of moment.
	Moment string `json:"moment,omitempty"`
	// Who promised: me or them.
	Who string `json:"who,omitempty"`
	// On is a birthday, as 1986-04-12 or --04-12.
	On string `json:"on,omitempty"`
}

// Choice is a name that several people have.
type Choice struct {
	Word string  `json:"word"`
	IDs  []int64 `json:"ids"`
}

// Read reads a text. When nobody is named, it is about the people in with.
func Read(text string, known *names.Known, with []int64, today string) []Item {
	var items []Item
	for i, clause := range clauses(text) {
		it := read(clause, known, today)
		if it == nil {
			continue
		}
		if len(it.People) == 0 && len(it.Unsure) == 0 && len(it.New) == 0 {
			if i > 0 && len(items) > 0 {
				it.People, it.Unsure, it.New = items[0].People, items[0].Unsure, items[0].New
			} else {
				it.People = with
			}
		}
		if it.People == nil {
			it.People = []int64{}
		}
		if it.Unsure == nil {
			it.Unsure = []Choice{}
		}
		if it.New == nil {
			it.New = []string{}
		}
		items = append(items, *it)
	}
	if items == nil {
		return []Item{}
	}
	return items
}

// What begins something other than a moment, and may come after a comma or an "and".
const (
	promise = `i will|i['’]ll|remind me to|i promised to|i promised|promised to|i owe|i have to|i need to|i must|todo:|ricordami di|ho promesso di|ho promesso|promesso di|devo|le devo|gli devo`
	// Italian says the same with the verb alone, which stays: "le mando il libro", "gli porterò il vino".
	mine     = `(?:(?:le|gli|vi|ti) )?(?:mando|porto|presto|spedisco|restituisco|riporto|\p{L}+[aei]rò)`
	theirs   = `mi ha promesso di|mi ha promesso|promised me to|promised me|owes me|mi deve`
	remember = `remember that|remember:|remember|note:|ricorda che|ricorda:|ricordare:|nota:`
	next     = `next time ask about|next time ask|next time talk about|next time:|next time,|next time|ask about|talk about|la prossima volta chiedere di|la prossima volta parlare di|la prossima volta:|la prossima volta|prossima volta:|chiedere di|chiedere|parlare di`
	gift     = `gift ideas?:|gift ideas?|present ideas?:|gift:|present:|idee regalo:|idee regalo|idea regalo:|idea regalo|regalo:`
)

var (
	openers = regexp.MustCompile(`(?i)(?:^|[,;.]\s*|\s+(?:and|e|ed)\s+|,\s*(?:and|e|ed)\s+)(` + promise + `|` + mine + `|` + remember + `|` + next + `|` + gift + `)\s`)
	kinds   = []struct {
		kind string
		at   *regexp.Regexp
	}{
		{"promise", regexp.MustCompile(`(?i)^(?:` + promise + `)\s+`)},
		{"remember", regexp.MustCompile(`(?i)^(?:` + remember + `)\s*`)},
		{"next", regexp.MustCompile(`(?i)^(?:` + next + `)\s*`)},
		{"gift", regexp.MustCompile(`(?i)^(?:` + gift + `)\s*(?:for\s+|per\s+)?`)},
	}
	mineAt     = regexp.MustCompile(`(?i)^(?:` + mine + `)\s`)
	theirsAt   = regexp.MustCompile(`(?i)\b(?:` + theirs + `)\b\s*`)
	birthdayAt = regexp.MustCompile(`(?i)\b(?:birthday|born on|was born|compleanno|compie gli anni|e nat[oa] il|è nat[oa] il|nat[oa] il)\b`)
)

// clauses cuts a text where another thing begins: at a line, a semicolon, and before words such as "remind me to".
func clauses(text string) []string {
	var out []string
	for l := range strings.FieldsFuncSeq(text, func(r rune) bool { return r == '\n' || r == ';' }) {
		start := 0
		for _, m := range openers.FindAllStringSubmatchIndex(l, -1) {
			if m[2] > start && strings.TrimSpace(l[start:m[0]]) != "" {
				out = append(out, l[start:m[0]])
				start = m[2]
			}
		}
		out = append(out, l[start:])
	}
	return out
}

var moments = []struct {
	kind  string
	words *regexp.Regexp
}{
	{"video", regexp.MustCompile(`\b(video ?call\w*|video|zoom|facetime|videochiama\w*)\b`)},
	{"call", regexp.MustCompile(`\b(call(ed)?|phoned|phone|rang|spoke|telefonat\w*|chiama\w*|al telefono|sentit[oaie])\b`)},
	{"email", regexp.MustCompile(`\b(e-?mail(ed)?|mail)\b`)},
	{"message", regexp.MustCompile(`\b(text(ed)?|messag\w+|whatsapp|wrote|scritto|chat\w*)\b`)},
	{"letter", regexp.MustCompile(`\b(letter|postcard|lettera|cartolina)\b`)},
	{"gift", regexp.MustCompile(`\b(gave|regalat[oaie])\b`)},
}

func read(clause string, known *names.Known, today string) *Item {
	text := strings.Trim(strings.TrimSpace(clause), ",.; ")
	if text == "" {
		return nil
	}
	it := &Item{Kind: "moment"}
	for _, k := range kinds {
		if loc := k.at.FindStringIndex(text); loc != nil && loc[1] < len(text) {
			it.Kind, text = k.kind, text[loc[1]:]
			break
		}
	}
	if it.Kind == "moment" && mineAt.MatchString(text) {
		it.Kind = "promise"
	}
	it.who(text, known)
	if it.Kind == "promise" {
		it.Who = "me"
	} else if loc := theirsAt.FindStringIndex(text); loc != nil && loc[1] < len(text) && it.Kind == "moment" {
		it.Kind, it.Who, text = "promise", "them", text[loc[1]:]
	}
	found := when(text, today, it.Kind == "promise")
	if it.Kind == "moment" && found.month > 0 && birthdayAt.MatchString(text) {
		it.Kind, it.On = "birthday", found.on()
		return it
	}
	if it.Kind == "moment" || it.Kind == "promise" {
		it.Day, it.Time = found.day, found.time
		for _, s := range found.spans { // from the last to the first
			text = text[:s[0]] + " " + text[s[1]:]
		}
		text = tidy(text)
	}
	if it.Kind == "moment" {
		if it.Day == "" || it.Day > today {
			it.Day = today
		}
		it.Moment = "met"
		folded := names.Fold(text)
		for _, m := range moments {
			if m.words.MatchString(folded) {
				it.Moment = m.kind
				break
			}
		}
	}
	if it.Kind == "gift" {
		// "Gift idea for Marta: a sailing course": whose it is, is known.
		if name, rest, ok := strings.Cut(text, ": "); ok && len(known.Find(name)) > 0 && rest != "" {
			text = rest
		}
	}
	it.Text = capital(text)
	return it
}

var (
	spaces    = regexp.MustCompile(`\s+`)
	before    = regexp.MustCompile(`\s+([,.;:!?])`)
	leftovers = regexp.MustCompile(`(?i)(?:^(?:and|e|on|at|il|alle)\s+|[\s,]+(?:on|at|by|il|alle|entro|per|before|until|the)$|^[\s,.:-]+|[\s,;:-]+$)`)
	unknown   = regexp.MustCompile(`(?:\b(?:with|met|saw|called|con|visto|vista|incontrato|incontrata|chiamato|chiamata)\s+)(\p{Lu}[\p{L}'’-]+(?:\s+\p{Lu}[\p{L}'’-]+)?)`)
	another   = regexp.MustCompile(`^(?:\s*,\s*|\s+(?:and|e|ed)\s+)(\p{Lu}[\p{L}'’-]+(?:\s+\p{Lu}[\p{L}'’-]+)?)`)
)

func tidy(s string) string {
	s = before.ReplaceAllString(strings.TrimSpace(spaces.ReplaceAllString(s, " ")), "$1")
	for {
		t := leftovers.ReplaceAllString(s, "")
		if t == s {
			return s
		}
		s = t
	}
}

func (it *Item) who(text string, known *names.Known) {
	taken := make([]bool, len(text)+1)
	for _, m := range known.Find(text) {
		for i := m.Start; i < m.End; i++ {
			taken[i] = true
		}
		if len(m.Others) > 0 {
			it.Unsure = append(it.Unsure, Choice{Word: text[m.Start:m.End], IDs: append([]int64{m.ID}, m.Others...)})
		} else if !slices.Contains(it.People, m.ID) {
			it.People = append(it.People, m.ID)
		}
	}
	add := func(from, to int) {
		name := text[from:to]
		if _, isDay := days[names.Fold(name)]; !taken[from] && !isDay && months[names.Fold(name)] == 0 && !slices.Contains(it.New, name) {
			it.New = append(it.New, name)
		}
	}
	for _, m := range unknown.FindAllStringSubmatchIndex(text, -1) {
		add(m[2], m[3])
		// "with Ada, Bo and Cy"
		for at := m[3]; ; {
			n := another.FindStringSubmatchIndex(text[at:])
			if n == nil {
				break
			}
			add(at+n[2], at+n[3])
			at += n[3]
		}
	}
}

// --- When ---

type whenFound struct {
	day, time        string
	year, month, dom int
	spans            [][2]int
}

func (w whenFound) on() string {
	if w.year == 0 {
		return "--" + two(w.month) + "-" + two(w.dom)
	}
	return strconv.Itoa(w.year) + "-" + two(w.month) + "-" + two(w.dom)
}

func two(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

var days = map[string]time.Weekday{
	"sunday": 0, "monday": 1, "tuesday": 2, "wednesday": 3, "thursday": 4, "friday": 5, "saturday": 6,
	"domenica": 0, "lunedi": 1, "martedi": 2, "mercoledi": 3, "giovedi": 4, "venerdi": 5, "sabato": 6,
}

var months = map[string]int{
	"january": 1, "february": 2, "march": 3, "april": 4, "may": 5, "june": 6, "july": 7, "august": 8, "september": 9, "october": 10, "november": 11, "december": 12,
	"jan": 1, "feb": 2, "mar": 3, "apr": 4, "jun": 6, "jul": 7, "aug": 8, "sep": 9, "sept": 9, "oct": 10, "nov": 11, "dec": 12,
	"gennaio": 1, "febbraio": 2, "marzo": 3, "aprile": 4, "maggio": 5, "giugno": 6, "luglio": 7, "agosto": 8, "settembre": 9, "ottobre": 10, "novembre": 11, "dicembre": 12,
	"gen": 1, "mag": 5, "giu": 6, "lug": 7, "ago": 8, "set": 9, "ott": 10, "dic": 12,
}

var numbersOf = map[string]int{"a": 1, "an": 1, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "un": 1, "una": 1, "uno": 1, "due": 2, "tre": 3, "quattro": 4, "cinque": 5, "sei": 6,
	"couple of": 2, "a couple of": 2, "un paio di": 2}

func number(s string) int {
	if n, ok := numbersOf[s]; ok {
		return n
	}
	n, _ := strconv.Atoi(s)
	return n
}

var unit = map[string]int{"day": 1, "days": 1, "giorno": 1, "giorni": 1, "week": 7, "weeks": 7, "settimana": 7, "settimane": 7, "month": 30, "months": 30, "mese": 30, "mesi": 30}

const (
	someDays   = `sunday|monday|tuesday|wednesday|thursday|friday|saturday|domenica|lunedi|martedi|mercoledi|giovedi|venerdi|sabato`
	someMonths = `january|february|march|april|may|june|july|august|september|october|november|december|jan|feb|mar|apr|jun|jul|aug|sept|sep|oct|nov|dec|gennaio|febbraio|marzo|aprile|maggio|giugno|luglio|agosto|settembre|ottobre|novembre|dicembre|gen|mag|giu|lug|ago|set|ott|dic`
	count      = `\d{1,3}|a couple of|couple of|un paio di|an?|one|two|three|four|five|six|una|uno|un|due|tre|quattro|cinque|sei`
	units      = `days?|weeks?|months?|giorn[oi]|settiman[ae]|mes[ei]`
)

var (
	isoAt     = regexp.MustCompile(`\b(\d{4})-(\d{2})-(\d{2})\b`)
	dayMonth  = regexp.MustCompile(`\b(?:on |the |il |l'|entro il |by )*(\d{1,2})(?:st|nd|rd|th|º|°)?(?: of)? (` + someMonths + `)\b\.?(?:,? (\d{4})\b)?`)
	monthDay  = regexp.MustCompile(`\b(?:on |by )?(` + someMonths + `)\.? (\d{1,2})(?:st|nd|rd|th)?\b(?:,? (\d{4})\b)?`)
	slashes   = regexp.MustCompile(`\b(?:on |il |by |entro il )?(\d{1,2})/(\d{1,2})(?:/(\d{4}))?\b`)
	agoAt     = regexp.MustCompile(`\b(` + count + `) (` + units + `) (?:ago|fa)\b`)
	inAt      = regexp.MustCompile(`\b(?:in|tra|fra) (` + count + `) (` + units + `)\b`)
	weekdayAt = regexp.MustCompile(`\b(?:(last|next|this|on|by|scors[oa]|entro|di|questo|questa) )?(` + someDays + `)( scors[oa]| prossim[oa]| sera| mattina| pomeriggio| night| morning| evening| afternoon)*\b`)
	wordAt    = regexp.MustCompile(`\b(the day before yesterday|l'altro ieri|ieri l'altro|yesterday(?: morning| afternoon| evening| night)?|ieri(?: sera| mattina| pomeriggio)?|last night|today|tonight|this morning|this afternoon|this evening|just now|oggi|stasera|stamattina|stamani|stanotte|the day after tomorrow|dopodomani|tomorrow|domani|last week|la settimana scorsa|settimana scorsa|next week|la prossima settimana|settimana prossima|last month|il mese scorso|mese scorso|next month|il mese prossimo|mese prossimo|last weekend|lo scorso weekend)\b`)
	timeAt    = regexp.MustCompile(`\b(?:at |alle |ore |all'|h )(\d{1,2})(?:[:.](\d{2}))? ?(am|pm)?\b|\b(\d{1,2}):(\d{2})\b|\b(\d{1,2}) ?(am|pm)\b`)
)

var words = map[string]int{"the day before yesterday": -2, "l'altro ieri": -2, "ieri l'altro": -2, "last night": -1, "the day after tomorrow": 2, "dopodomani": 2, "tomorrow": 1, "domani": 1,
	"last week": -7, "la settimana scorsa": -7, "settimana scorsa": -7, "next week": 7, "la prossima settimana": 7, "settimana prossima": 7,
	"last month": -30, "il mese scorso": -30, "mese scorso": -30, "next month": 30, "il mese prossimo": 30, "mese prossimo": 30}

// lower is a text without case and accents, and where each of its bytes was.
func lower(s string) (string, []int) {
	var b strings.Builder
	at := make([]int, 0, len(s)+1)
	for i, r := range s {
		for _, c := range []byte(names.Fold(string(r))) {
			b.WriteByte(c)
			at = append(at, i)
		}
	}
	return b.String(), append(at, len(s))
}

// when finds the day and the hour in a text; ahead says that a day without a year, or a weekday, is one to come.
func when(text, today string, ahead bool) whenFound {
	s, at := lower(text)
	var w whenFound
	take := func(m []int, day string) {
		w.spans = append(w.spans, [2]int{at[m[0]], at[m[1]]})
		w.day = day
	}
	group := func(m []int, i int) string {
		if 2*i+1 >= len(m) || m[2*i] < 0 {
			return ""
		}
		return s[m[2*i]:m[2*i+1]]
	}
	written := func(m []int, d, mo, y string) bool {
		dd, _ := strconv.Atoi(d)
		mm := months[mo]
		if mm == 0 {
			mm, _ = strconv.Atoi(mo)
		}
		yy, _ := strconv.Atoi(y)
		if !day.Exists(yy, mm, dd) {
			return false
		}
		w.year, w.month, w.dom = yy, mm, dd
		on := day.In(yy, mm, dd)
		if yy == 0 {
			on = day.Next(mm, dd, today)
			if !ahead && on > today {
				on = day.In(day.Year(on)-1, mm, dd)
			}
		}
		take(m, on)
		return true
	}
	try := func() {
		if m := isoAt.FindStringSubmatchIndex(s); m != nil && written(m, group(m, 3), group(m, 2), group(m, 1)) {
			return
		}
		if m := dayMonth.FindStringSubmatchIndex(s); m != nil && written(m, group(m, 1), group(m, 2), group(m, 3)) {
			return
		}
		if m := monthDay.FindStringSubmatchIndex(s); m != nil && written(m, group(m, 2), group(m, 1), group(m, 3)) {
			return
		}
		if m := slashes.FindStringSubmatchIndex(s); m != nil && written(m, group(m, 1), group(m, 2), group(m, 3)) {
			return
		}
		if m := agoAt.FindStringSubmatchIndex(s); m != nil {
			take(m, day.Add(today, -number(group(m, 1))*unit[group(m, 2)]))
			return
		}
		if m := inAt.FindStringSubmatchIndex(s); m != nil {
			take(m, day.Add(today, number(group(m, 1))*unit[group(m, 2)]))
			return
		}
		if m := weekdayAt.FindStringSubmatchIndex(s); m != nil {
			back := (int(day.Weekday(today)) - int(days[group(m, 2)]) + 7) % 7
			if ahead {
				to := (7 - back) % 7
				if to == 0 {
					to = 7
				}
				take(m, day.Add(today, to))
				return
			}
			if back == 0 && (group(m, 1) == "last" || strings.Contains(group(m, 3), "scors")) {
				back = 7
			}
			take(m, day.Add(today, -back))
			return
		}
		if m := wordAt.FindStringSubmatchIndex(s); m != nil {
			word := group(m, 1)
			by, ok := words[word]
			if !ok && (strings.HasPrefix(word, "yesterday") || strings.HasPrefix(word, "ieri")) {
				by = -1
			} else if strings.HasSuffix(word, "weekend") {
				by = -((int(day.Weekday(today)) + 6) % 7) - 1
			}
			take(m, day.Add(today, by))
		}
	}
	try()
	if m := timeAt.FindStringSubmatchIndex(s); m != nil && (len(w.spans) == 0 || at[m[0]] >= w.spans[0][1] || at[m[1]] <= w.spans[0][0]) {
		h, mi, half := group(m, 1), group(m, 2), group(m, 3)
		if h == "" {
			h, mi = group(m, 4), group(m, 5)
		}
		if h == "" {
			h, half = group(m, 6), group(m, 7)
		}
		hour, _ := strconv.Atoi(h)
		minute, _ := strconv.Atoi(mi)
		if half == "pm" && hour < 12 {
			hour += 12
		}
		if hour < 24 && minute < 60 {
			w.time = two(hour) + ":" + two(minute)
			w.spans = append(w.spans, [2]int{at[m[0]], at[m[1]]})
		}
	}
	slices.SortFunc(w.spans, func(a, b [2]int) int { return b[0] - a[0] })
	return w
}

// capital begins a text cut out of a sentence as a sentence of its own.
func capital(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}
