package workgraph

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A malformed date gets one error that says what to write, not a pattern, and
// no second error from the order check.
func TestMalformedDateMessage(t *testing.T) {
	for _, date := range []string{"2022-6", "2022-06-15", "June 2022", "2022-13"} {
		d := copyExample(t)
		p := filepath.Join(d, "roles", "ROLE-contoso-integration.yaml")
		b, _ := os.ReadFile(p)
		os.WriteFile(p, []byte(strings.Replace(string(b), "start_date: 2022-06", "start_date: "+date, 1)), 0o644)
		errs := errorsFor(d)
		if len(errs) != 1 || !strings.Contains(errs[0], "YYYY-MM") || !strings.Contains(errs[0], "'"+date+"'") || strings.Contains(errs[0], "pattern") {
			t.Errorf("%s: %v", date, errs)
		}
	}
	d := copyExample(t)
	setField(t, d, "roles", "ROLE-contoso-integration", "end_date", "now")
	wantError(t, d, "end_date", "'now'", "present")
}

func TestDidYouMean(t *testing.T) {
	d := copyExample(t)
	setField(t, d, "achievements", "ACH-northwind-dbt-pipeline", "skills", []any{"SKILL-dtb"})
	setField(t, d, "roles", "ROLE-northwind-fde", "sumary", "x")
	wantError(t, d, "'SKILL-dtb' is not a known skill id", "did you mean 'SKILL-dbt'?")
	wantError(t, d, "'sumary' not allowed", "did you mean 'summary'?")

	d = copyExample(t)
	setField(t, d, "achievements", "ACH-northwind-dbt-pipeline", "skills", []any{"SKILL-kubernetes"})
	for _, e := range errorsFor(d) {
		if strings.Contains(e, "did you mean") {
			t.Errorf("nothing is close to this id: %s", e)
		}
	}
	if _, err := Resolve(mustKB(t, exDir), "RES-fde-a", "", nil); err == nil || !strings.Contains(err.Error(), "did you mean 'RES-fde-ai'?") {
		t.Errorf("got %v", err)
	}
}

// One broken file gives one error, not one more for every reference to it.
func TestUnreadableRecordDoesNotCascade(t *testing.T) {
	d := copyExample(t)
	os.WriteFile(filepath.Join(d, "skills", "SKILL-sql.yaml"), []byte("name: [1"), 0o644)
	if errs := errorsFor(d); len(errs) != 1 || !strings.Contains(errs[0], "SKILL-sql.yaml: invalid YAML") {
		t.Errorf("got %v", errs)
	}
}
