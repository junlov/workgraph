package workgraph

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// DefaultSections are the section headings checked for reading order.
var DefaultSections = []string{"Summary", "Skills", "Experience", "Selected Projects",
	"Certifications", "Education", "Languages"}

// Check is one ATS check result.
type Check struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail"`
	Note   string `json:"note,omitempty"`
}

// KeywordGap is the JD keyword coverage report.
type KeywordGap struct {
	Source      string   `json:"keyword_source"`
	Total       int      `json:"total"`
	Matched     []string `json:"matched"`
	Missing     []string `json:"missing"`
	CoveragePct float64  `json:"coverage_pct"`
}

// ATSReport is the full result of CheckATS.
type ATSReport struct {
	PDF        string      `json:"pdf"`
	Checks     []Check     `json:"checks"`
	KeywordGap *KeywordGap `json:"keyword_gap"`
	Result     string      `json:"result"`
}

// Failed reports whether any check failed.
func (r ATSReport) Failed() bool {
	for _, c := range r.Checks {
		if c.Status == "FAIL" {
			return true
		}
	}
	return false
}

// ATSOptions tune CheckATS.
type ATSOptions struct {
	Name     string
	Email    string
	Sections []string
	MaxPages int
	JDText   string
	Top      int
	Keywords *Keywords // optional keyword vocabulary (from a KB or a keywords file)
}

// Keywords is a vocabulary of phrases and aliases used for JD keyword coverage.
// Nothing is hardcoded: build it from a knowledge base (KeywordsFromKB) or load
// it from a YAML file (LoadKeywords).
type Keywords struct {
	Phrases []string
	Aliases map[string][]string
	Source  string
}

// KeywordsFromKB derives phrases and aliases from the Skill records of a KB.
// Each skill name (and its aliases) is a phrase; all of a skill's names are
// aliases of each other, so "MCP" in the JD matches "MCP servers" on the resume.
func KeywordsFromKB(kb KB) *Keywords {
	kw := &Keywords{Aliases: map[string][]string{}, Source: "kb"}
	seen := map[string]bool{}
	skills := kb.coll("skills")
	for _, sid := range sortedKeys(skills) {
		s := asMap(skills[sid])
		if s == nil {
			continue
		}
		terms := skillTerms(s)
		var group []string
		for _, t := range terms {
			n := normText(t)
			if n == "" {
				continue
			}
			group = append(group, n)
			if !seen[n] {
				seen[n] = true
				kw.Phrases = append(kw.Phrases, n)
			}
		}
		for _, g := range group {
			kw.Aliases[g] = unionStrings(kw.Aliases[g], group)
		}
	}
	return kw
}

