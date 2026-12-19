package workgraph

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func readAll(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		rel, _ := filepath.Rel(root, p)
		out[rel] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func mustRename(t *testing.T, path, from, to string) *RenameResult {
	t.Helper()
	res, err := Rename(path, from, to, false)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// Both layouts: the record, its file and all references move; everything else keeps its bytes.
func TestRenameBothLayouts(t *testing.T) {
	const from, to = "ROLE-northwind-fde", "ROLE-northwind-engineer"
	d := copyExample(t)
	os.Chmod(filepath.Join(d, "roles", from+".yaml"), 0o600)
	before := readAll(t, d)
	if res := mustRename(t, d, from, to); res.Refs != 3 || len(res.Files) != 4 {
		t.Fatalf("got %+v", res)
	}
	after := readAll(t, d)
	for name, old := range before {
		want := strings.ReplaceAll(old, from, to)
		if name == "roles/"+from+".yaml" {
			want = strings.Replace(want, "id: "+to+"\n", "id: "+to+"\nformer_ids: ["+from+"]\n", 1)
			name = "roles/" + to + ".yaml"
		}
		if after[name] != want {
			t.Errorf("%s:\n%s\nwant:\n%s", name, after[name], want)
		}
	}
	if len(after) != len(before) {
		t.Errorf("%d files became %d", len(before), len(after))
	}
	if fi, _ := os.Stat(filepath.Join(d, "roles", to+".yaml")); fi.Mode().Perm() != 0o600 {
		t.Errorf("file mode became %v", fi.Mode().Perm())
	}

	single := filepath.Join(t.TempDir(), "kb.yaml")
	b, _ := os.ReadFile(exFile)
	os.WriteFile(single, b, 0o644)
	mustRename(t, single, from, to)
	if a, b := mustKB(t, d), mustKB(t, single); !reflect.DeepEqual(a, b) {
		t.Error("the two layouts differ after the same rename")
	}
}

func TestRenameKeepsHistoryAndCanGoBack(t *testing.T) {
	d := copyExample(t)
	ids := func(id string) []string {
		return strList(asMap(mustKB(t, d).coll("skills")[id])["former_ids"])
	}
	mustRename(t, d, "SKILL-dbt", "SKILL-b")
	mustRename(t, d, "SKILL-b", "SKILL-c")
	if got := ids("SKILL-c"); !reflect.DeepEqual(got, []string{"SKILL-b", "SKILL-dbt"}) {
		t.Fatalf("got %v", got)
	}
	mustRename(t, d, "SKILL-c", "SKILL-dbt")
	if got := ids("SKILL-dbt"); !reflect.DeepEqual(got, []string{"SKILL-b", "SKILL-c"}) {
		t.Fatalf("after going back: %v", got)
	}
}

// Comments, quotes, flow style, block lists and non-ASCII text stay as written.
func TestRenameAwkwardYAML(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"comment and quotes": {
			"# SKILL-sql note\nname: SQL\nid: \"SKILL-sql\" # key\ncategory: language",
			"# SKILL-sql note\nname: SQL\nid: \"SKILL-query\" # key\nformer_ids: [SKILL-sql]\ncategory: language"},
		"id on the last line": {
			"name: SQL\ncategory: language\nid: SKILL-sql",
			"name: SQL\ncategory: language\nid: SKILL-query\nformer_ids: [SKILL-sql]"},
		"flow": {
			"{name: \"Sequël\", category: language, id: SKILL-sql}\n",
			"{name: \"Sequël\", category: language, former_ids: [SKILL-sql], id: SKILL-query}\n"},
		"block list": {
			"id: SKILL-sql\nformer_ids:\n  - SKILL-a\nname: SQL\ncategory: language\n",
			"id: SKILL-query\nformer_ids:\n  - SKILL-sql\n  - SKILL-a\nname: SQL\ncategory: language\n"},
		"empty list": {
			"id: SKILL-sql\nformer_ids: []\nname: SQL\ncategory: language\n",
			"id: SKILL-query\nformer_ids: [SKILL-sql]\nname: SQL\ncategory: language\n"},
		"windows line ends": {
			"id: SKILL-sql\r\nname: SQL\r\ncategory: language\r\n",
			"id: SKILL-query\r\nformer_ids: [SKILL-sql]\r\nname: SQL\r\ncategory: language\r\n"},
	} {
		t.Run(name, func(t *testing.T) {
			d := copyExample(t)
			os.WriteFile(filepath.Join(d, "skills", "SKILL-sql.yaml"), []byte(tc.in), 0o644)
			res := mustRename(t, d, "SKILL-sql", "SKILL-query")
			if got := readAll(t, d)["skills/SKILL-query.yaml"]; got != tc.want {
				t.Errorf("got:\n%q\nwant:\n%q", got, tc.want)
			}
			if name == "comment and quotes" && (len(res.Mentions) != 1 || !strings.HasSuffix(res.Mentions[0], "SKILL-query.yaml:1")) {
				t.Errorf("the comment should be reported: %v", res.Mentions)
			}
		})
	}
}

// A refused or dry-run rename leaves every file as it was.
func TestRenameWritesNothingWhenRefused(t *testing.T) {
	d := copyExample(t)
	mustRename(t, d, "SKILL-dbt", "SKILL-dbt-core")
	before := readAll(t, d)
	for _, tc := range [][3]string{
		{"SKILL-nope", "SKILL-x", "not a known id"},
		{"SKILL-dbt", "SKILL-x", "renamed to 'SKILL-dbt-core'"},
		{"SKILL-sql", "SKILL-python", "already the id"},
		{"SKILL-sql", "SKILL-dbt", "former id of 'SKILL-dbt-core'"},
		{"SKILL-sql", "ROLE-sql", "must be 'SKILL-'"},
		{"SKILL-sql", "SKILL-Bad_Slug", "must be 'SKILL-'"},
	} {
		if _, err := Rename(d, tc[0], tc[1], false); err == nil || !strings.Contains(err.Error(), tc[2]) {
			t.Errorf("%s -> %s: got %v, want %q", tc[0], tc[1], err, tc[2])
		}
	}
	if res, err := Rename(d, "SKILL-sql", "SKILL-query", true); err != nil || len(res.Files) != 3 {
		t.Errorf("dry run: %+v %v", res, err)
	}
	if !reflect.DeepEqual(before, readAll(t, d)) {
		t.Fatal("files changed")
	}
	p := filepath.Join(d, "achievements", "ACH-prj-orbit-cli.yaml")
	os.WriteFile(p, []byte(strings.Replace(before["achievements/ACH-prj-orbit-cli.yaml"], "- SKILL-python", "- &py SKILL-python\n- *py", 1)), 0o644)
	before = readAll(t, d)
	if _, err := Rename(d, "SKILL-python", "SKILL-py", false); err == nil || !strings.Contains(err.Error(), "ACH-prj-orbit-cli.yaml") {
		t.Errorf("anchors should be refused by file and line, got %v", err)
	}
	if !reflect.DeepEqual(before, readAll(t, d)) {
		t.Fatal("files changed")
	}
}

func TestFormerIDChecks(t *testing.T) {
	d := copyExample(t)
	setField(t, d, "skills", "SKILL-sql", "former_ids", []any{"SKILL-old"})
	setField(t, d, "achievements", "ACH-prj-orbit-cli", "skills", []any{"SKILL-old"})
	wantError(t, d, "achievements/ACH-prj-orbit-cli.skills", "SKILL-old", "renamed to 'SKILL-sql'")

	d = copyExample(t)
	setField(t, d, "skills", "SKILL-sql", "former_ids", []any{"SKILL-python", "SKILL-old"})
	setField(t, d, "skills", "SKILL-dbt", "former_ids", []any{"SKILL-old"})
	wantError(t, d, "skills/SKILL-sql", "'SKILL-python' is the id of a record")
	wantError(t, d, "'SKILL-old' is already listed in skills/SKILL-dbt")

	d = copyExample(t)
	mustRename(t, d, "RES-fde-ai", "RES-fde")
	if _, err := Resolve(mustKB(t, d), "RES-fde-ai", "", nil); err == nil || !strings.Contains(err.Error(), "renamed to 'RES-fde'") {
		t.Errorf("got %v", err)
	}
}
