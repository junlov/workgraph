package workgraph

import (
	"regexp"
	"strings"
)

// MarkdownExporter writes a clean, readable Markdown resume.
type MarkdownExporter struct{}

func (MarkdownExporter) Name() string      { return "markdown" }
func (MarkdownExporter) Extension() string { return ".md" }

var schemeRe = regexp.MustCompile(`^https?://`)

func plainURL(u string) string { return schemeRe.ReplaceAllString(u, "") }

func mdDates(dateLabel, start, end string) string {
	if dateLabel != "" {
		return dateLabel
	}
	if start == "" && end == "" {
		return ""
	}
	if end == "present" {
		end = "Present"
	}
	if end == "" {
		return start
	}
	if start == "" {
		return end
	}
	return start + " - " + end
}

func (MarkdownExporter) Export(res *ResolvedResume) ([]byte, error) {
	var b strings.Builder
	labelCurrent := res.RenderBool("label_current_role_bullets", false)
	b.WriteString("# " + res.Person.Name + "\n\n")
	if res.Headline != "" {
		b.WriteString("**" + res.Headline + "**\n\n")
	}
	var contact []string
	if res.Person.Location != "" {
		contact = append(contact, res.Person.Location)
	}
	if res.Person.Email != "" {
		contact = append(contact, res.Person.Email)
	}
	if res.Person.Website != "" {
		contact = append(contact, plainURL(res.Person.Website))
	}
	if res.Person.LinkedIn != "" {
		contact = append(contact, plainURL(res.Person.LinkedIn))
	}
	if res.Person.GitHub != "" {
		contact = append(contact, plainURL(res.Person.GitHub))
	}
	if len(contact) > 0 {
		b.WriteString(strings.Join(contact, " | ") + "\n\n")
	}
	var summary []string
	if res.Summary != "" {
		summary = append(summary, res.Summary)
	}
	if res.RenderBool("show_work_authorization", false) && res.Person.WorkAuthorization != "" {
		summary = append(summary, res.Person.WorkAuthorization)
	}
	if len(summary) > 0 {
		b.WriteString("## Summary\n\n" + strings.Join(summary, "\n\n") + "\n\n")
	}
	if len(res.Skills) > 0 {
		b.WriteString("## Skills\n\n")
		for _, s := range res.Skills {
			b.WriteString("- **" + s.Label + ":** " + s.Details + "\n")
		}
		b.WriteString("\n")
	}
	if len(res.Experience) > 0 {
		b.WriteString("## Experience\n\n")
		for _, e := range res.Experience {
			b.WriteString("### " + e.Position + ", " + e.Company + "\n\n")
			var meta []string
			if d := mdDates(e.DateLabel, e.StartDate, e.EndDate); d != "" {
				meta = append(meta, d)
			}
			if e.Location != "" {
				meta = append(meta, e.Location)
			}
			if e.ProgressionNote != "" {
				meta = append(meta, e.ProgressionNote)
			}
			if len(meta) > 0 {
				b.WriteString("*" + strings.Join(meta, " | ") + "*\n\n")
			}
			if e.Summary != "" {
				b.WriteString(e.Summary + "\n\n")
			}
			for _, bl := range e.Bullets {
				b.WriteString("- " + bulletText(bl, labelCurrent && e.Current) + "\n")
			}
			b.WriteString("\n")
		}
	}
	if len(res.Projects) > 0 {
		b.WriteString("## " + res.ProjectsSectionTitle + "\n\n")
		for _, p := range res.Projects {
			b.WriteString("### " + p.Name + "\n\n")
			if d := mdDates("", p.StartDate, p.EndDate); d != "" {
				b.WriteString("*" + d + "*\n\n")
			}
			for _, bl := range p.Bullets {
				b.WriteString("- " + bl.Text + "\n")
			}
			b.WriteString("\n")
		}
	}
	if len(res.Certifications) > 0 {
		b.WriteString("## Certifications\n\n")
		for _, c := range res.Certifications {
			b.WriteString("- " + c + "\n")
		}
		b.WriteString("\n")
	}
	if len(res.Education) > 0 {
		b.WriteString("## Education\n\n")
		for _, e := range res.Education {
			line := "**" + e.Degree + "**"
			if e.Area != "" {
				line = "**" + e.Degree + " in " + e.Area + "**"
			}
			line += ", " + e.Institution
			if e.EndDate != "" {
				line += " (" + e.EndDate + ")"
			}
			b.WriteString("- " + line + "\n")
		}
		b.WriteString("\n")
	}
	if len(res.Languages) > 0 {
		var parts []string
		for _, l := range res.Languages {
			parts = append(parts, l.Name+" ("+l.Proficiency+")")
		}
		b.WriteString("## Languages\n\n" + strings.Join(parts, " | ") + "\n")
	}
	return []byte(strings.TrimRight(b.String(), "\n") + "\n"), nil
}
