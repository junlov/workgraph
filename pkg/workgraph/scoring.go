package workgraph

import (
	"strings"
)

// Scorer ranks an achievement for a resume, optionally against a job description.
// Higher scores survive max_bullets_per_role first. Swap in your own ranker
// without touching the resolver.
type Scorer interface {
	Score(achievement map[string]any, resume map[string]any, kb KB, jdText string) float64
}

// Explainer is an optional Scorer extension: if a scorer implements it, the
// manifest records the returned breakdown instead of just the total.
type Explainer interface {
	Explain(achievement map[string]any, resume map[string]any, kb KB, jdText string) map[string]any
}

// Weights are the DefaultScorer weights.
type Weights struct {
	PriorityDiscipline float64 // per achievement discipline in resume.priority_disciplines
	HighlightedSkill   float64 // per achievement skill in resume.highlight_skills
	JDSkill            float64 // per achievement skill (name or alias) named in the JD
	JDDiscipline       float64 // per achievement discipline named in the JD
	FocusFit           float64 // when resume.focus is in achievement.good_for
	DefaultWeight      float64 // achievement.weight when the achievement has none
}

// DefaultWeights matches the original ranking formula.
var DefaultWeights = Weights{
	PriorityDiscipline: 2,
	HighlightedSkill:   3,
	JDSkill:            2,
	JDDiscipline:       1,
	FocusFit:           1,
	DefaultWeight:      3,
}

// DefaultScorer is the built-in weighted ranker.
type DefaultScorer struct {
	Weights Weights
}

// NewDefaultScorer returns a DefaultScorer with the default weights.
func NewDefaultScorer() *DefaultScorer { return &DefaultScorer{Weights: DefaultWeights} }

func isWordChar(r rune) bool { return r >= 'a' && r <= 'z' || r >= '0' && r <= '9' }

// ContainsTerm reports whether term occurs in text as a whole term
// (not glued to letters/digits before it, or letters/digits/+/# after it). Case-insensitive.
func ContainsTerm(text, term string) bool {
	t := strings.ToLower(strings.TrimSpace(term))
	if t == "" {
		return false
	}
	h := strings.ToLower(text)
	from := 0
	for {
		i := strings.Index(h[from:], t)
		if i < 0 {
			return false
		}
		start := from + i
		end := start + len(t)
		beforeOK := true
		if start > 0 {
			r := []rune(h[:start])
			beforeOK = !isWordChar(r[len(r)-1])
		}
		afterOK := true
		if end < len(h) {
			r := []rune(h[end:])[0]
			afterOK = !(isWordChar(r) || r == '+' || r == '#')
		}
		if beforeOK && afterOK {
			return true
		}
		from = start + 1
		if from > len(h) {
			return false
		}
	}
}

func skillTerms(s map[string]any) []string {
	var out []string
	if n := asStr(s["name"]); n != "" {
		out = append(out, n)
	}
	for _, a := range strList(s["aliases"]) {
		if a != "" {
			out = append(out, a)
		}
	}
	return out
}

func achievementWeight(a map[string]any, def float64) float64 {
	switch w := a["weight"].(type) {
	case nil:
		return def
	case int:
		return float64(w)
	case int64:
		return float64(w)
	case float64:
		return w
	case uint64:
		return float64(w)
	}
	return def
}

func containsStr(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// Explain returns the score breakdown.
func (d *DefaultScorer) Explain(a map[string]any, resume map[string]any, kb KB, jdText string) map[string]any {
	w := d.Weights
	skills := strList(a["skills"])
	disciplines := strList(a["disciplines"])
	prio := strList(resume["priority_disciplines"])
	hidden := map[string]bool{}
	for _, s := range strList(resume["hide_skills"]) {
		hidden[s] = true
	}
	skillHidden := func(sid string) bool {
		return asBool(asMap(kb.coll("skills")[sid])["hide"]) || hidden[sid]
	}
	highlight := map[string]bool{}
	for _, s := range strList(resume["highlight_skills"]) {
		if !skillHidden(s) {
			highlight[s] = true
		}
	}
	jd := strings.ToLower(jdText)
	hasJD := jdText != ""

	var prioHits, highlightHits, skillHits, discHits []string
	for _, x := range disciplines {
		if containsStr(prio, x) {
			prioHits = append(prioHits, x)
		}
	}
	for _, s := range skills {
		if highlight[s] {
			highlightHits = append(highlightHits, s)
		}
	}
	if hasJD {
		for _, sid := range skills {
			if skillHidden(sid) {
				continue
			}
			for _, t := range skillTerms(asMap(kb.coll("skills")[sid])) {
				if ContainsTerm(jd, t) {
					skillHits = append(skillHits, sid)
					break
				}
			}
		}
		for _, x := range disciplines {
			if ContainsTerm(jd, strings.ReplaceAll(x, "_", " ")) {
				discHits = append(discHits, x)
			}
		}
	}
	focusFit := 0.0
	if containsStr(strList(a["good_for"]), asStr(resume["focus"])) {
		focusFit = 1
	}
	weight := achievementWeight(a, w.DefaultWeight)
	total := weight + w.PriorityDiscipline*float64(len(prioHits)) + w.HighlightedSkill*float64(len(highlightHits)) +
		w.JDSkill*float64(len(skillHits)) + w.JDDiscipline*float64(len(discHits)) + w.FocusFit*focusFit
	empty := func(l []string) []string {
		if l == nil {
			return []string{}
		}
		return l
	}
	return map[string]any{
		"total": total, "weight": weight, "priority_disciplines": empty(prioHits),
		"highlighted_skills": empty(highlightHits), "jd_skills": empty(skillHits), "jd_disciplines": empty(discHits),
		"focus_fit": int(focusFit),
	}
}

// Score returns the total score.
func (d *DefaultScorer) Score(a map[string]any, resume map[string]any, kb KB, jdText string) float64 {
	return d.Explain(a, resume, kb, jdText)["total"].(float64)
}