func unionStrings(a, b []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range append(append([]string{}, a...), b...) {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	sort.Strings(out)
	return out
}

// LoadKeywords reads a keywords YAML file:
//
//	keywords: [dbt, sql]
//	aliases:
//	  llm: [llm, llms, large language models]
func LoadKeywords(path string) (*Keywords, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw any
	if err := yaml.Unmarshal(b, &raw); err != nil {
		return nil, err
	}
	kw := &Keywords{Aliases: map[string][]string{}, Source: "keywords file"}
	switch t := raw.(type) {
	case []any:
		for _, x := range t {
			kw.Phrases = append(kw.Phrases, normText(asStr(x)))
		}
	case map[string]any:
		for _, x := range asList(t["keywords"]) {
			if m := asMap(x); m != nil {
				kw.Phrases = append(kw.Phrases, normText(asStr(m["term"])))
				if al := strList(m["aliases"]); len(al) > 0 {
					n := normText(asStr(m["term"]))
					var g []string
					for _, a := range append([]string{n}, al...) {
						g = append(g, normText(a))
					}
					for _, a := range g {
						kw.Aliases[a] = unionStrings(kw.Aliases[a], g)
					}
				}
			} else {
				kw.Phrases = append(kw.Phrases, normText(asStr(x)))
			}
		}
		for k, v := range asMap(t["aliases"]) {
			n := normText(k)
			g := []string{n}
			for _, a := range strList(v) {
				g = append(g, normText(a))
			}
			for _, a := range g {
				kw.Aliases[a] = unionStrings(kw.Aliases[a], g)
			}
			if !containsStr(kw.Phrases, n) {
				kw.Phrases = append(kw.Phrases, n)
			}
		}
	}
	return kw, nil
}

// MergeKeywords combines vocabularies (e.g. KB + keywords file).
func MergeKeywords(parts ...*Keywords) *Keywords {
	var nonNil []*Keywords
	for _, p := range parts {
		if p != nil {
			nonNil = append(nonNil, p)
		}
	}
	if len(nonNil) == 0 {
		return nil
	}
	out := &Keywords{Aliases: map[string][]string{}}
	var sources []string
	for _, p := range nonNil {
		sources = append(sources, p.Source)
		for _, ph := range p.Phrases {
			if !containsStr(out.Phrases, ph) {
				out.Phrases = append(out.Phrases, ph)
			}
		}
		for k, v := range p.Aliases {
			out.Aliases[k] = unionStrings(out.Aliases[k], v)
		}
	}
	out.Source = strings.Join(sources, " + ")
	return out
}

// ---------------------------------------------------------------- PDF helpers

func runPdftotext(pdf string, page int) (string, error) {
	args := []string{}
	if page > 0 {
		args = append(args, "-f", strconv.Itoa(page), "-l", strconv.Itoa(page))
	}
	args = append(args, "-enc", "UTF-8", pdf, "-")
	out, err := exec.Command("pdftotext", args...).Output()
	return string(out), err
}

// PDFText returns the extracted text of a PDF.
func PDFText(pdf string) (string, error) { return runPdftotext(pdf, 0) }

func pageCount(pdf string) int {
	out, err := exec.Command("pdfinfo", pdf).Output()
	if err != nil {
		return 0
	}
	m := regexp.MustCompile(`(?m)^Pages:\s+(\d+)`).FindStringSubmatch(string(out))
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

var wsRe = regexp.MustCompile(`\s+`)

func normText(s string) string {
	s = strings.ReplaceAll(s, "­", "")
	s = strings.NewReplacer("–", "-", "—", "-", "‑", "-", "’", "'", "‘", "'").Replace(s)
	return strings.ToLower(strings.TrimSpace(wsRe.ReplaceAllString(s, " ")))
}

func normLines(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "­\n", ""), "\n")
	for i, l := range lines {
		lines[i] = normText(l)
	}
	return strings.Join(lines, "\n")
}

// ---------------------------------------------------------------- checks

func checkGlyphs(text string) Check {
	bad := map[string]int{}
	for _, ch := range text {
		o := int(ch)
		if (o >= 0xE000 && o <= 0xF8FF) || o == 0xFFFD {
			bad[fmt.Sprintf("U+%04X", o)]++
		}
	}
	soft := strings.Count(text, "­")
	c := Check{Name: "No private-use glyphs (U+E000-U+F8FF) or replacement chars (U+FFFD)", Status: "PASS", Detail: "none found"}
	if len(bad) > 0 {
		c.Status = "FAIL"
		var keys []string
		for k := range bad {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var parts []string
		for _, k := range keys {
			parts = append(parts, fmt.Sprintf("%s x%d", k, bad[k]))
		}
		c.Detail = strings.Join(parts, ", ")
	}
	if soft > 0 {
		c.Note = fmt.Sprintf("%d soft hyphen(s) (U+00AD) from line-break hyphenation; words may split on extraction", soft)
	}
	return c
}

func checkReadingOrder(text, name string, email string, sections []string) Check {
	t := normLines(text)
	var problems []string
	namePos := -1
	if name != "" {
		namePos = strings.Index(t, normText(name))
	}
	if namePos < 0 {
		problems = append(problems, fmt.Sprintf("name '%s' not found", name))
	} else if namePos > 200 {
		problems = append(problems, fmt.Sprintf("name '%s' appears late (char %d)", name, namePos))
	}
	if email != "" {
		ePos := strings.Index(t, normText(email))
		if ePos < 0 {
			problems = append(problems, fmt.Sprintf("email '%s' not found", email))
		} else if namePos >= 0 && ePos < namePos {
			problems = append(problems, "email appears before name")
		}
	}
	last := namePos
	if last < 0 {
		last = 0
	}
	var found []string
	for _, sec := range sections {
		re := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(normText(sec)) + `\s*$`)
		loc := re.FindStringIndex(t)
		if loc == nil {
			continue
		}
		found = append(found, sec)
		if loc[0] < last {
			problems = append(problems, fmt.Sprintf("section '%s' out of expected order", sec))
		}
		last = loc[0]
	}
	if len(found) == 0 {
		problems = append(problems, "no expected section headings found")
	}
	c := Check{Name: "Clean reading order (name, email, section headings)", Status: "PASS"}
	if len(problems) > 0 {
		c.Status = "FAIL"
		c.Detail = strings.Join(problems, "; ")
	} else {
		d := "order: name"
		if email != "" {
			d += " -> email"
		}
		if len(found) > 0 {
			d += " -> " + strings.Join(found, " -> ")
		}
		c.Detail = d
	}
	return c
}

