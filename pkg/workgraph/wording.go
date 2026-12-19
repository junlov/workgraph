package workgraph

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const approvalsFile = "approvals.yaml"

// Wording is one piece of free text that a resume can print. Names look like
// ACH-example#short; a bullet without an id has its achievement's id as its name.
type Wording struct {
	Name     string   `json:"wording"`
	SHA256   string   `json:"-"` // hash of Text, for approvals only
	Text     string   `json:"-"`
	Evidence []string `json:"-"` // what supports it, for the person who approves it
}

func textHash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func newWording(name, text string, evidence ...string) Wording {
	text = strings.TrimSpace(text)
	return Wording{Name: name, SHA256: textHash(text), Text: text, Evidence: evidence}
}

func achievementEvidence(kb KB, id string) string {
	a := asMap(kb.coll("achievements")[id])
	line := id + ": " + asStr(a["title"])
	if src := strList(a["source"]); len(src) > 0 {
		line += " (source: " + strings.Join(src, "; ") + ")"
	}
	return line
}

// bulletWording covers the label too, because exporters can print it.
func bulletWording(kb KB, achID string, b map[string]any) Wording {
	name, text := achID, strings.TrimSpace(asStr(b["text"]))
	if id := asStr(b["id"]); id != "" {
		name += "#" + id
	}
	if l := asStr(b["label"]); l != "" {
		text = l + ": " + text
	}
	return newWording(name, text, achievementEvidence(kb, achID))
}

// optionWording is one of a resume's headline_options or summary_options.
func optionWording(kb KB, resumeID string, o map[string]any) Wording {
	var evidence []string
	for _, id := range strList(o["supported_by"]) {
		evidence = append(evidence, achievementEvidence(kb, id))
	}
	return newWording(resumeID+"#"+asStr(o["id"]), asStr(o["text"]), evidence...)
}

func skillsWording(resumeID string, lines []SkillLine) Wording {
	var text []string
	for _, l := range lines {
		text = append(text, l.Label+": "+l.Details)
	}
	return newWording(resumeID+"#skills", strings.Join(text, "\n"))
}

// resumeSkills gives the skills lines of a resume, written or built from the skill records.
func resumeSkills(kb KB, id string, r map[string]any) []SkillLine {
	rs := &resolver{kb: kb, rid: id, r: r, focus: asStr(r["focus"]), skills: kb.coll("skills"), hiddenHere: map[string]bool{},
		man: Manifest{Included: map[string][]string{}}}
	for _, s := range strList(r["hide_skills"]) {
		rs.hiddenHere[s] = true
	}
	return rs.skillsSection()
}

// AllWordings lists every wording in the knowledge base that is not hidden.
func AllWordings(kb KB) []Wording { return wordings(kb, false) }

func wordings(kb KB, withHidden bool) []Wording {
	var out []Wording
	add := func(w Wording) {
		if w.Text != "" {
			out = append(out, w)
		}
	}
	for _, it := range itemsOf(kb.coll("achievements")) {
		for _, b := range asList(it.rec["bullets"]) {
			if bm := asMap(b); withHidden || !asBool(bm["hide"]) {
				add(bulletWording(kb, it.id, bm))
			}
		}
	}
	for _, it := range itemsOf(kb.coll("resumes")) {
		add(newWording(it.id+"#headline", asStr(it.rec["headline"])))
		add(newWording(it.id+"#summary", asStr(it.rec["summary"])))
		for _, key := range []string{"headline_options", "summary_options"} {
			for _, o := range asList(it.rec[key]) {
				add(optionWording(kb, it.id, asMap(o)))
			}
		}
		add(skillsWording(it.id, resumeSkills(kb, it.id, it.rec)))
	}
	for _, it := range itemsOf(kb.coll("roles")) {
		add(newWording(it.id+"#summary", asStr(it.rec["summary"])))
		for _, alt := range asList(it.rec["alt_titles"]) {
			add(newWording(it.id+"#title", asStr(asMap(alt)["title"])))
		}
	}
	return out
}

// printedWordings lists the free text that a resolved resume prints, in order.
func (rs *resolver) printedWordings(out *ResolvedResume) []Wording {
	ws := []Wording{}
	add := func(w Wording) {
		if w.Text != "" {
			ws = append(ws, w)
		}
	}
	for _, t := range []struct {
		name, text string
		option     map[string]any
	}{{"headline", out.Headline, rs.headline}, {"summary", out.Summary, rs.summary}} {
		if t.option != nil {
			add(optionWording(rs.kb, rs.rid, t.option))
		} else {
			add(newWording(rs.rid+"#"+t.name, t.text))
		}
	}
	add(skillsWording(rs.rid, out.Skills))
	roles := rs.kb.coll("roles")
	for _, e := range out.Experience {
		if e.Position != asStr(asMap(roles[e.ID])["title"]) {
			add(newWording(e.ID+"#title", e.Position))
		}
		add(newWording(e.ID+"#summary", e.Summary))
	}
	return append(ws, rs.bullets...)
}

