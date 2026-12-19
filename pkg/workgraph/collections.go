package workgraph

import (
	"fmt"
	"regexp"
)

//go:generate go run ../../internal/genrefs ../../schema/workgraph.yaml refs_gen.go

// Ref names a field that holds the id (or a list of ids) of records in another collection.
// Inside is set when the field belongs to the inlined objects of another field.
type Ref struct {
	Inside string
	Field  string
	Target string // collection key
}

const collectionsFile = "collections.yaml"

var (
	folderName = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	idPrefix   = regexp.MustCompile(`^[A-Z][A-Z0-9]*-$`)
)

// refs returns the collection's reference fields: those in the schema, then its own.
func (c Collection) refs() []Ref {
	return append(append([]Ref{}, schemaRefs[c.Key]...), c.Refs...)
}

// Collections returns every record type in use for a loaded knowledge base: the
// core ones (or opts.Collections), then those declared in collections.yaml.
func (kb KB) Collections(opts *LoadOptions) []Collection {
	cols, _ := withDeclared(opts.collections(), kb["collections"])
	return cols
}

// normalizeCollections accepts a 'collections:' wrapper, as taxonomy.yaml does.
func normalizeCollections(v any) any {
	if m := asMap(v); len(m) == 1 && hasKey(m, "collections") {
		return m["collections"]
	}
	return v
}

// withDeclared appends the declared collections to base and reports those it cannot use.
func withDeclared(base []Collection, declared any) ([]Collection, []string) {
	cols := append([]Collection{}, base...)
	if declared == nil {
		return cols, nil
	}
	list, ok := declared.([]any)
	if !ok {
		return cols, []string{"collections: must be a list of {folder, prefix, refs}"}
	}
	var errs []string
	taken := map[string]bool{"taxonomy": true, "collections": true, "approvals": true}
	for _, c := range cols {
		taken[c.Folder], taken[c.Key], taken[c.Prefix] = true, true, true
	}
	for i, d := range list {
		m := asMap(d)
		c := Collection{Folder: asStr(m["folder"]), Key: asStr(m["folder"]), Prefix: asStr(m["prefix"])}
		where := fmt.Sprintf("collections[%d]", i)
		switch {
		case !folderName.MatchString(c.Folder):
			errs = append(errs, fmt.Sprintf("%s: folder '%s' must be a lowercase name", where, c.Folder))
			continue
		case !idPrefix.MatchString(c.Prefix):
			errs = append(errs, fmt.Sprintf("%s: prefix '%s' must be uppercase and end in a hyphen, e.g. PUB-", where, c.Prefix))
			continue
		case taken[c.Folder] || taken[c.Prefix]:
			errs = append(errs, fmt.Sprintf("%s: folder '%s' or prefix '%s' is already in use", where, c.Folder, c.Prefix))
			continue
		}
		taken[c.Folder], taken[c.Prefix] = true, true
		for _, r := range asList(m["refs"]) {
			rm := asMap(r)
			c.Refs = append(c.Refs, Ref{Field: asStr(rm["field"]), Target: asStr(rm["target"])})
		}
		cols = append(cols, c)
	}
	keys := map[string]bool{}
	for _, c := range cols {
		keys[c.Key] = true
	}
	for _, c := range cols[len(base):] {
		for _, r := range c.Refs {
			if r.Field == "" || !keys[r.Target] {
				errs = append(errs, fmt.Sprintf("collections/%s: ref field '%s' has unknown target '%s'", c.Folder, r.Field, r.Target))
			}
		}
	}
	return cols, errs
}

// records returns a collection's records keyed by id, for singletons too.
func (kb KB) records(c Collection) map[string]any {
	if !c.Singleton {
		return kb.coll(c.Key)
	}
	if p := asMap(kb[c.Key]); p != nil {
		return map[string]any{asStr(p["id"]): p}
	}
	return map[string]any{}
}

// formerIDs maps every former id to the record that now has it.
func (kb KB) formerIDs(cols []Collection) map[string]string {
	out := map[string]string{}
	for _, c := range cols {
		recs := kb.records(c)
		for _, id := range sortedKeys(recs) {
			for _, old := range strList(asMap(recs[id])["former_ids"]) {
				out[old] = id
			}
		}
	}
	return out
}

// idHint says where an unknown id went, or which known id it looks like.
func idHint(former map[string]string, id string, known []string) string {
	if now := former[id]; now != "" {
		return fmt.Sprintf(" (renamed to '%s')", now)
	}
	return didYouMean(id, known)
}

// refChecks looks up every reference, and checks that a former id names one record only.
func refChecks(kb KB, errs *[]string, cols []Collection) {
	former := kb.formerIDs(cols)
	live := map[string]string{}
	for _, c := range cols {
		for id := range kb.records(c) {
			live[id] = c.Key
		}
	}
	ids := map[string][]string{}
	for _, c := range cols {
		ids[c.Key] = sortedKeys(kb.records(c))
	}
	unreadable := unreadableIDs(*errs)
	claimed := map[string]string{}
	for _, c := range cols {
		recs := kb.records(c)
		for _, id := range sortedKeys(recs) {
			rec := asMap(recs[id])
			where := c.Key + "/" + id
			for _, r := range c.refs() {
				check := func(at string, value any) {
					values, isList := value.([]any)
					if !isList && value != nil {
						values = []any{value}
					}
					for _, v := range values {
						if s := asStr(v); live[s] != r.Target && !unreadable[s] {
							*errs = append(*errs, fmt.Sprintf("%s.%s: '%s' is not a known %s id%s", at, r.Field, s, label(r.Target), idHint(former, s, ids[r.Target])))
						}
					}
				}
				if r.Inside == "" {
					check(where, rec[r.Field])
					continue
				}
				for i, o := range asList(rec[r.Inside]) {
					check(fmt.Sprintf("%s.%s[%d]", where, r.Inside, i), asMap(o)[r.Field])
				}
			}
			for _, old := range strList(rec["former_ids"]) {
				if live[old] != "" {
					*errs = append(*errs, fmt.Sprintf("%s: former id '%s' is the id of a record", where, old))
				}
				if prev := claimed[old]; prev != "" {
					*errs = append(*errs, fmt.Sprintf("%s: former id '%s' is already listed in %s", where, old, prev))
				}
				claimed[old] = where
			}
		}
	}
}
