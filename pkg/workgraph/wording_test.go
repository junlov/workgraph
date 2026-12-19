package workgraph

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// tailored is the example with two wordings of one bullet, and headline and summary options.
func tailored(t *testing.T) string {
	t.Helper()
	d := copyExample(t)
	setBullets(t, d, dbtAch, map[string]any{"id": "short", "text": "Built dbt pipelines."},
		map[string]any{"id": "long", "text": "Built dbt pipelines that load finance data nightly."},
		map[string]any{"id": "old", "text": "Old words.", "hide": true})
	setField(t, d, "resumes", "RES-fde-ai", "headline_options", []any{map[string]any{"id": "platform", "text": "Platform Engineer"}})
	setField(t, d, "resumes", "RES-fde-ai", "summary_options",
		[]any{map[string]any{"id": "data", "text": "I build data pipelines.", "supported_by": []any{dbtAch}}})
	return d
}

func selection(t *testing.T, text string) *Selection {
	t.Helper()
	p := filepath.Join(t.TempDir(), "selection.yaml")
	os.WriteFile(p, []byte(text), 0o644)
	s, err := LoadSelection(p)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func resolveWith(t *testing.T, kb KB, jd, sel string) (*ResolvedResume, error) {
	t.Helper()
	return ResolveSelected(kb, "RES-fde-ai", jd, nil, selection(t, "resume: RES-fde-ai\n"+sel))
}

func TestOptionChecks(t *testing.T) {
	if errs := errorsFor(tailored(t)); len(errs) != 0 {
		t.Fatal(errs)
	}
	for want, opts := range map[string][]any{
		"supported_by":   {map[string]any{"id": "a", "text": "x"}},
		"needs support":  {map[string]any{"id": "a", "text": "x", "supported_by": []any{}}},
		"ACH-nope":       {map[string]any{"id": "a", "text": "x", "supported_by": []any{"ACH-nope"}}},
		"already in use": {map[string]any{"id": "platform", "text": "x", "supported_by": []any{dbtAch}}},
		"id 'summary'":   {map[string]any{"id": "summary", "text": "x", "supported_by": []any{dbtAch}}},
	} {
		d := tailored(t)
		setField(t, d, "resumes", "RES-fde-ai", "summary_options", opts)
		wantError(t, d, strings.TrimSuffix(want, " support"))
	}
}

func TestSelectionChoosesWordings(t *testing.T) {
	kb := mustKB(t, tailored(t))
	def, err := resolveWith(t, kb, "", "")
	if err != nil {
		t.Fatal(err)
	}
	plain, _ := Resolve(kb, "RES-fde-ai", "", nil)
	if !reflect.DeepEqual(def, plain) {
		t.Error("an empty selection should change nothing")
	}
	// A job description must not reorder or drop what was selected.
	for _, jd := range []string{"", "ERP ExampleERP dbt"} {
		res, err := resolveWith(t, kb, jd, "headline: RES-fde-ai#platform\nsummary: RES-fde-ai#data\nbullets: [ACH-northwind-mcp-server, "+dbtAch+"#long]\n")
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, b := range res.Experience[0].Bullets {
			got = append(got, b.Text)
		}
		if len(got) != 2 || !strings.HasPrefix(got[0], "Built an MCP server") || !strings.HasSuffix(got[1], "nightly.") {
			t.Errorf("bullets: %q", got)
		}
		if res.Headline != "Platform Engineer" || res.Summary != "I build data pipelines." || len(res.Projects[0].Bullets) != 0 {
			t.Errorf("got %q, %q, %v", res.Headline, res.Summary, res.Projects)
		}
		if leftOutReason(res.Manifest, "ACH-northwind-erp-integration") != "not in selection" {
			t.Error("left-out reason missing")
		}
	}
	none, err := resolveWith(t, kb, "", "bullets: []\n")
	if err != nil || len(none.Manifest.Bullets) != 0 {
		t.Errorf("an empty list means none: %v %v", none, err)
	}
}

func TestSelectionErrors(t *testing.T) {
	d := tailored(t)
	setField(t, d, "resumes", "RES-fde-ai", "max_bullets_per_role", 1)
	kb := mustKB(t, d)
	for sel, want := range map[string]string{
		"summary: I am a 10x engineer\n":                         "not a summary option",
		"summary: RES-fde-ai#platform\n":                         "not a summary option",
		"headline: RES-fde-ai#platfrom\n":                        "did you mean 'RES-fde-ai#platform'?",
		"bullets: [" + dbtAch + "#longg]\n":                      "did you mean 'long'?",
		"bullets: [" + dbtAch + "#old]\n":                        "no bullet 'old'",
		"bullets: [ACH-nope]\n":                                  "not a known achievement",
		"bullets: [" + dbtAch + "#short, " + dbtAch + "#long]\n": "listed twice",
		"bullets: [" + dbtAch + ", ACH-northwind-mcp-server]\n":  "max_bullets_per_role is 1",
	} {
		if _, err := resolveWith(t, kb, "", sel); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %q", sel, err, want)
		}
	}
	setField(t, d, "roles", "ROLE-contoso-integration", "hide", true)
	if _, err := resolveWith(t, mustKB(t, d), "", "bullets: [ACH-contoso-crm-migration]\n"); err == nil || !strings.Contains(err.Error(), "role 'ROLE-contoso-integration' is not shown") {
		t.Errorf("hidden role: %v", err)
	}
	if _, err := ResolveSelected(kb, "RES-erp-sa", "", nil, selection(t, "resume: RES-fde-ai\n")); err == nil {
		t.Error("a selection for another resume was accepted")
	}
	p := filepath.Join(t.TempDir(), "s.yaml")
	for _, text := range []string{"", "summary: x\n", "resume: RES-fde-ai\nsumary: x\n"} {
		os.WriteFile(p, []byte(text), 0o644)
		if _, err := LoadSelection(p); err == nil {
			t.Errorf("%q was accepted", text)
		}
	}
}