var wordRe = regexp.MustCompile(`\S+`)

func checkPages(pdf string, maxPages int) Check {
	n := pageCount(pdf)
	var counts []int
	for p := 1; p <= n; p++ {
		txt, _ := runPdftotext(pdf, p)
		counts = append(counts, len(wordRe.FindAllString(txt, -1)))
	}
	status := "PASS"
	var notes []string
	if n > maxPages {
		status = "WARN"
		notes = append(notes, fmt.Sprintf("%d pages (> %d)", n, maxPages))
	}
	if n >= 2 && len(counts) > 0 && counts[0] > 0 {
		ratio := float64(counts[len(counts)-1]) / float64(counts[0])
		if ratio < 0.35 {
			status = "WARN"
			notes = append(notes, fmt.Sprintf("last page has only %d words (%.0f%% of page 1): possible orphan spill", counts[len(counts)-1], ratio*100))
		}
	}
	detail := fmt.Sprintf("%d page(s); words per page: %v", n, counts)
	if len(notes) > 0 {
		detail += "; " + strings.Join(notes, "; ")
	}
	return Check{Name: fmt.Sprintf("Page count (<= %d) and no tiny orphan last page", maxPages), Status: status, Detail: detail}
}

var contactPatterns = []struct {
	key string
	re  *regexp.Regexp
}{
	{"email", regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)},
	{"linkedin", regexp.MustCompile(`(?i)linkedin\.com/in/[A-Za-z0-9_-]+`)},
	{"github", regexp.MustCompile(`(?i)github\.com/[A-Za-z0-9_-]+`)},
	{"website", regexp.MustCompile(`(?i)(?:^|[^@\w.])((?:https?://)?(?:www\.)?(?:[a-z0-9-]+\.)+(?:co|com|dev|io|me|ai|org|net)(?:/[^\s|,]*)?)`)},
}

func checkContact(text string) Check {
	flat := strings.ReplaceAll(normText(text), "\n", " ")
	found := map[string]string{}
	for _, cp := range contactPatterns {
		m := cp.re.FindStringSubmatch(flat)
		if m == nil {
			continue
		}
		v := m[0]
		if len(m) > 1 {
			v = m[1]
		}
		if cp.key == "website" && (strings.Contains(v, "linkedin") || strings.Contains(v, "github")) {
			// look for another match that is not linkedin/github
			v = ""
			for _, mm := range cp.re.FindAllStringSubmatch(flat, -1) {
				cand := mm[len(mm)-1]
				if !strings.Contains(cand, "linkedin") && !strings.Contains(cand, "github") {
					v = cand
					break
				}
			}
		}
		if v != "" {
			found[cp.key] = strings.TrimSpace(v)
		}
	}
	var missing []string
	for _, k := range []string{"email", "linkedin"} {
		if found[k] == "" {
			missing = append(missing, k)
		}
	}
	if found["github"] == "" && found["website"] == "" {
		missing = append(missing, "github/website")
	}
	var parts []string
	for _, k := range []string{"email", "linkedin", "github", "website"} {
		if found[k] != "" {
			parts = append(parts, k+"="+found[k])
		}
	}
	detail := strings.Join(parts, ", ")
	if len(missing) > 0 {
		detail += "; missing: " + strings.Join(missing, ", ")
	}
	status := "PASS"
	if len(missing) > 0 {
		status = "FAIL"
	}
	return Check{Name: "Contact info extractable as plain text (email, LinkedIn, GitHub/website)", Status: status, Detail: detail}
}

// ---------------------------------------------------------------- keywords

