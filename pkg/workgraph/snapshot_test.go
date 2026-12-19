package workgraph

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const dbtAch = "ACH-northwind-dbt-pipeline"

func setBullets(t *testing.T, root, ach string, bullets ...map[string]any) {
	t.Helper()
	var l []any
	for _, b := range bullets {
		l = append(l, b)
	}
	setField(t, root, "achievements", ach, "bullets", l)
}

func manifestBullet(t *testing.T, kb KB, ach string) map[string]any {
	t.Helper()
	for _, b := range manifestFor(t, kb, "RES-fde-ai").Bullets {
		if b["id"] == ach {
			return b
		}
	}
	t.Fatalf("%s not printed", ach)
	return nil
}

func TestBulletIDs(t *testing.T) {
	d := copyExample(t)
	setBullets(t, d, dbtAch, map[string]any{"id": "short", "text": "a"}, map[string]any{"id": "long", "text": "b"})
	setBullets(t, d, "ACH-prj-orbit-cli", map[string]any{"id": "short", "text": "c"})
	if errs := errorsFor(d); len(errs) != 0 {
		t.Fatalf("the same id in two achievements should pass: %v", errs)
	}
	setBullets(t, d, dbtAch, map[string]any{"id": "short", "text": "a"}, map[string]any{"id": "short", "text": "b"})
	wantError(t, d, "achievements/"+dbtAch, "bullet id 'short'")
	setBullets(t, d, dbtAch, map[string]any{"id": "Not A Slug", "text": "a"})
	wantError(t, d, dbtAch, "Not A Slug")
}

func TestPrintedWordingsAreNamedAndHashed(t *testing.T) {
	d := copyExample(t)
	plain := manifestBullet(t, mustKB(t, d), dbtAch)
	if plain["text_sha256"] == "" || plain["text_sha256"] == nil || plain["bullet_id"] != nil {
		t.Errorf("bullet without an id: %v", plain)
	}
	setBullets(t, d, dbtAch, map[string]any{"id": "short", "text": "Built dbt pipelines."})
	kb := mustKB(t, d)
	first := manifestBullet(t, kb, dbtAch)
	if first["bullet_id"] != dbtAch+"#short" || first["text_sha256"] != textHash("Built dbt pipelines.") {
		t.Errorf("got %v", first)
	}
	res, _ := Resolve(kb, "RES-fde-ai", "", nil)
	found := false
	for _, b := range res.Experience[0].Bullets {
		found = found || b.BulletID == dbtAch+"#short" && b.TextSHA256 == first["text_sha256"]
	}
	if !found {
		t.Errorf("resolved bullets: %+v", res.Experience[0].Bullets)
	}
	texts := res.Manifest.Texts
	if texts.Headline != textHash(res.Headline) || texts.Summary != textHash(res.Summary) ||
		len(texts.RoleSummaries) != 1 || texts.RoleSummaries["ROLE-northwind-fde"] != textHash(res.Experience[0].Summary) {
		t.Errorf("texts: %+v", texts)
	}
	setBullets(t, d, dbtAch, map[string]any{"id": "short", "text": "Built 40 dbt pipelines."})
	if edited := manifestBullet(t, mustKB(t, d), dbtAch); edited["bullet_id"] != first["bullet_id"] || edited["text_sha256"] == first["text_sha256"] {
		t.Errorf("edited wording: %v", edited)
	}
	setField(t, d, "resumes", "RES-fde-ai", "include_summary", false)
	if got := manifestFor(t, mustKB(t, d), "RES-fde-ai").Texts.Summary; got != "" {
		t.Error("a summary that is not printed has a hash")
	}
}

func TestWorkAuthorizationOnlyWhenShown(t *testing.T) {
	d := copyExample(t)
	setField(t, d, "person", "PER-alex-rivera", "work_authorization", "PRIVATE NOTE")
	has := func() bool {
		res, err := Resolve(mustKB(t, d), "RES-fde-ai", "", nil)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(res)
		return strings.Contains(string(b), "PRIVATE NOTE")
	}
	if has() {
		t.Error("resolved resume holds work_authorization although it is not shown")
	}
	setField(t, d, "resumes", "RES-fde-ai", "render_options", map[string]any{"show_work_authorization": true})
	if !has() {
		t.Error("work_authorization missing although it is shown")
	}
	if md := string(exportAs(t, mustKB(t, d), "RES-fde-ai", "markdown", "")); !strings.Contains(md, "PRIVATE NOTE") {
		t.Error("export does not print it")
	}
}

