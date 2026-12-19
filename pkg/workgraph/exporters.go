package workgraph

import (
	"fmt"
	"sort"
	"sync"
)

// Exporter turns a ResolvedResume into one output format.
type Exporter interface {
	Name() string
	Extension() string
	Export(resolved *ResolvedResume) ([]byte, error)
}

var (
	exportersMu sync.RWMutex
	exporters   = map[string]Exporter{}
)

// RegisterExporter adds or replaces an exporter by name.
func RegisterExporter(e Exporter) {
	exportersMu.Lock()
	defer exportersMu.Unlock()
	exporters[e.Name()] = e
}

// GetExporter returns the exporter registered under name.
func GetExporter(name string) (Exporter, error) {
	exportersMu.RLock()
	defer exportersMu.RUnlock()
	e, ok := exporters[name]
	if !ok {
		return nil, fmt.Errorf("unknown export format '%s'; available: %v", name, listExportersLocked())
	}
	return e, nil
}

func listExportersLocked() []string {
	names := make([]string, 0, len(exporters))
	for n := range exporters {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// ListExporters returns the registered exporter names, sorted.
func ListExporters() []string {
	exportersMu.RLock()
	defer exportersMu.RUnlock()
	return listExportersLocked()
}

// Export resolves nothing itself: it renders an already resolved resume.
func Export(resolved *ResolvedResume, format string) ([]byte, error) {
	e, err := GetExporter(format)
	if err != nil {
		return nil, err
	}
	return e.Export(resolved)
}

func init() {
	RegisterExporter(RenderCVExporter{})
	RegisterExporter(MarkdownExporter{})
	RegisterExporter(JSONResumeExporter{})
}

// bulletText returns the bullet text, prefixed with its bold label when labeled.
func bulletText(b Bullet, labeled bool) string {
	if labeled && b.Label != "" {
		return "**" + b.Label + ":** " + b.Text
	}
	return b.Text
}
