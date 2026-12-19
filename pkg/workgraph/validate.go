package workgraph

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

// ValidationResult is the outcome of Validate.
type ValidationResult struct {
	KB           KB
	Errors       []string
	Warnings     []string // likely mistakes that do not fail the check
	SchemaOK     bool
	SchemaOutput string
}

// OK reports whether there are no errors.
func (r ValidationResult) OK() bool { return r.SchemaOK && len(r.Errors) == 0 }

// ErrorCount counts structural errors plus a schema failure.
func (r ValidationResult) ErrorCount() int {
	n := len(r.Errors)
	if !r.SchemaOK {
		n++
	}
	return n
}

// ValidateOptions tune validation.
type ValidateOptions struct {
	SchemaPath  string // optional path to a JSON Schema file; default: embedded schema
	LoadOptions *LoadOptions
}

var (
	schemaOnce sync.Once
	schemaDoc  *jsonschema.Schema
	schemaErr  error
)

func compileSchema(path string) (*jsonschema.Schema, error) {
	var raw []byte
	var err error
	name := "workgraph.schema.json"
	if path != "" {
		raw, err = os.ReadFile(path)
		name = path
	} else {
		raw = EmbeddedSchema
	}
	if err != nil {
		return nil, err
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource(name, doc); err != nil {
		return nil, err
	}
	return c.Compile(name)
}

func embeddedSchema() (*jsonschema.Schema, error) {
	schemaOnce.Do(func() { schemaDoc, schemaErr = compileSchema("") })
	return schemaDoc, schemaErr
}

// jsonRoundTrip converts YAML-decoded values into JSON types.
func jsonRoundTrip(v any) any {
	b, _ := json.Marshal(v)
	var out any
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	_ = dec.Decode(&out)
	return out
}

// recordID is the RecordId pattern from schema/workgraph.yaml, for collections the schema does not define.
var recordID = regexp.MustCompile(`^[A-Z][A-Z0-9]*-[a-z0-9]+(-[a-z0-9]+)*$`)

// SchemaErrors validates an assembled KB against the JSON Schema.
func SchemaErrors(kb KB, schemaPath string) []string {
	return schemaErrors(kb, schemaPath, nil)
}

// schemaErrors checks collections the schema does not define for id format only.
func schemaErrors(kb KB, schemaPath string, cols []Collection) []string {
	var sch *jsonschema.Schema
	var err error
	if schemaPath != "" {
		sch, err = compileSchema(schemaPath)
	} else {
		sch, err = embeddedSchema()
	}
	if err != nil {
		return []string{fmt.Sprintf("schema: %v", err)}
	}
	var lines []string
	known := map[string]any{}
	for k, v := range kb {
		known[k] = v
	}
	root := sch
	for root.Ref != nil {
		root = root.Ref
	}
	for _, c := range cols {
		if _, defined := root.Properties[c.Key]; defined {
			continue
		}
		delete(known, c.Key)
		ids := sortedKeys(kb.coll(c.Key))
		if c.Singleton {
			ids = []string{asStr(kb.coll(c.Key)["id"])}
		}
		for _, id := range ids {
			if !recordID.MatchString(id) {
				lines = append(lines, fmt.Sprintf("/%s: id '%s' does not match pattern '%s'", c.Key, id, recordID))
			}
		}
	}
	if err := sch.Validate(jsonRoundTrip(known)); err != nil {
		if ve, ok := err.(*jsonschema.ValidationError); ok {
			collectLeafErrors(ve, &lines)
		} else {
			lines = append(lines, err.Error())
		}
	}
	sort.Strings(lines)
	return lines
}

func collectLeafErrors(e *jsonschema.ValidationError, out *[]string) {
	if len(e.Causes) == 0 {
		loc := "/" + strings.Join(e.InstanceLocation, "/")
		*out = append(*out, fmt.Sprintf("%s: %s", loc, e.ErrorKind.LocalizedString(message.NewPrinter(language.English))))
		return
	}
	for _, c := range e.Causes {
		collectLeafErrors(c, out)
	}
}

// Validate loads and checks a knowledge base (records directory or single YAML file).
func Validate(path string, opts *ValidateOptions) ValidationResult {
	var lo *LoadOptions
	schemaPath := ""
	if opts != nil {
		lo = opts.LoadOptions
		schemaPath = opts.SchemaPath
	}
	kb, errs := LoadKB(path, lo)
	crossChecks(kb, &errs, lo.collections())
	dateChecks(kb, &errs)
	taxonomyChecks(kb, &errs)
	serrs := schemaErrors(kb, schemaPath, lo.collections())
	res := ValidationResult{KB: kb, Errors: errs, Warnings: tagWarnings(kb), SchemaOK: len(serrs) == 0}
	if len(serrs) > 0 {
		res.SchemaOutput = strings.Join(serrs, "\n")
	}
	return res
}

// endsBefore reports whether partial date end is certainly before start, comparing
// only the precision both have: 2022 is not known to be before 2022-06.
func endsBefore(end, start string) bool {
	if start == "" || end == "" || end == "present" {
		return false
	}
	n := min(len(end), len(start))
	return end[:n] < start[:n]
}

func dateChecks(kb KB, errs *[]string) {
	for _, d := range [][3]string{{"roles", "start_date", "end_date"}, {"projects", "start_date", "end_date"},
		{"certifications", "issued_date", "expires_date"}} {
		coll := kb.coll(d[0])
		for _, id := range sortedKeys(coll) {
			rec := asMap(coll[id])
			if start, end := asStr(rec[d[1]]), asStr(rec[d[2]]); endsBefore(end, start) {
				*errs = append(*errs, fmt.Sprintf("%s/%s: %s '%s' is before %s '%s'", d[0], id, d[2], end, d[1], start))
			}
		}
	}
}

// tagWarnings lists bullet tags that match no focus. Tags are free text, so this is
// not an error, but such a tag never selects its bullet.
func tagWarnings(kb KB) []string {
	focuses := map[string]bool{}
	for _, r := range kb.coll("resumes") {
		focuses[asStr(asMap(r)["focus"])] = true
	}
	for _, e := range asList(asMap(kb["taxonomy"])["focuses"]) {
		focuses[asStr(asMap(e)["value"])] = true
	}
	var out []string
	achs := kb.coll("achievements")
	for _, aid := range sortedKeys(achs) {
		for i, b := range asList(asMap(achs[aid])["bullets"]) {
			for _, tag := range strList(asMap(b)["tags"]) {
				if !focuses[tag] {
					out = append(out, fmt.Sprintf("achievements/%s.bullets[%d].tags: '%s' matches no resume focus, so it never selects this bullet", aid, i, tag))
				}
			}
		}
	}
	return out
}

func label(target string) string {
	switch target {
	case "companies":
		return "company"
	case "education":
		return "education"
	}
	return strings.TrimSuffix(target, "s")
}

func crossChecks(kb KB, errs *[]string, cols []Collection) {
	ids := map[string]map[string]bool{}
	for _, c := range cols {
		if c.Singleton {
			continue
		}
		s := map[string]bool{}
		for k := range kb.coll(c.Key) {
			s[k] = true
		}
		ids[c.Key] = s
	}
	known := func(t string) map[string]bool {
		if ids[t] == nil {
			return map[string]bool{}
		}
		return ids[t]
	}
	fk := func(where string, value any, target string) {
		if value == nil {
			return
		}
		if !known(target)[asStr(value)] {
			*errs = append(*errs, fmt.Sprintf("%s: '%s' is not a known %s id", where, asStr(value), label(target)))
		}
	}
	fks := func(where string, values any, target string) {
		for _, v := range asList(values) {
			fk(where, v, target)
		}
	}
	roles := kb.coll("roles")
	for _, rid := range sortedKeys(roles) {
		r := asMap(roles[rid])
		if r == nil {
			continue
		}
		if !truthy(r["company"]) {
			*errs = append(*errs, fmt.Sprintf("roles/%s: missing company", rid))
		}
		fk("roles/"+rid+".company", nilIfEmpty(r, "company"), "companies")
		fk("roles/"+rid+".parent_role", nilIfEmpty(r, "parent_role"), "roles")
		if pr, ok := r["parent_role"].(string); ok && pr == rid {
			*errs = append(*errs, fmt.Sprintf("roles/%s: parent_role points to itself", rid))
		}
		if pr, ok := r["parent_role"].(string); ok {
			if parent := asMap(roles[pr]); parent != nil && truthy(parent["parent_role"]) {
				*errs = append(*errs, fmt.Sprintf("roles/%s: nested parent roles are not supported", rid))
			} else if parent != nil && truthy(r["company"]) && truthy(parent["company"]) && asStr(r["company"]) != asStr(parent["company"]) {
				*errs = append(*errs, fmt.Sprintf("roles/%s: company '%s' differs from parent_role %s company '%s' (its bullets print under the parent's company)",
					rid, asStr(r["company"]), pr, asStr(parent["company"])))
			}
		}
	}
	achs := kb.coll("achievements")
	for _, aid := range sortedKeys(achs) {
		a := asMap(achs[aid])
		if a == nil {
			continue
		}
		n := 0
		for _, k := range []string{"role", "project"} {
			if truthy(a[k]) {
				n++
			}
		}
		if n != 1 {
			*errs = append(*errs, fmt.Sprintf("achievements/%s: must have exactly one of role or project (found %d)", aid, n))
		}
		fk("achievements/"+aid+".role", nilIfEmpty(a, "role"), "roles")
		fk("achievements/"+aid+".project", nilIfEmpty(a, "project"), "projects")
		fks("achievements/"+aid+".skills", a["skills"], "skills")
	}
	projects := kb.coll("projects")
	for _, pid := range sortedKeys(projects) {
		if p := asMap(projects[pid]); p != nil {
			fks("projects/"+pid+".skills", p["skills"], "skills")
		}
	}
	lists := [][2]string{{"roles", "roles"}, {"achievements", "achievements"}, {"projects", "projects"},
		{"certifications", "certifications"}, {"education", "education"},
		{"highlight_skills", "skills"}, {"hide_skills", "skills"}}
	resumes := kb.coll("resumes")
	for _, rid := range sortedKeys(resumes) {
		r := asMap(resumes[rid])
		if r == nil {
			continue
		}
		for _, lt := range lists {
			fks("resumes/"+rid+"."+lt[0], r[lt[0]], lt[1])
		}
		hide := map[string]bool{}
		for _, s := range strList(r["hide_skills"]) {
			hide[s] = true
		}
		var both []string
		for _, s := range strList(r["highlight_skills"]) {
			if hide[s] {
				both = append(both, s)
			}
		}
		if len(both) > 0 {
			sort.Strings(both)
			*errs = append(*errs, fmt.Sprintf("resumes/%s: skills in both highlight_skills and hide_skills: %s", rid, pyList(both)))
		}
	}
}

func pyList(items []string) string {
	q := make([]string, len(items))
	for i, s := range items {
		q[i] = "'" + s + "'"
	}
	return "[" + strings.Join(q, ", ") + "]"
}

func truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case string:
		return t != ""
	case bool:
		return t
	}
	return true
}

