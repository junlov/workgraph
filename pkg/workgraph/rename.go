package workgraph

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// RenameResult says what a rename changed, or would change on a dry run.
type RenameResult struct {
	Files    []string // changed files, under their new names
	Refs     int      // references updated in other records
	Mentions []string // file:line places that still name the old id in text or comments
}

// textEdit replaces the bytes [start, end) of a file.
type textEdit struct {
	start, end int
	text       string
}

// yamlFile is a YAML file edited in place, so that comments and layout survive.
type yamlFile struct {
	path  string
	src   []byte
	root  *yaml.Node
	edits []textEdit
}

func openYAML(path string) (*yamlFile, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return nil, err
	}
	f := &yamlFile{path: path, src: src, root: &yaml.Node{}}
	if len(doc.Content) > 0 {
		f.root = doc.Content[0]
	}
	return f, nil
}

// offset turns a node's line and column (in characters, from 1) into a byte offset.
func (f *yamlFile) offset(n *yaml.Node) int {
	off := 0
	for line := 1; line < n.Line; line++ {
		i := bytes.IndexByte(f.src[off:], '\n')
		if i < 0 {
			return len(f.src)
		}
		off += i + 1
	}
	if n.Line == 1 {
		off += len(f.src) - len(bytes.TrimPrefix(f.src, []byte("\ufeff")))
	}
	rest := []rune(string(f.src[off:]))
	return off + len(string(rest[:min(n.Column-1, len(rest))]))
}

// replace swaps the text of a scalar holding an id.
func (f *yamlFile) replace(n *yaml.Node, id string) error {
	at := f.offset(n)
	if at < len(f.src) && (f.src[at] == '"' || f.src[at] == '\'') {
		at++
	}
	if n.Kind != yaml.ScalarNode || !bytes.HasPrefix(f.src[at:], []byte(n.Value)) {
		return fmt.Errorf("%s:%d: cannot edit '%s' in place (anchor, alias or block text); change it by hand first", f.path, n.Line, n.Value)
	}
	f.edits = append(f.edits, textEdit{at, at + len(n.Value), id})
	return nil
}

func (f *yamlFile) insert(at int, text string) {
	f.edits = append(f.edits, textEdit{at, at, text})
}

// newline is the file's own line ending.
func (f *yamlFile) newline() string {
	if bytes.Contains(f.src, []byte("\r\n")) {
		return "\r\n"
	}
	return "\n"
}

func (f *yamlFile) bytes() []byte {
	sort.SliceStable(f.edits, func(i, j int) bool { return f.edits[i].start < f.edits[j].start })
	var out []byte
	last := 0
	for _, e := range f.edits {
		out = append(append(out, f.src[last:e.start]...), e.text...)
		last = e.end
	}
	return append(out, f.src[last:]...)
}

func field(m *yaml.Node, key string) (k, v *yaml.Node) {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil, nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i], m.Content[i+1]
		}
	}
	return nil, nil
}

// renameRecord changes a record's id and adds the old one to former_ids. When the
// record goes back to an id it had before, the two swap places.
func (f *yamlFile) renameRecord(rec *yaml.Node, oldID, newID string) error {
	idKey, idVal := field(rec, "id")
	if idVal == nil {
		return fmt.Errorf("%s: record '%s' has no id to change", f.path, oldID)
	}
	if err := f.replace(idVal, newID); err != nil {
		return err
	}
	_, former := field(rec, "former_ids")
	if former == nil {
		if rec.Style&yaml.FlowStyle != 0 {
			f.insert(f.offset(idKey), "former_ids: ["+oldID+"], ")
			return nil
		}
		// At the end of the id's line, after any comment there.
		at := f.offset(idVal)
		if i := bytes.Index(f.src[at:], []byte(f.newline())); i >= 0 {
			at += i
		} else {
			at = len(f.src)
		}
		f.insert(at, f.newline()+strings.Repeat(" ", idKey.Column-1)+"former_ids: ["+oldID+"]")
		return nil
	}
	if former.Kind != yaml.SequenceNode {
		return fmt.Errorf("%s:%d: cannot edit former_ids in place; write it as a list first", f.path, former.Line)
	}
	for _, n := range former.Content {
		if n.Value == newID {
			return f.replace(n, oldID)
		}
	}
	f.prepend(former, oldID)
	return nil
}