func approveAll(t *testing.T, path string) {
	t.Helper()
	if err := Approve(path, NotListed(mustKB(t, path), AllWordings(mustKB(t, path)))); err != nil {
		t.Fatal(err)
	}
}

// Skills lines built from the skill records are claims too.
func TestNewSkillNeedsApproval(t *testing.T) {
	d := tailored(t)
	p := filepath.Join(d, "resumes", "RES-fde-ai.yaml")
	m := asMap(mustKB(t, d).coll("resumes")["RES-fde-ai"])
	delete(m, "skills")
	b, _ := yaml.Marshal(m)
	os.WriteFile(p, b, 0o644)
	approveAll(t, d)
	if err := trySnapshot(t, d, ""); err != nil {
		t.Fatal(err)
	}
	writeRecord(t, d, "skills", "SKILL-cobol", "name: COBOL\ncategory: data_pipeline\nskills_group: Languages\n")
	if err := trySnapshot(t, d, ""); err == nil || !strings.Contains(err.Error(), "RES-fde-ai#skills") {
		t.Errorf("got %v", err)
	}
}

func trySnapshot(t *testing.T, path, sel string) error {
	t.Helper()
	return SnapshotSelected(mustKB(t, path), "RES-fde-ai", nil, selection(t, "resume: RES-fde-ai\n"+sel), filepath.Join(t.TempDir(), "app"))
}

// Once approvals are in use, no kind of free text reaches a snapshot unapproved.
func TestSnapshotRefusesUnapprovedText(t *testing.T) {
	base := tailored(t)
	if err := trySnapshot(t, base, ""); err != nil {
		t.Fatalf("approvals are not in use: %v", err)
	}
	os.WriteFile(filepath.Join(base, "approvals.yaml"), []byte("# nothing yet\n"), 0o644)
	if err := trySnapshot(t, base, ""); err == nil {
		t.Fatal("an empty approvals file approves nothing")
	}
	approveAll(t, base)
	all := "headline: RES-fde-ai#platform\nsummary: RES-fde-ai#data\n"
	for _, sel := range []string{"", all} {
		if err := trySnapshot(t, base, sel); err != nil {
			t.Fatalf("everything is approved: %v", err)
		}
	}
	resume := func(key string, v any) func(string) {
		return func(d string) { setField(t, d, "resumes", "RES-fde-ai", key, v) }
	}
	role := func(key string, v any) func(string) {
		return func(d string) { setField(t, d, "roles", "ROLE-northwind-fde", key, v) }
	}
	for name, tc := range map[string]struct {
		edit      func(d string)
		sel, want string
	}{
		"bullet text": {func(d string) {
			setBullets(t, d, dbtAch, map[string]any{"id": "short", "text": "Built 900 dbt pipelines."})
		}, "", dbtAch + "#short"},
		"bullet label": {func(d string) {
			setBullets(t, d, dbtAch, map[string]any{"id": "short", "text": "Built dbt pipelines.", "label": "Led 40 people"})
		}, "", dbtAch + "#short"},
		"id removed":      {func(d string) { setBullets(t, d, dbtAch, map[string]any{"text": "Built dbt pipelines."}) }, "", dbtAch},
		"headline":        {resume("headline", "CTO"), "", "RES-fde-ai#headline"},
		"summary":         {resume("summary", "I ran NASA."), "", "RES-fde-ai#summary"},
		"skills":          {resume("skills", []any{map[string]any{"label": "Languages", "details": "Fluent in all"}}), "", "RES-fde-ai#skills"},
		"headline option": {resume("headline_options", []any{map[string]any{"id": "platform", "text": "CTO"}}), all, "RES-fde-ai#platform"},
		"summary option":  {resume("summary_options", []any{map[string]any{"id": "data", "text": "I ran NASA.", "supported_by": []any{dbtAch}}}), all, "RES-fde-ai#data"},
		"role summary":    {role("summary", "Ran everything."), "", "ROLE-northwind-fde#summary"},
		"role title":      {role("alt_titles", []any{map[string]any{"title": "CTO", "focus": "fde_ai_vendor"}}), "", "ROLE-northwind-fde#title"},
	} {
		t.Run(name, func(t *testing.T) {
			d := filepath.Join(t.TempDir(), "records")
			copyTree(t, base, d)
			tc.edit(d)
			err := trySnapshot(t, d, tc.sel)
			if err == nil || !strings.HasPrefix(err.Error(), "not approved: "+tc.want+" ") {
				t.Fatalf("got %v", err)
			}
			approveAll(t, d)
			if err := trySnapshot(t, d, tc.sel); err != nil {
				t.Errorf("after approval: %v", err)
			}
		})
	}
}