// normalizeApprovals accepts an 'approvals:' wrapper. An empty file means that
// nothing is approved yet, which differs from having no file.
func normalizeApprovals(v any) any {
	if m := asMap(v); len(m) == 1 && hasKey(m, "approvals") {
		v = m["approvals"]
	}
	if v == nil {
		return []any{}
	}
	return v
}

// Unapproved returns the wordings whose exact text is not approved. It returns
// none when the knowledge base does not use approvals.
func Unapproved(kb KB, ws []Wording) []Wording {
	if !hasKey(kb, "approvals") {
		return nil
	}
	return NotListed(kb, ws)
}

// NotListed is Unapproved for a person who is about to approve: it does not
// matter whether the knowledge base uses approvals yet.
func NotListed(kb KB, ws []Wording) []Wording {
	type key struct{ name, hash string }
	done := map[key]bool{}
	for _, a := range asList(kb["approvals"]) {
		m := asMap(a)
		done[key{asStr(m["wording"]), asStr(m["sha256"])}] = true
	}
	var out []Wording
	for _, w := range ws {
		if k := (key{w.Name, w.SHA256}); !done[k] {
			done[k] = true
			out = append(out, w)
		}
	}
	return out
}

// approvalWarnings lists approvals for wordings that no longer exist.
func approvalWarnings(kb KB) []string {
	names := map[string]bool{}
	for _, w := range wordings(kb, true) {
		names[w.Name] = true
	}
	var out []string
	for _, a := range asList(kb["approvals"]) {
		if name := asStr(asMap(a)["wording"]); !names[name] {
			names[name] = true
			out = append(out, fmt.Sprintf("approvals: '%s' names no wording", name))
		}
	}
	return out
}

// optionChecks covers what the schema cannot say about headline and summary options.
func optionChecks(kb KB, errs *[]string) {
	for _, it := range itemsOf(kb.coll("resumes")) {
		seen := map[string]bool{"headline": true, "summary": true, "skills": true} // names of the defaults
		for _, key := range []string{"headline_options", "summary_options"} {
			for i, o := range asList(it.rec[key]) {
				om := asMap(o)
				id := asStr(om["id"])
				where := fmt.Sprintf("resumes/%s.%s[%d]", it.id, key, i)
				if seen[id] {
					*errs = append(*errs, fmt.Sprintf("%s: id '%s' is already in use in this resume", where, id))
				}
				seen[id] = true
				if key == "summary_options" && len(asList(om["supported_by"])) == 0 {
					*errs = append(*errs, fmt.Sprintf("%s: '%s' needs supported_by, the achievements behind it", where, id))
				}
			}
		}
	}
}

// Approve records the exact text of the wordings as approved. Existing lines are
// not changed.
func Approve(path string, ws []Wording) error {
	if r := Validate(path, nil); !r.OK() {
		return fmt.Errorf("the knowledge base must pass workgraph check first (errors: %d)", r.ErrorCount())
	}
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil || len(ws) == 0 {
		return err
	}
	items := make([]string, len(ws))
	for i, w := range ws {
		items[i] = fmt.Sprintf("{wording: %s, sha256: \"%s\"}", w.Name, w.SHA256)
	}
	file := path
	if info.IsDir() {
		file = filepath.Join(path, approvalsFile)
	}
	f, err := openYAML(file)
	if os.IsNotExist(err) {
		f, err = &yamlFile{path: file, root: &yaml.Node{}}, nil
	}
	if err != nil {
		return err
	}
	list := f.root
	if _, inner := field(f.root, "approvals"); inner != nil {
		list = inner
	}
	nl := f.newline()
	switch {
	case list.Kind == yaml.SequenceNode:
		f.prepend(list, items...)
	case info.IsDir() && list.Kind == 0, !info.IsDir() && list == f.root:
		// Nothing there yet: add the list at the end of the file.
		text := ""
		if n := len(f.src); n > 0 && f.src[n-1] != '\n' {
			text = nl
		}
		if !info.IsDir() {
			text += "approvals:" + nl
		}
		f.insert(len(f.src), text+"- "+strings.Join(items, nl+"- ")+nl)
	default:
		return fmt.Errorf("%s:%d: cannot add to approvals in place; write it as a list first", file, list.Line)
	}
	changed := map[string][]byte{file: f.bytes()}
	if err := checkChanged(path, info.IsDir(), changed, ""); err != nil {
		return err
	}
	return os.WriteFile(file, changed[file], 0o644)
}