// prepend adds items at the start of a list, in its own style.
func (f *yamlFile) prepend(list *yaml.Node, items ...string) {
	at := f.offset(list)
	if list.Style&yaml.FlowStyle != 0 {
		text := strings.Join(items, ", ")
		if len(list.Content) > 0 {
			text += ", "
		}
		f.insert(at+1, text)
		return
	}
	indent := f.newline() + strings.Repeat(" ", list.Column-1)
	f.insert(at, "- "+strings.Join(items, indent+"- ")+indent)
}

// renameApprovals moves the record's approvals to its new name.
func (f *yamlFile) renameApprovals(list *yaml.Node, oldID, newID string) error {
	if _, inner := field(list, "approvals"); inner != nil {
		list = inner
	}
	if list.Kind != yaml.SequenceNode {
		return nil
	}
	for _, a := range list.Content {
		if _, w := field(a, "wording"); w != nil && (w.Value == oldID || strings.HasPrefix(w.Value, oldID+"#")) {
			if err := f.replace(w, newID+strings.TrimPrefix(w.Value, oldID)); err != nil {
				return err
			}
		}
	}
	return nil
}

// renameRefs updates the record's references to oldID and returns how many there were.
func (f *yamlFile) renameRefs(rec *yaml.Node, c Collection, target, oldID, newID string) (int, error) {
	n := 0
	for _, r := range c.refs() {
		if r.Target != target {
			continue
		}
		holders := []*yaml.Node{rec}
		if r.Inside != "" {
			holders = nil
			if _, inner := field(rec, r.Inside); inner != nil {
				holders = inner.Content
			}
		}
		var values []*yaml.Node
		for _, h := range holders {
			if _, v := field(h, r.Field); v != nil && v.Kind == yaml.SequenceNode {
				values = append(values, v.Content...)
			} else if v != nil {
				values = append(values, v)
			}
		}
		for _, x := range values {
			val := x.Value
			if x.Kind == yaml.AliasNode {
				val = x.Alias.Value
			}
			if val != oldID {
				continue
			}
			if x.Kind == yaml.AliasNode {
				return n, fmt.Errorf("%s:%d: cannot edit an alias to '%s'; write the id out first", f.path, x.Line, oldID)
			}
			if err := f.replace(x, newID); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

// Rename gives a record a new id: in the record, its file name and every reference
// to it. The old id is kept in former_ids. The knowledge base must pass its checks
// before and after; otherwise nothing is written. Text that mentions the old id is
// reported, not changed.
func Rename(path, oldID, newID string, dryRun bool) (*RenameResult, error) {
	before := Validate(path, nil)
	if !before.OK() {
		return nil, fmt.Errorf("the knowledge base must pass workgraph check before a rename (errors: %d)", before.ErrorCount())
	}
	kb := before.KB
	cols := kb.Collections(nil)
	var target Collection
	live := map[string]bool{}
	for _, c := range cols {
		recs := kb.records(c)
		for id := range recs {
			live[id] = true
		}
		if recs[oldID] != nil {
			target = c
		}
	}
	former := kb.formerIDs(cols)
	switch {
	case target.Key == "":
		return nil, fmt.Errorf("'%s' is not a known id%s", oldID, idHint(former, oldID, sortedKeys2(live)))
	case !recordID.MatchString(newID) || !strings.HasPrefix(newID, target.Prefix):
		return nil, fmt.Errorf("'%s' must be '%s' and a lowercase slug", newID, target.Prefix)
	case live[newID]:
		return nil, fmt.Errorf("'%s' is already the id of a record", newID)
	case former[newID] != "" && former[newID] != oldID:
		return nil, fmt.Errorf("'%s' is a former id of '%s'", newID, former[newID])
	}

	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	res := &RenameResult{}
	changed := map[string][]byte{} // path -> new content
	moved := [2]string{}           // the record's own file: old path, new path
	visit := func(f *yamlFile, rec *yaml.Node, c Collection) error {
		if _, id := field(rec, "id"); c.Key == target.Key && id != nil && id.Value == oldID {
			if err := f.renameRecord(rec, oldID, newID); err != nil {
				return err
			}
		}
		n, err := f.renameRefs(rec, c, target.Key, oldID, newID)
		res.Refs += n
		return err
	}
	mention := regexp.MustCompile(`(^|[^A-Za-z0-9-])` + regexp.QuoteMeta(oldID) + `($|[^A-Za-z0-9-])`)
	finish := func(f *yamlFile) {
		out, dest := f.src, f.path
		if len(f.edits) > 0 {
			out = f.bytes()
			if dest == moved[0] {
				dest = moved[1]
			}
			changed[dest] = out
			res.Files = append(res.Files, dest)
		}
		for i, line := range strings.Split(string(out), "\n") {
			if mention.MatchString(line) && !strings.Contains(line, "former_ids:") && strings.TrimSpace(line) != "- "+oldID {
				res.Mentions = append(res.Mentions, fmt.Sprintf("%s:%d", dest, i+1))
			}
		}
	}

	if info.IsDir() {
		for _, c := range cols {
			entries, _ := os.ReadDir(filepath.Join(path, c.Folder))
			for _, e := range entries {
				if strings.HasPrefix(e.Name(), ".") {
					continue
				}
				f, err := openYAML(filepath.Join(path, c.Folder, e.Name()))
				if err != nil {
					return nil, err
				}
				if ext := filepath.Ext(e.Name()); c.Key == target.Key && strings.TrimSuffix(e.Name(), ext) == oldID {
					moved = [2]string{f.path, filepath.Join(path, c.Folder, newID+ext)}
				}
				if err := visit(f, f.root, c); err != nil {
					return nil, err
				}
				finish(f)
			}
		}
		f, err := openYAML(filepath.Join(path, approvalsFile))
		if err == nil {
			err = f.renameApprovals(f.root, oldID, newID)
			finish(f)
		}
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	} else {
		f, err := openYAML(path)
		if err != nil {
			return nil, err
		}
		if err := f.renameApprovals(f.root, oldID, newID); err != nil {
			return nil, err
		}
		for _, c := range cols {
			_, coll := field(f.root, c.Key)
			if coll == nil {
				continue
			}
			recs := coll.Content
			if c.Singleton {
				recs = []*yaml.Node{coll}
			} else if coll.Kind == yaml.MappingNode {
				recs = nil
				for i := 0; i+1 < len(coll.Content); i += 2 {
					if c.Key == target.Key && coll.Content[i].Value == oldID {
						if err := f.replace(coll.Content[i], newID); err != nil {
							return nil, err
						}
					}
					recs = append(recs, coll.Content[i+1])
				}
			}
			for _, rec := range recs {
				if err := visit(f, rec, c); err != nil {
					return nil, err
				}
			}
		}
		finish(f)
	}

	if err := checkChanged(path, info.IsDir(), changed, moved[0]); err != nil {
		return nil, err
	}
	if dryRun {
		return res, nil
	}
	mode := os.FileMode(0o600)
	if moved[0] != "" {
		if fi, err := os.Stat(moved[0]); err == nil {
			mode = fi.Mode().Perm()
		}
	}
	for _, p := range res.Files { // existing files keep their own mode
		if err := os.WriteFile(p, changed[p], mode); err != nil {
			return nil, fmt.Errorf("rename stopped part way: %w", err)
		}
	}
	if moved[0] != "" {
		if err := os.Remove(moved[0]); err != nil {
			return nil, fmt.Errorf("rename stopped part way: %w", err)
		}
	}
	return res, nil
}

// checkChanged validates a copy of the knowledge base with the changes applied.
func checkChanged(path string, isDir bool, changed map[string][]byte, removed string) error {
	tmp, err := os.MkdirTemp("", "workgraph-rename-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	check := filepath.Join(tmp, "kb")
	if !isDir {
		check += ".yaml"
		err = os.WriteFile(check, changed[path], 0o600)
	} else {
		err = filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(path, p)
			if strings.HasPrefix(d.Name(), ".") && rel != "." {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			dest := filepath.Join(check, rel)
			if d.IsDir() {
				return os.MkdirAll(dest, 0o700)
			}
			if p == removed || changed[p] != nil {
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			return os.WriteFile(dest, b, 0o600)
		})
		for p, b := range changed {
			if err == nil {
				rel, _ := filepath.Rel(path, p)
				err = os.WriteFile(filepath.Join(check, rel), b, 0o600)
			}
		}
	}
	if err != nil {
		return err
	}
	if r := Validate(check, nil); !r.OK() {
		return fmt.Errorf("nothing changed: the result would fail its checks: %s", strings.Join(append(r.Errors, r.SchemaOutput), "; "))
	}
	return nil
}