// Approving adds lines and changes none, whatever the file looks like.
func TestApproveKeepsTheFile(t *testing.T) {
	w := newWording(dbtAch+"#short", "Built dbt pipelines.")
	line := "{wording: " + w.Name + ", sha256: \"" + w.SHA256 + "\"}"
	old := "{wording: RES-fde-ai#headline, sha256: \"" + strings.Repeat("0", 64) + "\"}"
	for before, want := range map[string]string{
		"":                              "- " + line + "\n",
		"# mine\n":                      "# mine\n- " + line + "\n",
		"# mine\n- " + old + " # ok\n":  "# mine\n- " + line + "\n- " + old + " # ok\n",
		"approvals:\n  - " + old + "\n": "approvals:\n  - " + line + "\n  - " + old + "\n",
		"[]\n":                          "[" + line + "]\n",
	} {
		d := tailored(t)
		p := filepath.Join(d, "approvals.yaml")
		if before != "" {
			os.WriteFile(p, []byte(before), 0o644)
		}
		if err := Approve(d, []Wording{w}); err != nil {
			t.Errorf("%q: %v", before, err)
			continue
		}
		if got := readAll(t, d)["approvals.yaml"]; got != want {
			t.Errorf("%q became %q, want %q", before, got, want)
		}
	}
}

func TestApprovalsInBothLayouts(t *testing.T) {
	d := tailored(t)
	single := filepath.Join(t.TempDir(), "kb.yaml")
	if err := WriteAssembled(mustKB(t, d), single); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{d, single} {
		before, _ := recordsHash(mustKB(t, p))
		approveAll(t, p)
		if after, _ := recordsHash(mustKB(t, p)); after != before {
			t.Error("approving text changed the records hash")
		}
		// Renames keep approvals and evidence, and a second approval still works.
		mustRename(t, p, dbtAch, "ACH-dbt")
		mustRename(t, p, "RES-fde-ai", "RES-fde")
		mustRename(t, p, "ROLE-northwind-fde", "ROLE-nw")
		kb := mustKB(t, p)
		if left := NotListed(kb, AllWordings(kb)); len(left) != 0 {
			t.Errorf("not approved after renames: %v", left)
		}
		if w := Validate(p, nil).Warnings; len(w) != 0 {
			t.Errorf("warnings: %v", w)
		}
		if got := optionWording(kb, "RES-fde", asMap(asList(asMap(kb.coll("resumes")["RES-fde"])["summary_options"])[0])); !strings.HasPrefix(got.Evidence[0], "ACH-dbt: ") {
			t.Errorf("evidence: %v", got.Evidence)
		}
	}
	if !reflect.DeepEqual(mustKB(t, d), mustKB(t, single)) {
		t.Error("the two layouts differ")
	}
	setBullets(t, d, "ACH-dbt", map[string]any{"id": "other", "text": "x"})
	// short and long are gone. old was hidden, so it was never approved.
	if w := Validate(d, nil).Warnings; len(w) != 2 || !strings.Contains(strings.Join(w, " "), "'ACH-dbt#short' names no wording") {
		t.Errorf("stale approvals: %v", w)
	}
}

func TestSnapshotKeepsItsSelection(t *testing.T) {
	kb := mustKB(t, tailored(t))
	text := "resume: RES-fde-ai\nsummary: RES-fde-ai#data # for this job\n"
	dir := t.TempDir()
	// An agent may have written the selection into the application folder.
	p := filepath.Join(dir, "selection.yaml")
	os.WriteFile(p, []byte(text), 0o644)
	if err := Snapshot(kb, "RES-fde-ai", nil, dir); err == nil || !strings.Contains(err.Error(), "--select") {
		t.Errorf("a selection that is not used should be refused: %v", err)
	}
	sel, err := LoadSelection(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := SnapshotSelected(kb, "RES-fde-ai", nil, sel, dir); err != nil {
		t.Fatal(err)
	}
	files := readAll(t, dir)
	if files["selection.yaml"] != text || !strings.Contains(files["manifest.json"], textHash(text)) || !strings.Contains(files["manifest.json"], `"wording": "RES-fde-ai#data"`) {
		t.Errorf("manifest: %s", files["manifest.json"])
	}
}
