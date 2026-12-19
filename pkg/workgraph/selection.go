package workgraph

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Selection chooses existing wordings for one job. It is not part of the records.
type Selection struct {
	Resume   string    `yaml:"resume"`
	Headline string    `yaml:"headline"` // a headline option, e.g. RES-example#platform
	Summary  string    `yaml:"summary"`  // a summary option
	Bullets  *[]string `yaml:"bullets"`  // nil means the default choice
	raw      []byte
}

// LoadSelection reads a selection file.
func LoadSelection(path string) (*Selection, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := &Selection{raw: b}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(s); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if s.Resume == "" {
		return nil, fmt.Errorf("%s: 'resume' is missing", path)
	}
	return s, nil
}

// pickOption finds a headline or summary option by its full name.
func (rs *resolver) pickOption(kind, name string) (map[string]any, error) {
	if name == "" {
		return nil, nil
	}
	var known []string
	for _, o := range asList(rs.r[kind+"_options"]) {
		full := rs.rid + "#" + asStr(asMap(o)["id"])
		if full == name {
			return asMap(o), nil
		}
		known = append(known, full)
	}
	available := "none"
	if len(known) > 0 {
		available = strings.Join(known, ", ")
	}
	return nil, fmt.Errorf("selection: '%s' is not a %s option of %s%s; available: %s", name, kind, rs.rid, didYouMean(name, known), available)
}

// applySelection looks up every name before anything is resolved.
func (rs *resolver) applySelection(sel *Selection) error {
	if sel == nil {
		return nil
	}
	if sel.Resume != rs.rid {
		return fmt.Errorf("selection is for %s, not %s", sel.Resume, rs.rid)
	}
	var err, err2 error
	rs.headline, err = rs.pickOption("headline", sel.Headline)
	rs.summary, err2 = rs.pickOption("summary", sel.Summary)
	errs := []error{err, err2}
	if sel.Bullets != nil {
		rs.selected = map[string]selectedBullet{}
		achs := rs.kb.coll("achievements")
		for i, name := range *sel.Bullets {
			id, slug, hasSlug := strings.Cut(name, "#")
			a := asMap(achs[id])
			if a == nil {
				former := rs.kb.formerIDs(rs.kb.Collections(nil))
				errs = append(errs, fmt.Errorf("selection: '%s' is not a known achievement%s", id, idHint(former, id, sortedKeys(achs))))
				continue
			}
			if _, twice := rs.selected[id]; twice {
				errs = append(errs, fmt.Errorf("selection: %s is listed twice; choose one wording", id))
				continue
			}
			b := rs.pickBullet(a)
			if hasSlug {
				b = nil
				var known []string
				for _, x := range asList(a["bullets"]) {
					xm := asMap(x)
					if xid := asStr(xm["id"]); xid != "" && !asBool(xm["hide"]) {
						known = append(known, xid)
						if xid == slug {
							b = xm
						}
					}
				}
				if b == nil {
					errs = append(errs, fmt.Errorf("selection: %s has no bullet '%s' to print%s", id, slug, didYouMean(slug, known)))
					continue
				}
			} else if b == nil {
				errs = append(errs, fmt.Errorf("selection: %s has no bullet to print", id))
				continue
			}
			rs.selected[id] = selectedBullet{order: i, bullet: b}
		}
	}
	return errors.Join(errs...)
}

// checkSelected fails when a selected bullet was not printed.
func (rs *resolver) checkSelected() error {
	errs := append([]error{}, rs.errs...)
	for _, id := range sortedKeys2(rs.selected) {
		if containsStr(rs.man.Included["achievements"], id) {
			continue
		}
		reason := "its role or project is not shown"
		for _, l := range rs.man.LeftOut {
			if l.ID == id {
				reason = l.Reason
			}
		}
		errs = append(errs, fmt.Errorf("selection: %s cannot be printed: %s", id, reason))
	}
	return errors.Join(errs...)
}
