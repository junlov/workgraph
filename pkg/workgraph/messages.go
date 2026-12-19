package workgraph

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// Date patterns as LinkML compiles PartialDate and RoleEndDate.
const (
	partialDatePattern = `^\d{4}(-(0[1-9]|1[0-2]))?$`
	endDatePattern     = `^(\d{4}(-(0[1-9]|1[0-2]))?|present)$`
)

var partialDate = regexp.MustCompile(partialDatePattern)

// schemaMessage words one schema error, with a hint for the mistakes people make most.
func schemaMessage(e *jsonschema.ValidationError, schema any) string {
	switch k := e.ErrorKind.(type) {
	case *kind.Pattern:
		switch k.Want {
		case partialDatePattern:
			return fmt.Sprintf("'%s' is not a date; write YYYY or YYYY-MM", k.Got)
		case endDatePattern:
			return fmt.Sprintf("'%s' is not a date; write YYYY, YYYY-MM or present", k.Got)
		}
	case *kind.AdditionalProperties:
		known := schemaProperties(schema, e.SchemaURL)
		parts := make([]string, len(k.Properties))
		for i, p := range k.Properties {
			parts[i] = fmt.Sprintf("field '%s' not allowed%s", p, didYouMean(p, known))
		}
		return strings.Join(parts, "; ")
	}
	return e.ErrorKind.LocalizedString(message.NewPrinter(language.English))
}

// schemaProperties lists the property names of the schema object that location points to.
func schemaProperties(schema any, location string) []string {
	_, pointer, _ := strings.Cut(location, "#")
	if p, err := url.PathUnescape(pointer); err == nil {
		pointer = p
	}
	for _, part := range strings.Split(strings.Trim(pointer, "/"), "/") {
		if part != "" {
			schema = asMap(schema)[strings.NewReplacer("~1", "/", "~0", "~").Replace(part)]
		}
	}
	return sortedKeys(asMap(asMap(schema)["properties"]))
}

// didYouMean suggests the closest candidate, if one is close enough to be a typo.
func didYouMean(got string, candidates []string) string {
	best, bestDist := "", 3
	for _, c := range candidates {
		if d := editDistance(got, c); d < bestDist && d*3 <= len(got) {
			best, bestDist = c, d
		}
	}
	if best == "" {
		return ""
	}
	return fmt.Sprintf(" (did you mean '%s'?)", best)
}

// editDistance is the Levenshtein distance between two strings, in bytes.
func editDistance(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(a); i++ {
		prev := row[0]
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cost := prev
			if a[i-1] != b[j-1] {
				cost++
			}
			prev = row[j]
			row[j] = min(cost, row[j]+1, row[j-1]+1)
		}
	}
	return row[len(b)]
}

var unreadableFile = regexp.MustCompile(`^[^/]+/([^/]+)\.ya?ml: (invalid YAML|record must be)`)

// unreadableIDs lists records whose file could not be read, so that references
// to them are not reported as a second problem.
func unreadableIDs(errs []string) map[string]bool {
	out := map[string]bool{}
	for _, e := range errs {
		if m := unreadableFile.FindStringSubmatch(e); m != nil {
			out[m[1]] = true
		}
	}
	return out
}
