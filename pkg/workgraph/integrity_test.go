package workgraph

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These tests cover knowledge bases that fit the JSON Schema but are wrong as a whole:
// each one starts from the valid example and breaks one thing.

func writeRecord(t *testing.T, root, folder, id, body string) {
	t.Helper()
	dir := filepath.Join(root, folder)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, id+".yaml"), []byte("id: "+id+"\n"+body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func setField(t *testing.T, root, folder, id, key string, value any) {
	t.Helper()
	editYAML(t, filepath.Join(root, folder, id+".yaml"), func(m map[string]any) { m[key] = value })
}

func wantError(t *testing.T, path string, parts ...string) {
	t.Helper()
	errs := errorsFor(path)
	for _, e := range errs {
		ok := true
		for _, p := range parts {
			ok = ok && strings.Contains(e, p)
		}
		if ok {
			return
		}
	}
	t.Errorf("no error containing %q; got %v", parts, errs)
}

func leftOutReason(m Manifest, id string) string {
	for _, l := range m.LeftOut {
		if l.ID == id {
			return l.Reason
		}
	}
	return ""
}

// addChildRole puts a sub-role under the Northwind role and moves the dbt achievement to it.
func addChildRole(t *testing.T, root, extra string) {
	t.Helper()
	writeRecord(t, root, "roles", "ROLE-northwind-sub", `title: Data Engineer
company: COMP-northwind-labs
parent_role: ROLE-northwind-fde
start_date: 2025-03
end_date: 2025-06
`+extra)
	setField(t, root, "achievements", "ACH-northwind-dbt-pipeline", "role", "ROLE-northwind-sub")
}

// A child role's bullets print under its parent's company, so the companies must match.
func TestChildRoleMustShareParentCompany(t *testing.T) {
	d := copyExample(t)
	addChildRole(t, d, "")
	if errs := errorsFor(d); len(errs) != 0 {
		t.Fatalf("same company should pass: %v", errs)
	}
	setField(t, d, "roles", "ROLE-northwind-sub", "company", "COMP-contoso-consulting")
	wantError(t, d, "roles/ROLE-northwind-sub", "COMP-contoso-consulting", "COMP-northwind-labs")
}

// Resume filters apply to a child role's bullets; hide only drops the child's own entry.
func TestChildRoleFilters(t *testing.T) {
	const ach = "ACH-northwind-dbt-pipeline"
	for name, tc := range map[string]struct {
		child   string
		printed bool
	}{
		"plain":               {"", true},
		"hidden":              {"hide: true\n", true},
		"excluded kind":       {"kind: independent_consulting\n", false},
		"hidden and excluded": {"hide: true\nkind: independent_consulting\n", false},
		"other focus":         {"show_on: [enterprise_erp_sa]\n", false},
	} {
		t.Run(name, func(t *testing.T) {
			d := copyExample(t)
			addChildRole(t, d, tc.child)
			setField(t, d, "resumes", "RES-fde-ai", "exclude_role_kinds", []any{"independent_consulting"})
			m := manifestFor(t, mustKB(t, d), "RES-fde-ai")
			if got := containsStr(m.Included["achievements"], ach); got != tc.printed {
				t.Errorf("achievement printed = %v, want %v", got, tc.printed)
			}
			if got := containsStr(m.Included["roles"], "ROLE-northwind-sub"); got != tc.printed {
				t.Errorf("child role included = %v, want %v", got, tc.printed)
			}
		})
	}
}

// Every role, achievement, project, certification and education record is either
// included or left out with a reason, never both and never neither.
func TestManifestAccountsForEveryRecord(t *testing.T) {
	cases := map[string]func(d string){
		"example":       func(string) {},
		"child role":    func(d string) { addChildRole(t, d, "") },
		"hidden child":  func(d string) { addChildRole(t, d, "hide: true\n") },
		"hidden parent": func(d string) { addChildRole(t, d, ""); setField(t, d, "roles", "ROLE-northwind-fde", "hide", true) },
		"child without bullets": func(d string) {
			addChildRole(t, d, "")
			setField(t, d, "achievements", "ACH-northwind-dbt-pipeline", "role", "ROLE-northwind-fde")
		},
		"hidden project": func(d string) { setField(t, d, "projects", "PRJ-orbit-cli", "hide", true) },
		"listed roles": func(d string) {
			addChildRole(t, d, "")
			setField(t, d, "resumes", "RES-fde-ai", "roles", []any{"ROLE-northwind-fde"})
		},
		"listed child only": func(d string) {
			addChildRole(t, d, "")
			setField(t, d, "resumes", "RES-fde-ai", "roles", []any{"ROLE-northwind-sub"})
		},
		"everything listed empty": func(d string) {
			for _, k := range []string{"roles", "achievements", "projects", "certifications", "education"} {
				setField(t, d, "resumes", "RES-fde-ai", k, []any{})
			}
		},
	}
	for name, breakIt := range cases {
		t.Run(name, func(t *testing.T) {
			d := copyExample(t)
			breakIt(d)
			kb := mustKB(t, d)
			for _, resume := range resumeIDs(kb) {
				m := manifestFor(t, kb, resume)
				for _, coll := range []string{"roles", "achievements", "projects", "certifications", "education"} {
					for _, id := range sortedKeys(kb.coll(coll)) {
						in, reason := containsStr(m.Included[coll], id), leftOutReason(m, id)
						if in == (reason != "") {
							t.Errorf("%s: %s included=%v, left-out reason=%q", resume, id, in, reason)
						}
					}
				}
			}
		})
	}
}

// Absent means "use the default"; an empty list means "none".
func TestEmptyResumeListMeansNone(t *testing.T) {
	d := copyExample(t)
	for _, k := range []string{"roles", "projects", "certifications", "education", "skills"} {
		setField(t, d, "resumes", "RES-fde-ai", k, []any{})
	}
	res, err := Resolve(mustKB(t, d), "RES-fde-ai", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	for k, n := range map[string]int{"roles": len(res.Experience), "projects": len(res.Projects),
		"certifications": len(res.Certifications), "education": len(res.Education), "skills": len(res.Skills)} {
		if n != 0 {
			t.Errorf("%s: [] printed %d entries", k, n)
		}
	}
}

// A hidden skill stays out of the manifest even when a printed achievement or project uses it.
func TestHiddenSkillUsedByPrintedRecord(t *testing.T) {
	hideEverywhere := copyExample(t)
	setField(t, hideEverywhere, "skills", "SKILL-python", "hide", true)
	hideHere := copyExample(t)
	setField(t, hideHere, "resumes", "RES-fde-ai", "hide_skills", []any{"SKILL-python"})
	for name, d := range map[string]string{"hide": hideEverywhere, "hide_skills": hideHere} {
		setField(t, d, "projects", "PRJ-orbit-cli", "skills", []any{"SKILL-python"})
		m := manifestFor(t, mustKB(t, d), "RES-fde-ai")
		if !containsStr(m.Included["achievements"], "ACH-northwind-mcp-server") {
			t.Fatalf("%s: the achievement should still print", name)
		}
		if containsStr(m.Included["skills"], "SKILL-python") {
			t.Errorf("%s: hidden skill listed as included", name)
		}
	}
}

func TestDuplicateYAMLKeyIsAnError(t *testing.T) {
	d := copyExample(t)
	p := filepath.Join(d, "roles", "ROLE-northwind-fde.yaml")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, append(b, []byte("title: Something Else\n")...), 0o644)
	wantError(t, d, "ROLE-northwind-fde.yaml", "duplicate key 'title'")

	single := filepath.Join(t.TempDir(), "kb.yaml")
	b, _ = os.ReadFile(exFile)
	os.WriteFile(single, append(b, []byte("\nperson: {}\n")...), 0o644)
	wantError(t, single, "duplicate key 'person'")
}

func TestDatesInOrder(t *testing.T) {
	for _, tc := range []struct {
		folder, id, startKey, endKey, start, end string
		ok                                       bool
	}{
		{"roles", "ROLE-contoso-integration", "start_date", "end_date", "2022-06", "2019-02", false},
		{"roles", "ROLE-contoso-integration", "start_date", "end_date", "2022-06", "2021", false},
		{"roles", "ROLE-contoso-integration", "start_date", "end_date", "2022-06", "2022", true}, // year only: not known to be earlier
		{"roles", "ROLE-contoso-integration", "start_date", "end_date", "2022", "2022-01", true},
		{"roles", "ROLE-contoso-integration", "start_date", "end_date", "2022-06", "2022-06", true},
		{"roles", "ROLE-contoso-integration", "start_date", "end_date", "2022-06", "present", true},
		{"projects", "PRJ-orbit-cli", "start_date", "end_date", "2024-02", "2023-02", false},
		{"certifications", "CERT-example-old-cert", "issued_date", "expires_date", "2018-01", "2017-01", false},
	} {
		d := copyExample(t)
		setField(t, d, tc.folder, tc.id, tc.startKey, tc.start)
		setField(t, d, tc.folder, tc.id, tc.endKey, tc.end)
		if tc.ok {
			if errs := errorsFor(d); len(errs) != 0 {
				t.Errorf("%s %s..%s should pass: %v", tc.id, tc.start, tc.end, errs)
			}
			continue
		}
		wantError(t, d, tc.folder+"/"+tc.id, tc.endKey, "before", tc.startKey)
	}
}

// Bullet tags are free text, so a tag that matches no focus is a warning, not an error.
func TestUnmatchedBulletTagWarns(t *testing.T) {
	d := copyExample(t)
	tag := func(v string) ValidationResult {
		setField(t, d, "achievements", "ACH-northwind-dbt-pipeline", "bullets",
			[]any{map[string]any{"text": "Built dbt pipelines.", "tags": []any{v}}})
		r := Validate(d, nil)
		if !r.OK() {
			t.Fatalf("tag %q should not fail the check: %v %s", v, r.Errors, r.SchemaOutput)
		}
		return r
	}
	if w := tag("fde_ai_vendor").Warnings; len(w) != 0 {
		t.Errorf("matching tag warned: %v", w)
	}
	w := tag("fde_ai_vendr").Warnings
	if len(w) != 1 || !strings.Contains(w[0], "fde_ai_vendr") || !strings.Contains(w[0], "ACH-northwind-dbt-pipeline") {
		t.Errorf("want one warning naming the tag and the achievement, got %v", w)
	}
}

// A registered extra collection passes Validate, not only LoadKB, and its ids are still checked.
func TestValidateExtraCollection(t *testing.T) {
	cols := append(append([]Collection{}, DefaultCollections...), Collection{Folder: "publications", Key: "publications", Prefix: "PUB-"})
	opts := &ValidateOptions{LoadOptions: &LoadOptions{Collections: cols}}
	d := copyExample(t)
	writeRecord(t, d, "publications", "PUB-example-paper", "title: Example\n")
	r := Validate(d, opts)
	if !r.OK() {
		t.Fatalf("registered collection should pass: %v %s", r.Errors, r.SchemaOutput)
	}
	if asMap(r.KB.coll("publications")["PUB-example-paper"]) == nil {
		t.Fatal("validation must not drop the collection from the knowledge base")
	}
	if Validate(d, nil).OK() {
		t.Error("an unregistered folder should still fail")
	}
	writeRecord(t, d, "publications", "PUB-Bad_Slug", "title: Example\n")
	if Validate(d, opts).OK() {
		t.Error("a malformed id in an extra collection should fail")
	}
}
