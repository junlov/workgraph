package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const example = "../../examples/records"

// run calls a command and returns its exit code, stdout and stderr.
func run(t *testing.T, cmd func([]string) int, args ...string) (int, string, string) {
	t.Helper()
	oldOut, oldErr := os.Stdout, os.Stderr
	defer func() { os.Stdout, os.Stderr = oldOut, oldErr }()
	var files [2]*os.File
	for i := range files {
		f, err := os.CreateTemp(t.TempDir(), "out")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		files[i] = f
	}
	os.Stdout, os.Stderr = files[0], files[1]
	code := cmd(args)
	var text [2]string
	for i, f := range files {
		f.Seek(0, io.SeekStart)
		b, _ := io.ReadAll(f)
		text[i] = string(b)
	}
	return code, text[0], text[1]
}

func copyExample(t *testing.T) string {
	d := filepath.Join(t.TempDir(), "records")
	if err := os.CopyFS(d, os.DirFS(example)); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestCheckMissingPath(t *testing.T) {
	code, out, errText := run(t, cmdCheck, "no/such/kb")
	if code != 1 || out != "" || strings.Count(errText, "\n") != 1 || !strings.Contains(errText, "no/such/kb") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errText)
	}
}

func TestResumeFlagMayBeLeftOutWhenThereIsOne(t *testing.T) {
	d := copyExample(t)
	code, _, errText := run(t, cmdExport, d, "--format", "markdown", "--out", "-")
	if code != 2 || !strings.Contains(errText, "RES-erp-sa, RES-fde-ai") {
		t.Errorf("two resumes: code %d, stderr %q", code, errText)
	}
	os.Remove(filepath.Join(d, "resumes", "RES-erp-sa.yaml"))
	for _, cmd := range []func([]string) int{cmdExport, cmdResolve} {
		if code, out, errText := run(t, cmd, d, "--out", "-"); code != 0 || !strings.Contains(out, "RES-fde-ai") {
			t.Errorf("one resume: code %d, stderr %q", code, errText)
		}
	}
}

func TestExportShowsWarnings(t *testing.T) {
	d := copyExample(t)
	p := filepath.Join(d, "achievements", "ACH-northwind-dbt-pipeline.yaml")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(b), "  label:", "  tags: [fde_ai_vendr]\n  label:", 1)), 0o644)
	code, out, errText := run(t, cmdExport, d, "--resume", "RES-fde-ai", "--out", "-")
	if code != 0 || !strings.Contains(errText, "WARNING") || strings.Contains(out, "WARNING") {
		t.Errorf("code %d, stderr %q", code, errText)
	}
	if _, out, _ := run(t, cmdCheck, d); !strings.Contains(out, "0 errors, 1 warning\n") {
		t.Errorf("got %q", out)
	}
}

func TestSnapshotThenExportWithoutRecords(t *testing.T) {
	d := copyExample(t)
	out := filepath.Join(t.TempDir(), "app")
	if code, _, errText := run(t, cmdSnapshot, d, "--resume", "RES-fde-ai", "--out", out); code != 0 {
		t.Fatal(errText)
	}
	want, _ := os.ReadFile(filepath.Join(out, "cv.yaml"))
	os.RemoveAll(d)
	resolved := filepath.Join(out, "resolved.json")
	if code, got, errText := run(t, cmdExport, resolved, "--out", "-"); code != 0 || got != string(want) {
		t.Errorf("code %d, stderr %q", code, errText)
	}
	if code, _, errText := run(t, cmdExport, resolved, "--resume", "RES-erp-sa", "--out", "-"); code != 2 || !strings.Contains(errText, "resolved.json") {
		t.Errorf("--resume with a resolved file: code %d, stderr %q", code, errText)
	}
	if code, _, _ := run(t, cmdSnapshot, example, "--resume", "RES-fde-ai"); code != 2 {
		t.Errorf("--out should be required, got code %d", code)
	}
}

func TestSnapshotOfInvalidRecordsWritesNothing(t *testing.T) {
	d := copyExample(t)
	os.Remove(filepath.Join(d, "skills", "SKILL-sql.yaml"))
	out := filepath.Join(t.TempDir(), "app")
	if code, _, _ := run(t, cmdSnapshot, d, "--resume", "RES-fde-ai", "--out", out); code != 1 {
		t.Errorf("got code %d", code)
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("folder was made")
	}
}