func nilIfEmpty(m map[string]any, k string) any {
	v, ok := m[k]
	if !ok {
		return nil
	}
	return v
}

type taxUse struct {
	list, where string
	value       any
}

var taxonomyFields = []struct {
	list   string
	places []taxPlace
}{
	{"disciplines", []taxPlace{{"achievements", "disciplines", true}, {"projects", "disciplines", true}, {"resumes", "priority_disciplines", true}}},
	{"skill_categories", []taxPlace{{"skills", "category", false}}},
	{"focuses", []taxPlace{{"resumes", "focus", false}, {"roles", "show_on", true}, {"achievements", "good_for", true}, {"projects", "good_for", true}, {"certifications", "good_for", true}}},
	{"role_kinds", []taxPlace{{"roles", "kind", false}}},
	{"certification_statuses", []taxPlace{{"certifications", "status", false}}},
	{"language_proficiencies", []taxPlace{{"languages", "proficiency", false}}},
	{"company_types", []taxPlace{{"companies", "company_type", false}}},
	{"external_vocabularies", nil},
}

type taxPlace struct {
	coll, field string
	multi       bool
}

func taxonomyUses(kb KB) []taxUse {
	var uses []taxUse
	for _, tf := range taxonomyFields {
		for _, p := range tf.places {
			coll := kb.coll(p.coll)
			for _, rid := range sortedKeys(coll) {
				rec := asMap(coll[rid])
				if rec == nil || !hasKey(rec, p.field) || rec[p.field] == nil {
					continue
				}
				var vals []any
				if p.multi {
					if l, ok := rec[p.field].([]any); ok {
						vals = l
					} else {
						vals = []any{rec[p.field]}
					}
				} else {
					vals = []any{rec[p.field]}
				}
				for _, v := range vals {
					uses = append(uses, taxUse{tf.list, p.coll + "/" + rid + "." + p.field, v})
				}
			}
		}
	}
	roles := kb.coll("roles")
	for _, rid := range sortedKeys(roles) {
		if rec := asMap(roles[rid]); rec != nil {
			for i, alt := range asList(rec["alt_titles"]) {
				if am := asMap(alt); am != nil && am["focus"] != nil {
					uses = append(uses, taxUse{"focuses", fmt.Sprintf("roles/%s.alt_titles[%d].focus", rid, i), am["focus"]})
				}
			}
		}
	}
	skills := kb.coll("skills")
	for _, sid := range sortedKeys(skills) {
		if sk := asMap(skills[sid]); sk != nil {
			for i, ec := range asList(sk["external_codes"]) {
				if em := asMap(ec); em != nil && em["vocabulary"] != nil {
					uses = append(uses, taxUse{"external_vocabularies", fmt.Sprintf("skills/%s.external_codes[%d].vocabulary", sid, i), em["vocabulary"]})
				}
			}
		}
	}
	return uses
}

