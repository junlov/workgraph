package workgraph

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const talks = `- folder: talks
  prefix: TALK-
  refs:
    - {field: role, target: roles}
    - {field: skills, target: skills}
    - {field: follows, target: talks}
`

func withTalks(t *testing.T, declared string) string {
	t.Helper()
	d := copyExample(t)
	if err := os.WriteFile(filepath.Join(d, "collections.yaml"), []byte(declared), 0o644); err != nil {
		t.Fatal(err)
	}
	writeRecord(t, d, "talks", "TALK-one", "title: One\nrole: ROLE-northwind-fde\nskills: [SKILL-sql]\n")
	writeRecord(t, d, "talks", "TALK-two", "title: Two\nfollows: TALK-one\n")
	return d
}

func TestDeclaredCollections(t *testing.T) {
	for name, text := range map[string]string{"list": talks, "wrapped": "collections:\n" + talks} {
		t.Run(name, func(t *testing.T) {
			d := withTalks(t, text)
			kb := mustKB(t, d)
			if len(kb.coll("talks")) != 2 {
				t.Fatal("talks not loaded")
			}
			single := filepath.Join(t.TempDir(), "kb.yaml")
			if err := WriteAssembled(kb, single); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(kb, mustKB(t, single)) {
				t.Error("the single-file layout differs")
			}
			// Renames follow declared references, in both directions.
			for _, p := range []string{d, single} {
				mustRename(t, p, "ROLE-northwind-fde", "ROLE-x")
				mustRename(t, p, "TALK-one", "TALK-first")
				kb := mustKB(t, p)
				if asMap(kb.coll("talks")["TALK-first"])["role"] != "ROLE-x" || asMap(kb.coll("talks")["TALK-two"])["follows"] != "TALK-first" {
					t.Errorf("%s: references not renamed: %v", p, kb.coll("talks"))
				}
			}
		})
	}
	d := withTalks(t, talks)
	setField(t, d, "talks", "TALK-one", "skills", []any{"SKILL-nope"})
	setField(t, d, "talks", "TALK-two", "follows", "ROLE-northwind-fde")
	wantError(t, d, "talks/TALK-one.skills", "SKILL-nope")
	wantError(t, d, "talks/TALK-two.follows", "ROLE-northwind-fde", "not a known talk id")
}

func TestBadCollectionDeclarations(t *testing.T) {
	for text, want := range map[string]string{
		"- {folder: talks, prefix: talk}\n":                                       "must be uppercase",
		"- {folder: Talks, prefix: TALK-}\n":                                      "must be a lowercase name",
		"- {folder: roles, prefix: TALK-}\n":                                      "already in use",
		"- {folder: talks, prefix: ROLE-}\n":                                      "already in use",
		"- {folder: taxonomy, prefix: TAX-}\n":                                    "already in use",
		"- {folder: talks, prefix: TALK-, refs: [{field: a, target: nowhere}]}\n": "unknown target 'nowhere'",
		"- {folder: talks, prefix: TALK-, reffs: []}\n":                           "reffs",
		"folder: talks\n":                                                         "must be a list",
		"- {folder: talks, prefix: TALK-}\n- {folder: talks, prefix: TALK-}\n":    "already in use",
		"- {folder: talks, folder: other, prefix: TALK-}\n":                       "duplicate key",
	} {
		d := copyExample(t)
		os.WriteFile(filepath.Join(d, "collections.yaml"), []byte(text), 0o644)
		wantError(t, d, want)
	}
	d := copyExample(t)
	os.WriteFile(filepath.Join(d, "collections.yaml"), []byte("# none yet\n"), 0o644)
	if errs := errorsFor(d); len(errs) != 0 {
		t.Errorf("an empty file should pass: %v", errs)
	}
}

// Every reference field in the schema is checked: break each one in turn.
func TestEverySchemaReferenceIsChecked(t *testing.T) {
	src := mustKB(t, exDir)
	for _, c := range DefaultCollections {
		for _, r := range schemaRefs[c.Key] {
			d := copyExample(t)
			id := sortedKeys(src.coll(c.Key))[0]
			var v any = "NOPE-x"
			if strings.HasSuffix(r.Field, "s") || r.Field == "education" {
				v = []any{"NOPE-x"}
			}
			if r.Inside != "" {
				setField(t, d, c.Key, id, r.Inside, []any{map[string]any{"id": "x", "text": "x", r.Field: []any{"NOPE-x"}}})
				wantError(t, d, c.Key+"/"+id+"."+r.Inside+"[0]."+r.Field, "NOPE-x")
				continue
			}
			setField(t, d, c.Key, id, r.Field, v)
			wantError(t, d, c.Key+"/"+id+"."+r.Field, "NOPE-x")
		}
	}
}

// The hand-written Go types must keep up with the LinkML schema.
func TestGoTypesMatchSchema(t *testing.T) {
	b, err := os.ReadFile("../../schema/workgraph.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Classes map[string]struct {
			Slots      []string       `yaml:"slots"`
			Attributes map[string]any `yaml:"attributes"`
		} `yaml:"classes"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	for class, typ := range map[string]reflect.Type{"Role": reflect.TypeOf(Role{}), "AltTitle": reflect.TypeOf(AltTitle{})} {
		want := append(sortedKeys(doc.Classes[class].Attributes), doc.Classes[class].Slots...)
		var got []string
		for i := range typ.NumField() {
			got = append(got, strings.Split(typ.Field(i).Tag.Get("yaml"), ",")[0])
		}
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%s: Go has %v, schema has %v", class, got, want)
		}
	}
	root := doc.Classes["WorkgraphKnowledgeBase"].Attributes
	for _, c := range DefaultCollections {
		if root[c.Key] == nil {
			t.Errorf("collection %s is not in the schema", c.Key)
		}
		delete(root, c.Key)
	}
	if got := sortedKeys(root); !slices.Equal(got, []string{"approvals", "collections", "taxonomy"}) {
		t.Errorf("schema collections missing from DefaultCollections: %v", got)
	}
}

func TestUnquotedYear(t *testing.T) {
	d := copyExample(t)
	setField(t, d, "roles", "ROLE-contoso-integration", "start_date", 2022)
	setField(t, d, "education", "EDU-example-state-university", "end_date", 2015)
	if got := asMap(mustKB(t, d).coll("roles")["ROLE-contoso-integration"])["start_date"]; got != "2022" {
		t.Errorf("got %#v", got)
	}
	setField(t, d, "roles", "ROLE-contoso-integration", "start_date", 22)
	wantError(t, d, "start_date")
}
