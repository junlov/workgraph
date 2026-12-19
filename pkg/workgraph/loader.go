// Package workgraph is the Go engine for the workgraph schema: it loads a workgraph
// knowledge base (per-record folder or single YAML file), checks it against the
// compiled JSON Schema plus cross-reference and optional taxonomy rules,
// resolves one Resume (optionally ranked against a job description) into a
// renderer-agnostic ResolvedResume, and exports it through pluggable exporters.
package workgraph

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// KB is an assembled workgraph knowledge base. Collections are keyed by record id.
type KB map[string]any

// Collection registers one record type: its folder, its key in the knowledge
// base, its ID prefix, and any reference fields the schema does not define.
// Add your own here or in collections.yaml to load extra record types.
type Collection struct {
	Folder    string
	Key       string
	Prefix    string
	Singleton bool
	Refs      []Ref
}

// DefaultCollections are the core record types.
var DefaultCollections = []Collection{
	{Folder: "person", Key: "person", Prefix: "PER-", Singleton: true},
	{Folder: "companies", Key: "companies", Prefix: "COMP-"},
	{Folder: "roles", Key: "roles", Prefix: "ROLE-"},
	{Folder: "achievements", Key: "achievements", Prefix: "ACH-"},
	{Folder: "skills", Key: "skills", Prefix: "SKILL-"},
	{Folder: "projects", Key: "projects", Prefix: "PRJ-"},
	{Folder: "certifications", Key: "certifications", Prefix: "CERT-"},
	{Folder: "education", Key: "education", Prefix: "EDU-"},
	{Folder: "languages", Key: "languages", Prefix: "LANG-"},
	{Folder: "resumes", Key: "resumes", Prefix: "RES-"},
}

const taxonomyFile = "taxonomy.yaml"

// LoadOptions tune loading.
type LoadOptions struct {
	Collections []Collection
}

func (o *LoadOptions) collections() []Collection {
	if o != nil && len(o.Collections) > 0 {
		return o.Collections
	}
	return DefaultCollections
}

// ---------------------------------------------------------------- helpers

func asMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func asList(v any) []any {
	l, _ := v.([]any)
	return l
}

func asStr(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	default:
		return fmt.Sprint(t)
	}
}

func asBool(v any) bool {
	b, _ := v.(bool)
	return b
}

func strList(v any) []string {
	var out []string
	for _, x := range asList(v) {
		out = append(out, asStr(x))
	}
	return out
}

func hasKey(m map[string]any, k string) bool {
	_, ok := m[k]
	return ok
}

// coll returns a collection as a map keyed by id (never nil).
func (kb KB) coll(name string) map[string]any {
	if m := asMap(kb[name]); m != nil {
		return m
	}
	return map[string]any{}
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// convertNode turns a yaml.Node into plain Go values with string map keys.
func convertNode(n *yaml.Node) any {
	switch n.Kind {
	case yaml.DocumentNode:
		if len(n.Content) == 0 {
			return nil
		}
		return convertNode(n.Content[0])
	case yaml.MappingNode:
		m := map[string]any{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			m[n.Content[i].Value] = convertNode(n.Content[i+1])
		}
		return m
	case yaml.SequenceNode:
		l := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			l = append(l, convertNode(c))
		}
		return l
	case yaml.AliasNode:
		return convertNode(n.Alias)
	}
	if n.Tag == "!!timestamp" { // keep 2022-06-15 as it was written
		return n.Value
	}
	var v any
	if err := n.Decode(&v); err != nil {
		return n.Value
	}
	return v
}

// duplicateKey reports the first mapping key written twice. yaml.Node decoding
// accepts repeats and the last value would win silently.
func duplicateKey(n *yaml.Node) error {
	if n.Kind == yaml.MappingNode {
		first := map[string]int{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i]
			if line, dup := first[k.Value]; dup {
				return fmt.Errorf("line %d: duplicate key '%s' (first on line %d)", k.Line, k.Value, line)
			}
			first[k.Value] = k.Line
		}
	}
	for _, c := range n.Content {
		if err := duplicateKey(c); err != nil {
			return err
		}
	}
	return nil
}

func readYAML(path string) (any, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	if err := duplicateKey(&doc); err != nil {
		return nil, err
	}
	return convertNode(&doc), nil
}

func isYAML(name string) bool {
	return strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml")
}

// ---------------------------------------------------------------- loading

// LoadKB loads a records directory or a single knowledge-base YAML file.
// Structural problems found while loading (file names, prefixes, duplicates)
// are returned as errors alongside the assembled KB.
func LoadKB(path string, opts *LoadOptions) (KB, []string) {
	cols := opts.collections()
	info, err := os.Stat(path)
	var kb KB
	var errs []string
	if err != nil {
		return KB{}, []string{fmt.Sprintf("%s: %v", path, err)}
	}
	if info.IsDir() {
		kb, errs = loadRecordsDir(path, cols)
	} else {
		kb, errs = loadSingleFile(path, cols)
	}
	normalize(kb)
	return kb, errs
}

