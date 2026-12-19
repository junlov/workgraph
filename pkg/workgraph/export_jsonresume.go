package workgraph

import (
	"encoding/json"
	"strings"
)

// JSONResumeExporter writes JSON Resume (https://jsonresume.org/schema) JSON.
type JSONResumeExporter struct{}

func (JSONResumeExporter) Name() string      { return "json-resume" }
func (JSONResumeExporter) Extension() string { return ".json" }

func isoDate(d string) string {
	if d == "present" {
		return ""
	}
	return d
}

func (JSONResumeExporter) Export(res *ResolvedResume) ([]byte, error) {
	labelCurrent := res.RenderBool("label_current_role_bullets", false)
	basics := map[string]any{
		"name":  res.Person.Name,
		"label": res.Headline,
		"email": res.Person.Email,
	}
	if res.Person.Website != "" {
		basics["url"] = res.Person.Website
	}
	if res.Person.Location != "" {
		basics["location"] = map[string]any{"address": res.Person.Location}
	}
	summary := res.Summary
	if res.RenderBool("show_work_authorization", false) && res.Person.WorkAuthorization != "" {
		summary = strings.TrimSpace(summary + " " + res.Person.WorkAuthorization)
	}
	if summary != "" {
		basics["summary"] = summary
	}
	profiles := []any{}
	if res.Person.LinkedIn != "" {
		profiles = append(profiles, map[string]any{"network": "LinkedIn", "username": usernameFrom(res.Person.LinkedIn, "linkedin.com/in"), "url": res.Person.LinkedIn})
	}
	if res.Person.GitHub != "" {
		profiles = append(profiles, map[string]any{"network": "GitHub", "username": usernameFrom(res.Person.GitHub, "github.com"), "url": res.Person.GitHub})
	}
	if len(profiles) > 0 {
		basics["profiles"] = profiles
	}

	work := []any{}
	for _, e := range res.Experience {
		w := map[string]any{"name": e.Company, "position": e.Position}
		if e.Location != "" {
			w["location"] = e.Location
		}
		if e.DateLabel != "" {
			w["description"] = e.DateLabel
		} else {
			if e.StartDate != "" {
				w["startDate"] = e.StartDate
			}
			if ed := isoDate(e.EndDate); ed != "" {
				w["endDate"] = ed
			}
		}
		if e.Summary != "" {
			w["summary"] = e.Summary
		}
		hl := []string{}
		for _, b := range e.Bullets {
			t := b.Text
			if labelCurrent && e.Current && b.Label != "" {
				t = b.Label + ": " + b.Text
			}
			hl = append(hl, t)
		}
		if len(hl) > 0 {
			w["highlights"] = hl
		}
		work = append(work, w)
	}

	projects := []any{}
	for _, p := range res.Projects {
		pm := map[string]any{"name": p.Name}
		if p.StartDate != "" {
			pm["startDate"] = p.StartDate
		}
		if ed := isoDate(p.EndDate); ed != "" {
			pm["endDate"] = ed
		}
		hl := []string{}
		for _, b := range p.Bullets {
			hl = append(hl, b.Text)
		}
		if len(hl) > 0 {
			pm["highlights"] = hl
		}
		projects = append(projects, pm)
	}

	skills := []any{}
	for _, s := range res.Skills {
		var kw []string
		for _, k := range strings.Split(s.Details, ",") {
			if k = strings.TrimSpace(k); k != "" {
				kw = append(kw, k)
			}
		}
		skills = append(skills, map[string]any{"name": s.Label, "keywords": kw})
	}

	certs := []any{}
	for _, c := range res.Certifications {
		certs = append(certs, map[string]any{"name": c})
	}

	edu := []any{}
	for _, e := range res.Education {
		em := map[string]any{"institution": e.Institution, "studyType": e.Degree}
		if e.Area != "" {
			em["area"] = e.Area
		}
		if e.EndDate != "" {
			em["endDate"] = e.EndDate
		}
		edu = append(edu, em)
	}

	langs := []any{}
	for _, l := range res.Languages {
		langs = append(langs, map[string]any{"language": l.Name, "fluency": l.Proficiency})
	}

	doc := map[string]any{
		"$schema":      "https://raw.githubusercontent.com/jsonresume/resume-schema/v1.0.0/schema.json",
		"basics":       basics,
		"work":         work,
		"projects":     projects,
		"skills":       skills,
		"certificates": certs,
		"education":    edu,
		"languages":    langs,
		"meta":         map[string]any{"x-workgraph-resume": res.ResumeID},
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}
