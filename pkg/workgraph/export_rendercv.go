package workgraph

import (
	"bytes"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// RenderCVExporter writes RenderCV v2.8 YAML.
type RenderCVExporter struct{}

func (RenderCVExporter) Name() string      { return "rendercv" }
func (RenderCVExporter) Extension() string { return ".yaml" }

const renderCVHeader = "# yaml-language-server: $schema=https://raw.githubusercontent.com/rendercv/rendercv/refs/tags/v2.8/schema.json\n"

func usernameFrom(url, marker string) string {
	if url == "" {
		return ""
	}
	re := regexp.MustCompile(regexp.QuoteMeta(marker) + "/?([^/?#]+)/?$")
	if m := re.FindStringSubmatch(url); m != nil {
		return m[1]
	}
	return url
}

type literal string

func mapNode() *yaml.Node { return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"} }

func addNode(m *yaml.Node, key string, v *yaml.Node) {
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, v)
}

func scalar(v string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v} }

func literalNode(v string) *yaml.Node {
	style := yaml.LiteralStyle
	if strings.Contains(v, "\n") && !strings.HasSuffix(v, "\n") {
		// PyYAML writes "|-" when the string has no trailing newline.
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v, Style: style}
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v, Style: style}
}

func boolNode(b bool) *yaml.Node {
	if b {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"}
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "false"}
}

func seqNode() *yaml.Node { return &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"} }

// anyNode converts a generic value (e.g. a design override) into a yaml.Node.
func anyNode(v any) *yaml.Node {
	n := &yaml.Node{}
	_ = n.Encode(v)
	return n
}

func defaultDesign() *yaml.Node {
	d := mapNode()
	addNode(d, "theme", scalar("classic"))
	page := mapNode()
	for _, kv := range [][2]string{{"size", "us-letter"}, {"top_margin", "0.5in"}, {"bottom_margin", "0.45in"},
		{"left_margin", "0.6in"}, {"right_margin", "0.6in"}} {
		addNode(page, kv[0], scalar(kv[1]))
	}
	addNode(page, "show_footer", boolNode(false))
	addNode(page, "show_top_note", boolNode(false))
	addNode(d, "page", page)
	typ := mapNode()
	addNode(typ, "alignment", scalar("justified-with-no-hyphenation"))
	addNode(d, "typography", typ)
	header := mapNode()
	addNode(header, "space_below_name", scalar("0.4cm"))
	addNode(header, "space_below_headline", scalar("0.4cm"))
	addNode(header, "space_below_connections", scalar("0.45cm"))
	conn := mapNode()
	addNode(conn, "show_icons", boolNode(false))
	addNode(conn, "display_urls_instead_of_usernames", boolNode(true))
	addNode(header, "connections", conn)
	addNode(d, "header", header)
	links := mapNode()
	addNode(links, "show_external_link_icon", boolNode(false))
	addNode(d, "links", links)
	sections := mapNode()
	addNode(sections, "show_time_spans_in", seqNode())
	addNode(d, "sections", sections)
	entries := mapNode()
	addNode(entries, "degree_width", scalar("0cm"))
	addNode(d, "entries", entries)
	templates := mapNode()
	edu := mapNode()
	addNode(edu, "main_column", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Style: yaml.LiteralStyle,
		Value: "**DEGREE in AREA**, INSTITUTION\nSUMMARY\nHIGHLIGHTS\n"})
	addNode(edu, "degree_column", scalar(""))
	addNode(templates, "education_entry", edu)
	addNode(d, "templates", templates)
	return d
}

// mergeNodes deep-merges override mapping b into mapping a.
func mergeNodes(a, b *yaml.Node) *yaml.Node {
	if a.Kind != yaml.MappingNode || b.Kind != yaml.MappingNode {
		return b
	}
	for i := 0; i+1 < len(b.Content); i += 2 {
		key, val := b.Content[i], b.Content[i+1]
		found := false
		for j := 0; j+1 < len(a.Content); j += 2 {
			if a.Content[j].Value == key.Value {
				a.Content[j+1] = mergeNodes(a.Content[j+1], val)
				found = true
				break
			}
		}
		if !found {
			a.Content = append(a.Content, key, val)
		}
	}
	return a
}