func loadRecordsDir(root string, cols []Collection) (KB, []string) {
	kb := KB{}
	var errs []string
	seen := map[string]string{}
	if v, err := readYAML(filepath.Join(root, collectionsFile)); err == nil {
		kb["collections"] = normalizeCollections(v)
	} else if !os.IsNotExist(err) {
		errs = append(errs, fmt.Sprintf("%s: invalid YAML (%v)", collectionsFile, err))
	}
	if v, err := readYAML(filepath.Join(root, approvalsFile)); err == nil {
		kb["approvals"] = normalizeApprovals(v)
	} else if !os.IsNotExist(err) {
		errs = append(errs, fmt.Sprintf("%s: invalid YAML (%v)", approvalsFile, err))
	}
	cols, declErrs := withDeclared(cols, kb["collections"])
	errs = append(errs, declErrs...)
	byFolder := map[string]Collection{}
	var folders []string
	for _, c := range cols {
		byFolder[c.Folder] = c
		folders = append(folders, c.Folder)
	}
	entries, _ := os.ReadDir(root)
	names := make([]string, 0, len(entries))
	isDir := map[string]bool{}
	for _, e := range entries {
		names = append(names, e.Name())
		isDir[e.Name()] = e.IsDir()
	}
	sort.Strings(names)
	for _, name := range names {
		if strings.HasPrefix(name, ".") {
			continue
		}
		if !isDir[name] && (name == collectionsFile || name == approvalsFile) {
			continue
		}
		full := filepath.Join(root, name)
		if !isDir[name] && name == taxonomyFile {
			v, err := readYAML(full)
			if err != nil {
				errs = append(errs, fmt.Sprintf("%s: invalid YAML (%v)", taxonomyFile, err))
				continue
			}
			kb["taxonomy"] = v
			continue
		}
		spec, ok := byFolder[name]
		if !isDir[name] || !ok {
			errs = append(errs, fmt.Sprintf("%s: unexpected entry (expected one of %s, %s, %s or %s)", name, strings.Join(folders, ", "), taxonomyFile, collectionsFile, approvalsFile))
			continue
		}
		files, _ := os.ReadDir(full)
		fnames := make([]string, 0, len(files))
		for _, f := range files {
			fnames = append(fnames, f.Name())
		}
		sort.Strings(fnames)
		for _, fn := range fnames {
			if strings.HasPrefix(fn, ".") {
				continue
			}
			where := name + "/" + fn
			fi, _ := os.Stat(filepath.Join(full, fn))
			if !isYAML(fn) || fi == nil || fi.IsDir() {
				errs = append(errs, where+": not a YAML record file")
				continue
			}
			v, err := readYAML(filepath.Join(full, fn))
			if err != nil {
				errs = append(errs, fmt.Sprintf("%s: invalid YAML (%v)", where, err))
				continue
			}
			rec := asMap(v)
			if rec == nil {
				errs = append(errs, where+": record must be a YAML mapping")
				continue
			}
			rid, ridIsStr := rec["id"].(string)
			stem := strings.TrimSuffix(strings.TrimSuffix(fn, ".yaml"), ".yml")
			if rec["id"] != stem {
				errs = append(errs, fmt.Sprintf("%s: file name '%s' does not match id '%s'", where, stem, pyRepr(rec["id"])))
			}
			if !ridIsStr || !strings.HasPrefix(rid, spec.Prefix) {
				errs = append(errs, fmt.Sprintf("%s: id '%s' must start with '%s' for folder %s/", where, pyRepr(rec["id"]), spec.Prefix, name))
			}
			if ridIsStr {
				if prev, dup := seen[rid]; dup {
					errs = append(errs, fmt.Sprintf("%s: duplicate id '%s' (also in %s)", where, rid, prev))
				}
				seen[rid] = where
			}
			if spec.Singleton {
				if _, exists := kb[spec.Key]; exists {
					errs = append(errs, fmt.Sprintf("%s: more than one %s record", where, spec.Key))
				}
				kb[spec.Key] = rec
			} else {
				m := asMap(kb[spec.Key])
				if m == nil {
					m = map[string]any{}
					kb[spec.Key] = m
				}
				key := stem
				if ridIsStr {
					key = rid
				}
				m[key] = rec
			}
		}
	}
	for _, c := range cols {
		if c.Singleton {
			if _, ok := kb[c.Key]; !ok {
				errs = append(errs, fmt.Sprintf("%s/: no %s record found", c.Folder, c.Key))
			}
		}
	}
	return kb, errs
}

// pyRepr mimics how the old messages printed missing ids; kept simple.
func pyRepr(v any) string {
	if v == nil {
		return "None"
	}
	return asStr(v)
}