func taxonomyChecks(kb KB, errs *[]string) {
	tax, hasTax := kb["taxonomy"]
	var taxMap map[string]any
	if hasTax && tax != nil {
		taxMap = asMap(tax)
		if taxMap == nil {
			*errs = append(*errs, "taxonomy: must be a mapping of list name to allowed values")
		}
	}
	knownLists := map[string]bool{}
	var listNames []string
	allowed := map[string]map[string]bool{}
	defined := map[string]bool{}
	for _, tf := range taxonomyFields {
		knownLists[tf.list] = true
		listNames = append(listNames, tf.list)
		lst, present := taxMap[tf.list]
		if !present || lst == nil {
			continue
		}
		l, ok := lst.([]any)
		if !ok {
			*errs = append(*errs, fmt.Sprintf("taxonomy.%s: must be a list of values", tf.list))
			continue
		}
		set := map[string]bool{}
		for _, e := range l {
			var v any = e
			if em := asMap(e); em != nil {
				v = em["value"]
			}
			s, isStr := v.(string)
			if !isStr || strings.TrimSpace(s) == "" {
				*errs = append(*errs, fmt.Sprintf("taxonomy.%s: entry %v must be a non-empty string or {value, label}", tf.list, e))
				continue
			}
			set[s] = true
		}
		allowed[tf.list] = set
		defined[tf.list] = true
	}
	var extra []string
	for k := range taxMap {
		if !knownLists[k] {
			extra = append(extra, k)
		}
	}
	sort.Strings(extra)
	for _, k := range extra {
		*errs = append(*errs, fmt.Sprintf("taxonomy.%s: unknown list (expected one of %s)", k, strings.Join(listNames, ", ")))
	}
	for _, u := range taxonomyUses(kb) {
		s, isStr := u.value.(string)
		if !isStr || strings.TrimSpace(s) == "" {
			*errs = append(*errs, fmt.Sprintf("%s: must be a non-empty string (got %v)", u.where, u.value))
			continue
		}
		if defined[u.list] && !allowed[u.list][s] {
			var vals []string
			for v := range allowed[u.list] {
				vals = append(vals, v)
			}
			sort.Strings(vals)
			*errs = append(*errs, fmt.Sprintf("%s: '%s' is not in taxonomy.%s (%s)", u.where, s, u.list, strings.Join(vals, ", ")))
		}
	}
}

// TaxonomyLabel returns the display label for a value from the taxonomy, or "".
func TaxonomyLabel(kb KB, list, value string) string {
	tax := asMap(kb["taxonomy"])
	for _, e := range asList(tax[list]) {
		if em := asMap(e); em != nil && asStr(em["value"]) == value && truthy(em["label"]) {
			return asStr(em["label"])
		}
	}
	return ""
}

// WriteAssembled writes the assembled knowledge base as a single YAML file.
func WriteAssembled(kb KB, path string) error {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(map[string]any(kb)); err != nil {
		return err
	}
	_ = enc.Close()
	if dir := filepath.Dir(path); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