func TestSnapshot(t *testing.T) {
	jd := []byte("We need Python & dbt <now>.\r\n")
	folder := copyExample(t)
	// Values that must survive the JSON round trip.
	design := map[string]any{"rendercv": map[string]any{"design": map[string]any{
		"page": map[string]any{"show_footer": true}, "n": 10, "ratio": 1.5, "whole": 2.0, "text": "10", "none": nil, "list": []any{1, "a"}}}}
	setField(t, folder, "resumes", "RES-fde-ai", "render_options", design)
	kb := mustKB(t, folder)
	single := filepath.Join(t.TempDir(), "kb.yaml")
	if err := WriteAssembled(kb, single); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "2026-01-example")
	if err := Snapshot(kb, "RES-fde-ai", jd, out); err != nil {
		t.Fatal(err)
	}
	files := readAll(t, out)
	if got := sortedKeys2(files); !reflect.DeepEqual(got, []string{"cv.yaml", "job.txt", "manifest.json", "resolved.json"}) {
		t.Fatalf("files: %v", got)
	}
	if files["job.txt"] != string(jd) || files["cv.yaml"] != string(exportAs(t, kb, "RES-fde-ai", "rendercv", string(jd))) {
		t.Error("job.txt or cv.yaml differs from its source")
	}
	var m struct {
		Version string            `json:"workgraph_version"`
		Records string            `json:"records_sha256"`
		JD      string            `json:"jd_sha256"`
		Files   map[string]string `json:"files"`
		Resume  string            `json:"resume"`
		Bullets []any             `json:"bullets"`
	}
	if err := json.Unmarshal([]byte(files["manifest.json"]), &m); err != nil {
		t.Fatal(err)
	}
	if m.Version != Version || m.Records == "" || m.JD != textHash(string(jd)) || m.Resume != "RES-fde-ai" || len(m.Bullets) == 0 {
		t.Errorf("manifest: %+v", m)
	}
	for _, n := range []string{"cv.yaml", "job.txt", "resolved.json"} {
		if m.Files[n] != textHash(files[n]) {
			t.Errorf("hash of %s is wrong", n)
		}
	}

	again := filepath.Join(t.TempDir(), "again")
	if err := Snapshot(mustKB(t, single), "RES-fde-ai", jd, again); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(files, readAll(t, again)) {
		t.Error("the two storage layouts give different snapshots")
	}

	// Every format can be exported again from the snapshot alone.
	res, err := LoadResolved(filepath.Join(out, "resolved.json"))
	if err != nil || res == nil {
		t.Fatal(res, err)
	}
	for _, format := range []string{"rendercv", "markdown", "json-resume"} {
		got, err := Export(res, format)
		if err != nil || string(got) != string(exportAs(t, kb, "RES-fde-ai", format, string(jd))) {
			t.Errorf("%s from resolved.json differs (%v):\n%s", format, err, got)
		}
	}

	if err := Snapshot(kb, "RES-erp-sa", nil, out); err == nil || !strings.Contains(err.Error(), "already") {
		t.Errorf("second snapshot: %v", err)
	}
	if !reflect.DeepEqual(files, readAll(t, out)) {
		t.Error("a refused snapshot changed files")
	}
}

// An application folder may already hold notes and the saved job description.
func TestSnapshotIntoAnExistingFolder(t *testing.T) {
	kb := mustKB(t, exDir)
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "cover.md"), []byte("hi"), 0o644)
	os.WriteFile(filepath.Join(d, "job.txt"), []byte("dbt"), 0o644)
	if err := Snapshot(kb, "RES-fde-ai", []byte("other"), d); err == nil {
		t.Error("a different job.txt should be refused")
	}
	if got := readAll(t, d); len(got) != 2 || got["job.txt"] != "dbt" {
		t.Errorf("refused snapshot left %v", sortedKeys2(got))
	}
	if err := Snapshot(kb, "RES-fde-ai", []byte("dbt"), d); err != nil {
		t.Errorf("the same job.txt should be accepted: %v", err)
	}
	none := filepath.Join(t.TempDir(), "x")
	if err := Snapshot(kb, "RES-nope", nil, none); err == nil {
		t.Error("unknown resume accepted")
	}
	if _, err := os.Stat(none); err == nil {
		t.Error("a failed snapshot made its folder")
	}
	if err := Snapshot(kb, "RES-fde-ai", nil, none); err != nil {
		t.Fatal(err)
	}
	if got := sortedKeys2(readAll(t, none)); len(got) != 3 {
		t.Errorf("without a job description: %v", got)
	}
}

func TestLoadResolvedIgnoresOtherFiles(t *testing.T) {
	for _, p := range []string{exFile, exDir} {
		if res, err := LoadResolved(p); res != nil || err != nil {
			t.Errorf("%s: %v %v", p, res, err)
		}
	}
}

func TestVersionMatchesSchema(t *testing.T) {
	b, err := os.ReadFile("../../schema/workgraph.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "\nversion: "+Version+"\n") {
		t.Errorf("schema version is not %s", Version)
	}
}