func (RenderCVExporter) Export(res *ResolvedResume) ([]byte, error) {
	labelCurrent := res.RenderBool("label_current_role_bullets", false)

	cv := mapNode()
	addNode(cv, "name", scalar(res.Person.Name))
	addNode(cv, "headline", scalar(res.Headline))
	addNode(cv, "location", scalar(res.Person.Location))
	addNode(cv, "email", scalar(res.Person.Email))
	if res.Person.Website != "" {
		addNode(cv, "website", scalar(res.Person.Website))
	}
	socials := seqNode()
	if res.Person.LinkedIn != "" {
		s := mapNode()
		addNode(s, "network", scalar("LinkedIn"))
		addNode(s, "username", scalar(usernameFrom(res.Person.LinkedIn, "linkedin.com/in")))
		socials.Content = append(socials.Content, s)
	}
	if res.Person.GitHub != "" {
		s := mapNode()
		addNode(s, "network", scalar("GitHub"))
		addNode(s, "username", scalar(usernameFrom(res.Person.GitHub, "github.com")))
		socials.Content = append(socials.Content, s)
	}
	if len(socials.Content) > 0 {
		addNode(cv, "social_networks", socials)
	}

	sections := mapNode()
	var summaryLines []string
	if res.Summary != "" {
		summaryLines = append(summaryLines, res.Summary)
	}
	if res.RenderBool("show_work_authorization", false) && res.Person.WorkAuthorization != "" {
		summaryLines = append(summaryLines, res.Person.WorkAuthorization)
	}
	if len(summaryLines) > 0 {
		s := seqNode()
		for _, l := range summaryLines {
			s.Content = append(s.Content, scalar(l))
		}
		addNode(sections, "Summary", s)
	}
	if len(res.Skills) > 0 {
		s := seqNode()
		for _, l := range res.Skills {
			m := mapNode()
			addNode(m, "label", scalar(l.Label))
			addNode(m, "details", scalar(l.Details))
			s.Content = append(s.Content, m)
		}
		addNode(sections, "Skills", s)
	}
	if len(res.Experience) > 0 {
		s := seqNode()
		for _, e := range res.Experience {
			m := mapNode()
			addNode(m, "company", scalar(e.Company))
			pos := e.Position
			if e.ProgressionNote != "" {
				pos = pos + "\n(" + e.ProgressionNote + ")"
			}
			if strings.Contains(pos, "\n") {
				addNode(m, "position", literalNode(pos))
			} else {
				addNode(m, "position", scalar(pos))
			}
			if e.Location != "" {
				addNode(m, "location", scalar(e.Location))
			}
			if e.DateLabel != "" {
				addNode(m, "date", scalar(e.DateLabel))
			} else {
				addNode(m, "start_date", scalar(e.StartDate))
				addNode(m, "end_date", scalar(e.EndDate))
			}
			if e.Summary != "" {
				addNode(m, "summary", scalar(e.Summary))
			}
			if len(e.Bullets) > 0 {
				h := seqNode()
				labeled := labelCurrent && e.Current
				for _, b := range e.Bullets {
					h.Content = append(h.Content, scalar(bulletText(b, labeled)))
				}
				addNode(m, "highlights", h)
			}
			s.Content = append(s.Content, m)
		}
		addNode(sections, "Experience", s)
	}
	if len(res.Projects) > 0 {
		s := seqNode()
		for _, p := range res.Projects {
			m := mapNode()
			addNode(m, "name", scalar(p.Name))
			if p.StartDate != "" {
				addNode(m, "start_date", scalar(p.StartDate))
				if p.EndDate != "" {
					addNode(m, "end_date", scalar(p.EndDate))
				}
			}
			if len(p.Bullets) > 0 {
				h := seqNode()
				for _, b := range p.Bullets {
					h.Content = append(h.Content, scalar(b.Text))
				}
				addNode(m, "highlights", h)
			}
			s.Content = append(s.Content, m)
		}
		addNode(sections, res.ProjectsSectionTitle, s)
	}
	if len(res.Certifications) > 0 {
		s := seqNode()
		for _, c := range res.Certifications {
			m := mapNode()
			addNode(m, "bullet", scalar(c))
			s.Content = append(s.Content, m)
		}
		addNode(sections, "Certifications", s)
	}
	if len(res.Education) > 0 {
		s := seqNode()
		for _, e := range res.Education {
			m := mapNode()
			addNode(m, "institution", scalar(e.Institution))
			if e.Area != "" {
				addNode(m, "area", scalar(e.Area))
			}
			addNode(m, "degree", scalar(e.Degree))
			if e.EndDate != "" {
				addNode(m, "end_date", scalar(e.EndDate))
			}
			s.Content = append(s.Content, m)
		}
		addNode(sections, "Education", s)
	}
	if len(res.Languages) > 0 {
		var parts []string
		for _, l := range res.Languages {
			parts = append(parts, l.Name+" ("+l.Proficiency+")")
		}
		s := seqNode()
		s.Content = append(s.Content, scalar(strings.Join(parts, " | ")))
		addNode(sections, "Languages", s)
	}
	addNode(cv, "sections", sections)

	design := defaultDesign()
	if rc := asMap(res.RenderOptions["rendercv"]); rc != nil {
		if d := asMap(rc["design"]); d != nil {
			design = mergeNodes(design, anyNode(d))
		}
	}
	if d := asMap(res.RenderOptions["design"]); d != nil {
		design = mergeNodes(design, anyNode(d))
	}

	locale := mapNode()
	addNode(locale, "language", scalar("english"))
	addNode(locale, "present", scalar("Present"))
	ma := seqNode()
	for _, m := range months {
		ma.Content = append(ma.Content, scalar(m))
	}
	addNode(locale, "month_abbreviations", ma)

	settings := mapNode()
	rcmd := mapNode()
	addNode(rcmd, "dont_generate_markdown", boolNode(true))
	addNode(rcmd, "dont_generate_html", boolNode(true))
	addNode(rcmd, "dont_generate_png", boolNode(true))
	addNode(settings, "render_command", rcmd)

	doc := mapNode()
	addNode(doc, "cv", cv)
	addNode(doc, "design", design)
	addNode(doc, "locale", locale)
	addNode(doc, "settings", settings)

	var buf bytes.Buffer
	buf.WriteString(renderCVHeader)
	buf.WriteString("# Generated by workgraph export from resume " + res.ResumeID + ". Do not edit by hand.\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	_ = enc.Close()
	return buf.Bytes(), nil
}