// Generic English and job-posting words (not domain or technology terms).
var stopwords = wordSet(`
a about above across after again against all also am an and any are aren't as at be because been before being below
between both but by can can't cannot could couldn't did didn't do does doesn't doing don't down during each either
else even ever every few for from further get gets getting had hadn't has hasn't have haven't having he he'd he'll
he's her here here's hers herself him himself his how how's i i'd i'll i'm i've if in into is isn't it it's its itself
just let's like may me might more most mustn't my myself no nor not of off on once only or other others ought our ours
ourselves out over own per quite rather same shan't she she'd she'll she's should shouldn't so some such than that
that's the their theirs them themselves then there there's these they they'd they'll they're they've this those
through to too under until up upon us very was wasn't we we'd we'll we're we've were weren't what what's when when's
where where's which while who who's whom whose why why's will with won't would wouldn't you you'd you'll you're you've
your yours yourself yourselves
able ability actually already although always among anyone anything around become becomes becoming
`)

var boilerplate = wordSet(`
apply application applications applicant applicants candidate candidates role roles job jobs position opportunity
team teams work working works worked company companies organization organizations people person join joining
looking seek seeking hiring hire help helps helping want wants need needs love we'd you'll we're our us
offer offers offering offered provide provides provided including include includes included etc via within
strong excellent great good best better plus nice must required requirements qualification qualifications
preferred preference experience experienced years year background track record history proven ability skills
skill knowledge familiarity familiar understanding understand expertise proficient proficiency level levels
environment environments day days time times new way ways thing things part parts
salary compensation equity benefits benefit competitive full medical dental vision pto paid leave insurance
401k remote hybrid office onsite travel percent sponsorship visa sponsor employment employer employees
equal opportunity regard race color religion sex sexual orientation gender identity expression national origin
age disability veteran characteristic protected law merit decisions accommodations reasonable
encourage research shows groups underrepresented hesitate meet every prematurely excited love hear
please note future now right north america
success looks like fit good maybe may be
`)

var genericWords = wordSet(`build lead guide scope ship shipping change changes move moves
runs run write writing make makes code platform product products
business businesses engineering engineers engineer technical technology
direct core entire short clear start starts expand expands across
together world early access line shape scale grow frontier
founding conviction uniquely positioned mental model lives shepherd
embed cycles iterative accountable outcome goals journey initial
engagements engagement multi-week interesting capability expert room
looks calls collaborate directly joint sessions teams partnering
partner operations deliver delivery deploy deploying deployment
organization organizational organizations existing practices practice
sustain either plans plan into from their what takes operate
high agency ambiguity comfort autonomously communication individual
contributors leadership startup high-scale hands-on know designing
developing development systems system tools toolchains workflows
workflow modern change references accounts strength become measurably
applied value vertical industries regulated driving leading
developer developers production enterprise implementation implementation\s`)