func loadSingleFile(path string, cols []Collection) (KB, []string) {
	var errs []string
	v, err := readYAML(path)
	if err != nil {
		return KB{}, []string{fmt.Sprintf("%s: invalid YAML (%v)", path, err)}
	}
	if v == nil {
		v = map[string]any{}
	}
	kb := KB(asMap(v))
	if kb == nil {
		return KB{}, []string{fmt.Sprintf("%s: expected a WorkgraphKnowledgeBase mapping", path)}
	}
	cols, declErrs := withDeclared(cols, kb["collections"])
	errs = append(errs, declErrs...)
	seen := map[string]string{}
	for _, c := range cols {
		if !c.Singleton {
			continue
		}
		p, present := kb[c.Key]
		if pm := asMap(p); pm != nil {
			rid, ok := pm["id"].(string)
			if !ok || !strings.HasPrefix(rid, c.Prefix) {
				errs = append(errs, fmt.Sprintf("%s: id '%s' must start with '%s'", c.Key, pyRepr(pm["id"]), c.Prefix))
			} else {
				seen[rid] = c.Key
			}
		} else if !present || p == nil {
			errs = append(errs, c.Key+": missing")
		}
	}
	for _, c := range cols {
		if c.Singleton {
			continue
		}
		coll := c.Key
		items, present := kb[coll]
		if !present || items == nil {
			continue
		}
		if l, isList := items.([]any); isList {
			counts := map[string]int{}
			for _, r := range l {
				if rm := asMap(r); rm != nil {
					if id, ok := rm["id"].(string); ok {
						counts[id]++
					}
				}
			}
			var dups []string
			for id, n := range counts {
				if n > 1 {
					dups = append(dups, id)
				}
			}
			sort.Strings(dups)
			for _, id := range dups {
				errs = append(errs, fmt.Sprintf("%s: duplicate id '%s'", coll, id))
			}
			m := map[string]any{}
			for _, r := range l {
				if rm := asMap(r); rm != nil {
					m[asStr(rm["id"])] = rm
				}
			}
			kb[coll] = m
			items = m
		}
		im := asMap(items)
		if im == nil {
			errs = append(errs, coll+": must be a mapping keyed by id")
			kb[coll] = map[string]any{}
			continue
		}
		for _, key := range sortedKeys(im) {
			rec := asMap(im[key])
			if rec == nil {
				errs = append(errs, fmt.Sprintf("%s/%s: record must be a mapping", coll, key))
				continue
			}
			if asStr(rec["id"]) != key || rec["id"] == nil {
				errs = append(errs, fmt.Sprintf("%s/%s: key does not match id '%s'", coll, key, pyRepr(rec["id"])))
			}
			if !strings.HasPrefix(key, c.Prefix) {
				errs = append(errs, fmt.Sprintf("%s/%s: id must start with '%s'", coll, key, c.Prefix))
			}
			if prev, dup := seen[key]; dup {
				errs = append(errs, fmt.Sprintf("%s/%s: duplicate id '%s' (also in %s)", coll, key, key, prev))
			}
			seen[key] = coll + "/" + key
		}
	}
	return kb, errs
}

// normalizeTaxonomy accepts a 'taxonomy:' wrapper, plain-string entries and {value: label} mappings.
func normalizeTaxonomy(tax any) any {
	if m := asMap(tax); m != nil && len(m) == 1 {
		if inner, ok := m["taxonomy"]; ok {
			tax = inner
		}
	}
	m := asMap(tax)
	if m == nil {
		return tax
	}
	out := map[string]any{}
	for key, lst := range m {
		if lm := asMap(lst); lm != nil { // {value: label}
			var l []any
			for _, k := range sortedKeys(lm) {
				e := map[string]any{"value": k}
				if asBool(lm[k]) || asStr(lm[k]) != "" {
					if lm[k] != nil && lm[k] != false {
						e["label"] = lm[k]
					}
				}
				l = append(l, e)
			}
			lst = l
		}
		if l, ok := lst.([]any); ok {
			nl := make([]any, 0, len(l))
			for _, v := range l {
				if s, ok := v.(string); ok {
					nl = append(nl, map[string]any{"value": s})
				} else {
					nl = append(nl, v)
				}
			}
			lst = nl
		}
		out[key] = lst
	}
	return out
}

// yearsToStrings accepts an unquoted year (start_date: 2022), which YAML reads as a number.
func yearsToStrings(kb KB) {
	for _, coll := range []string{"roles", "projects", "certifications", "education"} {
		for _, r := range kb.coll(coll) {
			rec := asMap(r)
			for _, f := range []string{"start_date", "end_date", "issued_date", "expires_date"} {
				if y, ok := rec[f].(int); ok && y >= 1000 && y <= 9999 {
					rec[f] = fmt.Sprint(y)
				}
			}
		}
	}
}

func normalize(kb KB) {
	if t, ok := kb["taxonomy"]; ok {
		kb["taxonomy"] = normalizeTaxonomy(t)
	}
	if v, ok := kb["approvals"]; ok {
		kb["approvals"] = normalizeApprovals(v)
	}
	yearsToStrings(kb)
	for _, r := range kb.coll("roles") {
		rm := asMap(r)
		if rm == nil {
			continue
		}
		if l, ok := rm["alt_titles"].([]any); ok {
			nl := make([]any, 0, len(l))
			for _, t := range l {
				if s, ok := t.(string); ok {
					nl = append(nl, map[string]any{"title": s})
				} else {
					nl = append(nl, t)
				}
			}
			rm["alt_titles"] = nl
		}
	}
}
