package main

import (
	"strings"
	"testing"
)

const base = `classes:
  KB:
    tree_root: true
    attributes:
      teams: {range: Team, inlined: true}
      people: {range: Human, inlined: true}
  Team:
    attributes:
      id: {identifier: true}
  Human:
    attributes:
      id: {identifier: true}
      team: {range: Team}
      name: {}
`

func TestGenerate(t *testing.T) {
	out, err := generate([]byte(base))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"people": {
		{Field: "team", Target: "teams"},
	},`) || strings.Contains(string(out), `"teams": {`) {
		t.Fatalf("unexpected table:\n%s", out)
	}
}

// A reference the checker would miss must stop the build, not go unchecked.
func TestGenerateNestedReferences(t *testing.T) {
	nested := base + "      notes: {range: Note, inlined: true}\n  Note:\n    attributes:\n"
	out, err := generate([]byte(nested + "      about: {range: Team}\n"))
	if err != nil || !strings.Contains(string(out), `{Inside: "notes", Field: "about", Target: "teams"}`) {
		t.Fatalf("one level: %v\n%s", err, out)
	}
	if _, err := generate([]byte(nested + "      deep: {range: Deep}\n  Deep:\n    attributes:\n      about: {range: Team}\n")); err == nil || !strings.Contains(err.Error(), "Human.notes.deep") {
		t.Fatalf("two levels: got %v", err)
	}
}