func wordSet(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

func isWordBoundaryChar(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= '0' && r <= '9'
}

// containsKW is a word-boundary match that respects symbols like / + # .
func containsKW(haystack, needle string) bool {
	if needle == "" {
		return false
	}
	from := 0
	for {
		i := strings.Index(haystack[from:], needle)
		if i < 0 {
			return false
		}
		start := from + i
		end := start + len(needle)
		beforeOK := start == 0 || !isWordBoundaryChar(rune(haystack[start-1]))
		afterOK := true
		if end < len(haystack) && !(strings.HasSuffix(needle, "+") || strings.HasSuffix(needle, "#")) {
			r := rune(haystack[end])
			afterOK = !(isWordBoundaryChar(r) || r == '+' || r == '#')
		}
		if beforeOK && afterOK {
			return true
		}
		from = start + 1
		if from >= len(haystack) {
			return false
		}
	}
}

func countOccurrences(haystack, needle string) int {
	if needle == "" {
		return 0
	}
	n := 0
	from := 0
	for {
		i := strings.Index(haystack[from:], needle)
		if i < 0 {
			return n
		}
		start := from + i
		end := start + len(needle)
		beforeOK := start == 0 || !isWordBoundaryChar(rune(haystack[start-1]))
		afterOK := end >= len(haystack) || !isWordBoundaryChar(rune(haystack[end]))
		if beforeOK && afterOK {
			n++
		}
		from = start + 1
		if from >= len(haystack) {
			return n
		}
	}
}

func variants(term string, kw *Keywords) []string {
	t := normText(term)
	if kw != nil {
		if al, ok := kw.Aliases[t]; ok && len(al) > 0 {
			var out []string
			for _, a := range al {
				out = append(out, normText(a))
			}
			sort.Strings(out)
			return out
		}
	}
	v := map[string]bool{t: true}
	if strings.HasSuffix(t, "s") && !strings.HasSuffix(t, "ss") && len(t) > 3 {
		v[t[:len(t)-1]] = true
	} else {
		v[t+"s"] = true
	}
	v[strings.ReplaceAll(t, "-", " ")] = true
	v[strings.ReplaceAll(t, " ", "-")] = true
	var out []string
	for x := range v {
		out = append(out, x)
	}
	sort.Strings(out)
	return out
}

func stripJDBoilerplate(jd string) string {
	low := strings.ToLower(jd)
	cut := len(jd)
	for _, m := range []string{`equal opportunity employer`, `what we offer`, `how to apply`, `benefits\s*:`} {
		re := regexp.MustCompile(m)
		for _, loc := range re.FindAllStringIndex(low, -1) {
			if float64(loc[0]) > 0.6*float64(len(jd)) && loc[0] < cut {
				cut = loc[0]
			}
		}
	}
	return jd[:cut]
}

var tokenRe = regexp.MustCompile(`\b[A-Za-z][A-Za-z0-9+#./-]*[A-Za-z0-9+#]\b`)
var camelRe = regexp.MustCompile(`[a-z][A-Z]`)
var wordTokRe = regexp.MustCompile(`[a-z][a-z+#/-]*[a-z+#]|[a-z]`)
var capsPhraseRe = regexp.MustCompile(`\b[A-Z][A-Za-z0-9+#./-]*(?:[ ][A-Z][A-Za-z0-9+#./-]*){1,3}\b`)

// ExtractKeywords returns JD keywords with scores, highest first.
// With a vocabulary (from a KB or keywords file), its phrases found in the JD are used.
// Without one, phrases are derived generically from the JD itself (capitalized
// multi-word phrases), plus acronyms, tech-punctuation tokens and frequent words.
func ExtractKeywords(jd string, kw *Keywords) []scoredTerm {
	jd = stripJDBoilerplate(jd)
	low := normText(jd)
	scores := map[string]int{}

	var phrases []string
	if kw != nil {
		phrases = kw.Phrases
	} else {
		for _, p := range capsPhraseRe.FindAllString(jd, -1) {
			phrases = append(phrases, normText(p))
		}
	}
	for _, p := range phrases {
		n := normText(p)
		if n == "" || stopwords[n] || boilerplate[n] {
			continue
		}
		present := false
		for _, v := range variants(p, kw) {
			if containsKW(low, v) {
				present = true
				break
			}
		}
		cnt := countOccurrences(low, n)
		if present {
			mult := 0
			if strings.ContainsAny(n, " -") {
				mult = 2
			}
			add := 2*cnt + mult
			if cnt == 0 {
				add = 2 + mult // matched only through an alias/variant
			}
			scores[n] += add
		}
	}

	for _, tok := range tokenRe.FindAllString(jd, -1) {
		t := strings.ToLower(strings.Trim(tok, "."))
		if len(t) < 2 || stopwords[t] || boilerplate[t] {
			continue
		}
		isAcronym := tok == strings.ToUpper(tok) && len(tok) >= 2 && strings.ToLower(tok) != tok
		inner := tok
		if len(inner) > 0 {
			inner = inner[:len(inner)-1]
		}
		hasTechPunct := strings.ContainsAny(inner, "./+#")
		camel := camelRe.MatchString(tok)
		if isAcronym || hasTechPunct || camel {
			scores[t] += 2
		}
	}

	freq := map[string]int{}
	for _, w := range wordTokRe.FindAllString(low, -1) {
		if len([]rune(w)) >= 4 && !stopwords[w] && !boilerplate[w] {
			freq[w]++
		}
	}
	for w, c := range freq {
		if c >= 2 {
			scores[w] += c
		}
	}

	var multi []string
	for t := range scores {
		if strings.ContainsAny(t, " -/") {
			multi = append(multi, t)
		}
	}
	parts := map[string]bool{}
	for _, m := range multi {
		for _, p := range strings.FieldsFunc(m, func(r rune) bool { return r == ' ' || r == '-' || r == '/' }) {
			parts[p] = true
		}
	}
	for t := range scores {
		if !strings.ContainsAny(t, " -/") && parts[t] {
			delete(scores, t)
		}
	}

	var result []scoredTerm
	for t, sc := range scores {
		if genericWords[t] || boilerplate[t] || stopwords[t] {
			continue
		}
		result = append(result, scoredTerm{t, sc})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].score != result[j].score {
			return result[i].score > result[j].score
		}
		return result[i].term < result[j].term
	})
	return result
}

