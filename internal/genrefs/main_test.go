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
func TestGenerateRefusesNestedReferences(t *testing.T) {
	nested := base + "      notes: {range: Note, inlined: true}\n  Note:\n    attributes:\n      about: {range: Team}\n"
	if _, err := generate([]byte(nested)); err == nil || !strings.Contains(err.Error(), "Human.notes") {
		t.Fatalf("got %v", err)
	}
}
