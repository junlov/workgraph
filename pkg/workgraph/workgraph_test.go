package workgraph

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

var extraKB = flag.String("kb", "", "extra knowledge base (records dir or single file) to check")

const (
	exDir  = "../../examples/records"
	exFile = "../../examples/workgraph_kb.example.yaml"
)

func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func copyExample(t *testing.T) string {
	dst := filepath.Join(t.TempDir(), "records")
	copyTree(t, exDir, dst)
	return dst
}

func editYAML(t *testing.T, path string, fn func(m map[string]any)) {
	t.Helper()
	v, err := readYAML(path)
	if err != nil {
		t.Fatal(err)
	}
	m := asMap(v)
	fn(m)
	b, _ := yaml.Marshal(m)
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func errorsFor(path string) []string {
	r := Validate(path, nil)
	errs := append([]string{}, r.Errors...)
	if !r.SchemaOK {
		errs = append(errs, "schema: "+r.SchemaOutput)
	}
	return errs
}

func mustKB(t *testing.T, path string) KB {
	t.Helper()
	r := Validate(path, nil)
	if !r.OK() {
		t.Fatalf("%s: %v %s", path, r.Errors, r.SchemaOutput)
	}
	return r.KB
}

func exportAs(t *testing.T, kb KB, resume, format string, jd string) []byte {
	t.Helper()
	res, err := Resolve(kb, resume, jd, nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Export(res, format)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func manifestFor(t *testing.T, kb KB, resume string) Manifest {
	res, err := Resolve(kb, resume, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	return res.Manifest
}

func resumeIDs(kb KB) []string { return sortedKeys(kb.coll("resumes")) }

// CQ1: Which achievements used a given skill?
func TestCQ1AchievementsBySkill(t *testing.T) {
	kb := mustKB(t, exDir)
	var hits []string
	for _, aid := range sortedKeys(kb.coll("achievements")) {
		if containsStr(strList(asMap(kb.coll("achievements")[aid])["skills"]), "SKILL-dbt") {
			hits = append(hits, aid)
		}
	}
	if fmt.Sprint(hits) != "[ACH-northwind-dbt-pipeline]" {
		t.Fatalf("got %v", hits)
	}
}

// CQ2: Which achievements involved a given discipline?
func TestCQ2AchievementsByDiscipline(t *testing.T) {
	kb := mustKB(t, exDir)
	hits := map[string]bool{}
	for aid, a := range kb.coll("achievements") {
		if containsStr(strList(asMap(a)["disciplines"]), "data_engineering") {
			hits[aid] = true
		}
	}
	if !hits["ACH-northwind-dbt-pipeline"] || !hits["ACH-contoso-crm-migration"] || hits["ACH-northwind-mcp-server"] {
		t.Fatalf("unexpected hits %v", hits)
	}
}

// CQ3: Are hidden skills and roles kept in the knowledge base but left off resumes?
func TestCQ3HiddenRecordsLeftOff(t *testing.T) {
	d := copyExample(t)
	editYAML(t, filepath.Join(d, "skills", "SKILL-legacy-crm.yaml"), func(m map[string]any) { m["hide"] = true })
	editYAML(t, filepath.Join(d, "roles", "ROLE-contoso-integration.yaml"), func(m map[string]any) { m["hide"] = true })
	kb := mustKB(t, d)
	if !asBool(asMap(kb.coll("skills")["SKILL-legacy-crm"])["hide"]) {
		t.Fatal("hidden skill should stay in the knowledge base")
	}
	for _, resume := range resumeIDs(kb) {
		man := manifestFor(t, kb, resume)
		if containsStr(man.Included["skills"], "SKILL-legacy-crm") {
			t.Errorf("%s: hidden skill included", resume)
		}
		if containsStr(man.Included["roles"], "ROLE-contoso-integration") {
			t.Errorf("%s: hidden role included", resume)
		}
	}
}

// CQ4: Do both storage layouts export byte-identical resumes, every time?
func TestCQ4DeterministicAcrossLayouts(t *testing.T) {
	dirKB := mustKB(t, exDir)
	fileKB := mustKB(t, exFile)
	for _, resume := range resumeIDs(dirKB) {
		for _, format := range ListExporters() {
			a := exportAs(t, dirKB, resume, format, "")
			b := exportAs(t, fileKB, resume, format, "")
			c := exportAs(t, dirKB, resume, format, "")
			if string(a) != string(b) {
				t.Errorf("%s/%s: folder and single-file layouts differ", resume, format)
			}
			if string(a) != string(c) {
				t.Errorf("%s/%s: repeated export differs", resume, format)
			}
		}
	}
}

// CQ5: Can a person use their own categories without editing the schema?
func TestCQ5CustomCategoriesWithoutSchemaEdits(t *testing.T) {
	d := copyExample(t)
	editYAML(t, filepath.Join(d, "skills", "SKILL-python.yaml"), func(m map[string]any) { m["category"] = "underwater_basket_weaving" })
	os.Remove(filepath.Join(d, "taxonomy.yaml"))
	if errs := errorsFor(d); len(errs) != 0 {
		t.Fatalf("no taxonomy should accept any category: %v", errs)
	}
	b, _ := os.ReadFile(filepath.Join(exDir, "taxonomy.yaml"))
	os.WriteFile(filepath.Join(d, "taxonomy.yaml"), b, 0o644)
	errs := errorsFor(d)
	found := false
	for _, e := range errs {
		if strings.Contains(e, "underwater_basket_weaving") && strings.Contains(e, "skill_categories") {
			found = true
		}
	}
	if !found {
		t.Fatalf("taxonomy should flag the custom value: %v", errs)
	}
}

// CQ6: Without a taxonomy, is any non-empty string accepted in open category fields?
func TestCQ6NoTaxonomyAcceptsAnyString(t *testing.T) {
	d := copyExample(t)
	os.Remove(filepath.Join(d, "taxonomy.yaml"))
	editYAML(t, filepath.Join(d, "achievements", "ACH-northwind-dbt-pipeline.yaml"), func(m map[string]any) {
		m["disciplines"] = []any{"my own discipline"}
		m["good_for"] = []any{"anything"}
	})
	if errs := errorsFor(d); len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

// CQ7: With a taxonomy, are typos caught in both layouts?
func TestCQ7TaxonomyCatchesTypos(t *testing.T) {
	d := copyExample(t)
	editYAML(t, filepath.Join(d, "achievements", "ACH-northwind-dbt-pipeline.yaml"), func(m map[string]any) {
		m["disciplines"] = []any{"data_enginering"}
	})
	has := func(errs []string) bool {
		for _, e := range errs {
			if strings.Contains(e, "data_enginering") {
				return true
			}
		}
		return false
	}
	if !has(errorsFor(d)) {
		t.Fatal("typo not caught in folder layout")
	}
	kb, _ := LoadKB(d, nil)
	single := filepath.Join(t.TempDir(), "kb.yaml")
	if err := WriteAssembled(kb, single); err != nil {
		t.Fatal(err)
	}
	if !has(errorsFor(single)) {
		t.Fatalf("typo not caught in single-file layout: %v", errorsFor(single))
	}
}

// CQ8: Does a taxonomy display label reach the exported resume?
func TestCQ8TaxonomyLabelsInOutput(t *testing.T) {
	d := copyExample(t)
	editYAML(t, filepath.Join(d, "taxonomy.yaml"), func(m map[string]any) {
		m["language_proficiencies"] = []any{map[string]any{"value": "native", "label": "Mother tongue"}, "professional_working"}
	})
	if out := string(exportAs(t, mustKB(t, d), "RES-fde-ai", "rendercv", "")); !strings.Contains(out, "Mother tongue") {
		t.Fatal("taxonomy label missing from output")
	}
	os.Remove(filepath.Join(d, "taxonomy.yaml"))
	if out := string(exportAs(t, mustKB(t, d), "RES-fde-ai", "rendercv", "")); !strings.Contains(out, "(Native)") {
		t.Fatal("expected title-cased proficiency without taxonomy label")
	}
}

// CQ9: Does the example knowledge base pass the checks in both layouts (and an extra KB if -kb is given)?
func TestCQ9KnowledgeBasesValid(t *testing.T) {
	for _, p := range []string{exDir, exFile} {
		if errs := errorsFor(p); len(errs) != 0 {
			t.Errorf("%s: %v", p, errs)
		}
	}
	if *extraKB == "" {
		return
	}
	// go test runs in the package directory; accept paths relative to the repo root too.
	if _, err := os.Stat(*extraKB); err != nil {
		if _, err2 := os.Stat(filepath.Join("../..", *extraKB)); err2 == nil {
			*extraKB = filepath.Join("../..", *extraKB)
		}
	}
	if errs := errorsFor(*extraKB); len(errs) != 0 {
		t.Errorf("%s: %v", *extraKB, errs)
	}
}

// ---------------------------------------------------------------- extensibility

// New record types with new ID prefixes load when registered, and the open
// RecordId pattern accepts prefixes like PUB-.
func TestExtensibleCollectionsAndOpenIDPrefix(t *testing.T) {
	d := copyExample(t)
	os.MkdirAll(filepath.Join(d, "publications"), 0o755)
	os.WriteFile(filepath.Join(d, "publications", "PUB-example-paper.yaml"), []byte(`id: PUB-example-paper
title: Example
`), 0o644)
	if errs := errorsFor(d); len(errs) == 0 {
		t.Fatal("unregistered folder should be reported by default")
	}
	cols := append(append([]Collection{}, DefaultCollections...), Collection{Folder: "publications", Key: "publications", Prefix: "PUB-"})
	kb, errs := LoadKB(d, &LoadOptions{Collections: cols})
	if len(errs) != 0 {
		t.Fatalf("registered extra collection: %v", errs)
	}
	if asMap(kb.coll("publications")["PUB-example-paper"]) == nil {
		t.Fatal("publication not loaded")
	}
	// schema itself accepts the new prefix
	editYAML(t, filepath.Join(d, "skills", "SKILL-dbt.yaml"), func(m map[string]any) {})
	re := Validate(exDir, nil)
	if !re.SchemaOK {
		t.Fatal(re.SchemaOutput)
	}
	for _, id := range []string{"PUB-paper", "TALK-kubecon-2026", "AWARD-best-paper", "X1-a"} {
		if errs := SchemaErrors(KB{"person": map[string]any{"id": id, "name": "n", "email": "e@example.com", "location": "l"}}, ""); len(errs) > 0 {
			for _, e := range errs {
				if strings.Contains(e, "/person/id") {
					t.Errorf("%s rejected: %s", id, e)
				}
			}
		}
	}
	for _, id := range []string{"pub-paper", "PUB_paper", "PUB-"} {
		bad := false
		for _, e := range SchemaErrors(KB{"person": map[string]any{"id": id, "name": "n", "email": "e@example.com", "location": "l"}}, "") {
			if strings.Contains(e, "/person/id") {
				bad = true
			}
		}
		if !bad {
			t.Errorf("%s should be rejected", id)
		}
	}
}

// Generic resume filters: exclude_role_kinds and exclude_cert_statuses.
func TestGenericResumeFilters(t *testing.T) {
	d := copyExample(t)
	editYAML(t, filepath.Join(d, "roles", "ROLE-contoso-integration.yaml"), func(m map[string]any) { m["kind"] = "independent_consulting" })
	editYAML(t, filepath.Join(d, "resumes", "RES-erp-sa.yaml"), func(m map[string]any) { m["exclude_role_kinds"] = []any{"independent_consulting"} })
	kb := mustKB(t, d)
	if containsStr(manifestFor(t, kb, "RES-erp-sa").Included["roles"], "ROLE-contoso-integration") {
		t.Error("role kind 'contract' should be excluded")
	}
	if !containsStr(manifestFor(t, kb, "RES-fde-ai").Included["roles"], "ROLE-contoso-integration") {
		t.Error("other resumes should still include the role")
	}
	if containsStr(manifestFor(t, kb, "RES-fde-ai").Included["certifications"], "CERT-example-old-cert") {
		t.Error("expired cert should be excluded by exclude_cert_statuses: [expired]")
	}
	editYAML(t, filepath.Join(d, "resumes", "RES-fde-ai.yaml"), func(m map[string]any) { delete(m, "exclude_cert_statuses") })
	kb = mustKB(t, d)
	if !containsStr(manifestFor(t, kb, "RES-fde-ai").Included["certifications"], "CERT-example-old-cert") {
		t.Error("without exclude_cert_statuses no certification status is excluded")
	}
}

// render_options drives renderer-specific behaviour.
func TestRenderOptions(t *testing.T) {
	kb := mustKB(t, exDir)
	with := string(exportAs(t, kb, "RES-fde-ai", "rendercv", ""))
	without := string(exportAs(t, kb, "RES-erp-sa", "rendercv", ""))
	if !strings.Contains(with, "'**") {
		t.Error("RES-fde-ai sets render_options.label_current_role_bullets, expected labeled bullets")
	}
	if strings.Contains(without, "'**") {
		t.Error("RES-erp-sa should not label bullets")
	}
}

type plainTextExporter struct{}

func (plainTextExporter) Name() string                             { return "plain" }
func (plainTextExporter) Extension() string                        { return ".txt" }
func (plainTextExporter) Export(r *ResolvedResume) ([]byte, error) { return []byte(r.Person.Name), nil }

// A custom exporter can be registered in a few lines.
func TestCustomExporterRegistration(t *testing.T) {
	RegisterExporter(plainTextExporter{})
	if !containsStr(ListExporters(), "plain") {
		t.Fatal("custom exporter not listed")
	}
	kb := mustKB(t, exDir)
	out := exportAs(t, kb, "RES-fde-ai", "plain", "")
	if string(out) != "Alex Rivera" {
		t.Fatalf("got %q", out)
	}
}

type reverseScorer struct{}

func (reverseScorer) Score(a, resume map[string]any, kb KB, jd string) float64 {
	so, ok := sortOrderOf(a)
	if !ok {
		so = 0
	}
	return -float64(so)
}

// A custom scorer changes which achievements survive the cap.
func TestCustomScorer(t *testing.T) {
	kb := mustKB(t, exDir)
	d := copyExample(t)
	editYAML(t, filepath.Join(d, "resumes", "RES-fde-ai.yaml"), func(m map[string]any) { m["max_bullets_per_role"] = 1 })
	kb = mustKB(t, d)
	def, _ := Resolve(kb, "RES-fde-ai", "python dbt", nil)
	custom, _ := Resolve(kb, "RES-fde-ai", "python dbt", reverseScorer{})
	a := def.Manifest.Included["achievements"]
	b := custom.Manifest.Included["achievements"]
	if fmt.Sprint(a) == fmt.Sprint(b) {
		t.Fatalf("custom scorer should change selection: %v vs %v", a, b)
	}
	// configurable weights: zeroing everything makes scores equal the weight
	s := &DefaultScorer{Weights: Weights{DefaultWeight: 3}}
	ach := asMap(kb.coll("achievements")["ACH-northwind-dbt-pipeline"])
	if got := s.Score(ach, asMap(kb.coll("resumes")["RES-fde-ai"]), kb, "dbt"); got != achievementWeight(ach, 3) {
		t.Fatalf("zero weights: got %v", got)
	}
}

// Resolved JSON is renderer-agnostic and stable.
func TestResolvedJSON(t *testing.T) {
	kb := mustKB(t, exDir)
	res, _ := Resolve(kb, "RES-fde-ai", "", nil)
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var back map[string]any
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"person", "experience", "manifest", "render_options"} {
		if _, ok := back[k]; !ok {
			t.Errorf("resolved JSON missing %s", k)
		}
	}
}

// Markdown and JSON Resume export cleanly.
func TestOtherFormats(t *testing.T) {
	for _, p := range []string{exDir, exFile} {
		kb := mustKB(t, p)
		for _, resume := range resumeIDs(kb) {
			md := string(exportAs(t, kb, resume, "markdown", ""))
			if !strings.HasPrefix(md, "# Alex Rivera") || !strings.Contains(md, "## Experience") {
				t.Errorf("%s %s: unexpected markdown", p, resume)
			}
			var jr map[string]any
			if err := json.Unmarshal(exportAs(t, kb, resume, "json-resume", ""), &jr); err != nil {
				t.Fatal(err)
			}
			if asMap(jr["basics"])["name"] != "Alex Rivera" || len(asList(jr["work"])) == 0 {
				t.Errorf("%s %s: unexpected json resume", p, resume)
			}
		}
	}
}

// ATS checks use keywords from the KB, with no hardcoded technology list.
func TestKBDrivenATSKeywords(t *testing.T) {
	kb := mustKB(t, exDir)
	kw := KeywordsFromKB(kb)
	if !containsStr(kw.Phrases, "mcp") || !containsStr(kw.Phrases, "mcp servers") {
		t.Fatalf("expected skill name and alias as phrases: %v", kw.Phrases)
	}
	jd := "We need MCP experience and dbt."
	terms := ExtractKeywords(jd, kw)
	var names []string
	for _, x := range terms {
		names = append(names, x.term)
	}
	if !containsStr(names, "mcp servers") || !containsStr(names, "dbt core") {
		t.Fatalf("KB phrases not found in JD: %v", names)
	}
	gap := KeywordGapFor("Built MCP servers and dbt models.", jd, 60, kw)
	if !containsStr(gap.Matched, "mcp servers") {
		t.Fatalf("alias match failed: %+v", gap)
	}
	generic := ExtractKeywords(jd, nil)
	if len(generic) == 0 {
		t.Fatal("generic extraction returned nothing")
	}
}

func TestATSOnRenderedPDF(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
	pdf := "../../rendered/example/RES-fde-ai/rendercv_output/Alex_Rivera_CV.pdf"
	if _, err := os.Stat(pdf); err != nil {
		t.Skip("example PDF not rendered yet")
	}
	rep, err := CheckATS(pdf, ATSOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Failed() {
		t.Fatalf("ATS failed: %+v", rep.Checks)
	}
}

// Role.team is optional, accepted by the schema, decoded into Role, and
// carried into the resolved resume (without changing roles that omit it).
func TestRoleTeamOptional(t *testing.T) {
	d := t.TempDir()
	copyTree(t, exDir, d)

	if res := Validate(d, nil); !res.OK() {
		t.Fatalf("baseline KB should be valid: %v", res)
	}
	roles, err := Roles(mustKB(t, d))
	if err != nil {
		t.Fatal(err)
	}
	if roles["ROLE-contoso-integration"].Team != "" {
		t.Fatalf("team should be empty when omitted")
	}
	editYAML(t, filepath.Join(d, "roles", "ROLE-northwind-fde.yaml"), func(m map[string]any) { m["team"] = "Platform Engineering" })

	if res := Validate(d, nil); !res.OK() {
		t.Fatalf("role with team should be valid: %v", res)
	}
	roles, err = Roles(mustKB(t, d))
	if err != nil {
		t.Fatal(err)
	}
	if got := roles["ROLE-northwind-fde"].Team; got != "Platform Engineering" {
		t.Fatalf("Role.Team = %q", got)
	}
	res, err := Resolve(mustKB(t, d), "RES-fde-ai", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range res.Experience {
		if e.ID == "ROLE-northwind-fde" {
			found = e.Team == "Platform Engineering"
		}
	}
	if !found {
		t.Fatalf("resolved experience missing team: %+v", res.Experience)
	}
	out, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"team":"Platform Engineering"`) {
		t.Fatal("resolved JSON missing team")
	}
}
