package workgraph

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Version is the workgraph version, written into snapshots.
const Version = "0.3.1"

// snapshotManifest is a manifest that also names what the snapshot was made from.
type snapshotManifest struct {
	Manifest
	WorkgraphVersion string            `json:"workgraph_version"`
	RecordsSHA256    string            `json:"records_sha256"`
	JDSHA256         string            `json:"jd_sha256,omitempty"`
	Files            map[string]string `json:"files"` // file name -> sha256
}

func byteHash(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func textHash(s string) string { return byteHash([]byte(s)) }

// recordsHash is the same for the same records in either storage layout.
func recordsHash(kb KB) (string, error) {
	used := map[string]any{}
	for k, v := range kb {
		if k == "approvals" { // approving text does not change the records
			continue
		}
		if m, isMap := v.(map[string]any); v != nil && !(isMap && len(m) == 0) {
			used[k] = v
		}
	}
	b, err := json.Marshal(used)
	return byteHash(b), err
}

func indentedJSON(v any) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	return append(b, '\n'), err
}

// Snapshot writes to dir exactly what one application says: the resolved resume,
// its manifest, the RenderCV file and, unless jd is nil, the job description.
// It never overwrites a file. The knowledge base must already have passed Validate.
// When the knowledge base uses approvals, every printed wording must be approved.
func Snapshot(kb KB, resumeID string, jd []byte, dir string) error {
	return SnapshotSelected(kb, resumeID, jd, nil, dir)
}

// SnapshotSelected is Snapshot with a selection, which it saves as selection.yaml.
func SnapshotSelected(kb KB, resumeID string, jd []byte, sel *Selection, dir string) error {
	res, err := ResolveSelected(kb, resumeID, string(jd), nil, sel)
	if err != nil {
		return err
	}
	if drafts := Unapproved(kb, res.Manifest.Wordings); len(drafts) > 0 {
		names := make([]string, len(drafts))
		for i, w := range drafts {
			names[i] = w.Name
		}
		return fmt.Errorf("not approved: %s (see workgraph approve)", strings.Join(names, ", "))
	}
	resolved, err := indentedJSON(res)
	if err != nil {
		return err
	}
	cv, err := Export(res, "rendercv")
	if err != nil {
		return err
	}
	records, err := recordsHash(kb)
	if err != nil {
		return err
	}
	files := map[string][]byte{"resolved.json": resolved, "cv.yaml": cv}
	m := snapshotManifest{Manifest: res.Manifest, WorkgraphVersion: Version, RecordsSHA256: records, Files: map[string]string{}}
	if jd != nil {
		files["job.txt"] = jd
		m.JDSHA256 = byteHash(jd)
	}
	if sel != nil {
		files["selection.yaml"] = sel.raw
	}
	for name, b := range files {
		m.Files[name] = byteHash(b)
	}
	if files["manifest.json"], err = indentedJSON(m); err != nil {
		return err
	}

	for _, name := range []string{"manifest.json", "resolved.json", "cv.yaml", "job.txt", "selection.yaml"} {
		old, err := os.ReadFile(filepath.Join(dir, name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		// The job description and the selection may have been saved here first.
		if name == "job.txt" && (jd == nil || bytes.Equal(old, jd)) || name == "selection.yaml" && sel != nil && bytes.Equal(old, sel.raw) {
			delete(files, name)
			continue
		}
		if name == "selection.yaml" && sel == nil {
			return fmt.Errorf("%s is here but was not used; pass it with --select", filepath.Join(dir, name))
		}
		return fmt.Errorf("%s already exists; a snapshot is never overwritten", filepath.Join(dir, name))
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var written []string
	for _, name := range sortedKeys2(files) {
		p := filepath.Join(dir, name)
		if err := writeNew(p, files[name]); err != nil {
			for _, w := range written {
				os.Remove(w)
			}
			return err
		}
		written = append(written, p)
	}
	return nil
}

// writeNew writes a file that must not exist yet, and leaves nothing behind on failure.
func writeNew(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err = errors.Join(err, f.Close()); err != nil {
		os.Remove(path)
	}
	return err
}

// LoadResolved reads a resolved resume saved by workgraph resolve or snapshot.
// It returns nil, without an error, when path is something else, such as a knowledge base.
func LoadResolved(path string) (*ResolvedResume, error) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return nil, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var probe struct {
		ResumeID string `json:"resume_id"`
	}
	if json.Unmarshal(b, &probe) != nil || probe.ResumeID == "" {
		return nil, nil
	}
	var res ResolvedResume
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(&res); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	res.RenderOptions = asMap(plainNumbers(res.RenderOptions))
	return &res, nil
}

// plainNumbers turns JSON numbers back into the Go types YAML decoding gives.
func plainNumbers(v any) any {
	switch t := v.(type) {
	case json.Number:
		if i, err := t.Int64(); err == nil {
			return int(i)
		}
		f, _ := t.Float64()
		return f
	case map[string]any:
		for k := range t {
			t[k] = plainNumbers(t[k])
		}
	case []any:
		for i := range t {
			t[i] = plainNumbers(t[i])
		}
	}
	return v
}