type scoredTerm struct {
	term  string
	score int
}

// KeywordGapFor computes JD keyword coverage of resume text.
func KeywordGapFor(resumeText, jd string, topN int, kw *Keywords) *KeywordGap {
	res := normText(resumeText)
	kws := ExtractKeywords(jd, kw)
	if topN > 0 && len(kws) > topN {
		kws = kws[:topN]
	}
	g := &KeywordGap{Matched: []string{}, Missing: []string{}, Source: "generic JD extraction"}
	if kw != nil {
		g.Source = kw.Source
	}
	for _, k := range kws {
		hit := false
		for _, v := range variants(k.term, kw) {
			if containsKW(res, v) {
				hit = true
				break
			}
		}
		if hit {
			g.Matched = append(g.Matched, k.term)
		} else {
			g.Missing = append(g.Missing, k.term)
		}
	}
	g.Total = len(g.Matched) + len(g.Missing)
	if g.Total > 0 {
		g.CoveragePct = float64(int(1000.0*float64(len(g.Matched))/float64(g.Total)+0.5)) / 10
	}
	return g
}

// CheckATS runs the ATS parseability checks on a resume PDF.
func CheckATS(pdf string, opts ATSOptions) (ATSReport, error) {
	for _, tool := range []string{"pdftotext", "pdfinfo"} {
		if _, err := exec.LookPath(tool); err != nil {
			return ATSReport{}, fmt.Errorf("%s not found (install poppler-utils)", tool)
		}
	}
	text, err := runPdftotext(pdf, 0)
	if err != nil {
		return ATSReport{}, err
	}
	email := opts.Email
	if email == "" {
		email = contactPatterns[0].re.FindString(text)
	}
	name := opts.Name
	if name == "" {
		for _, ln := range strings.Split(text, "\n") {
			if strings.TrimSpace(ln) != "" {
				name = strings.TrimSpace(ln)
				break
			}
		}
	}
	sections := opts.Sections
	if len(sections) == 0 {
		sections = DefaultSections
	}
	maxPages := opts.MaxPages
	if maxPages == 0 {
		maxPages = 2
	}
	rep := ATSReport{PDF: pdf, Checks: []Check{
		checkGlyphs(text),
		checkReadingOrder(text, name, email, sections),
		checkPages(pdf, maxPages),
		checkContact(text),
	}}
	if opts.JDText != "" {
		top := opts.Top
		if top == 0 {
			top = 60
		}
		rep.KeywordGap = KeywordGapFor(text, opts.JDText, top, opts.Keywords)
	}
	warn := false
	for _, c := range rep.Checks {
		if c.Status == "WARN" {
			warn = true
		}
	}
	switch {
	case rep.Failed():
		rep.Result = "FAIL"
	case warn:
		rep.Result = "PASS with warnings"
	default:
		rep.Result = "PASS"
	}
	return rep, nil
}

// FormatATS renders a report as text, like the old checker.
func FormatATS(rep ATSReport, jdPath string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ATS check: %s\n%s\n", rep.PDF, strings.Repeat("=", 72))
	for _, c := range rep.Checks {
		fmt.Fprintf(&b, "[%s] %s\n       %s\n", c.Status, c.Name, c.Detail)
		if c.Note != "" {
			fmt.Fprintf(&b, "       note: %s\n", c.Note)
		}
	}
	fmt.Fprintf(&b, "%s\nATS parseability: %s\n", strings.Repeat("-", 72), rep.Result)
	if g := rep.KeywordGap; g != nil {
		fmt.Fprintf(&b, "\nJD keyword coverage vs %s (keywords: %s)\n%s\n", jdPath, g.Source, strings.Repeat("=", 72))
		fmt.Fprintf(&b, "Coverage: %.1f%%  (%d/%d keywords)\n", g.CoveragePct, len(g.Matched), g.Total)
		fmt.Fprintf(&b, "Matched (%d): %s\n", len(g.Matched), strings.Join(g.Matched, ", "))
		fmt.Fprintf(&b, "Missing (%d): %s\n", len(g.Missing), strings.Join(g.Missing, ", "))
	}
	return b.String()
}

// ATSReportJSON renders a report as JSON.
func ATSReportJSON(rep ATSReport) []byte {
	b, _ := json.MarshalIndent(rep, "", "  ")
	return append(b, '\n')
}
