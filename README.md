# workgraph

**workgraph** is a plain-YAML career graph and a fast Go CLI that compiles your work history into tailored resumes.

Write each part of your work history once: companies, roles, achievements, the bullets you use for them, skills, projects, certifications, education and languages. Then add one `Resume` record per kind of job you apply for. `workgraph` checks the graph, picks and orders the right records for a resume (optionally ranked against a job description), and exports it as [RenderCV](https://github.com/rendercv/rendercv) YAML, Markdown or [JSON Resume](https://jsonresume.org). Bullet text is copied exactly as you wrote it; workgraph never writes new claims. A manifest lists the record IDs behind every resume.

The bundled example describes a fictional engineer, Alex Rivera, and contains no real personal data.

## Architecture: Go core, LinkML / ohi / RenderCV at the edges

```
  Edges (external CLIs, not needed at runtime)        Core (Go, one binary: workgraph)
  -------------------------------------------        --------------------------------------
  schema/workgraph.yaml  (LinkML source)              workgraph check      load + JSON Schema + cross-references + taxonomy
        | gen-json-schema                             workgraph resolve    KB + Resume (+ JD) -> resolved.json
        v                                             workgraph export     resolved resume -> rendercv | markdown | json-resume
  schema/workgraph.schema.json  ------------------->  workgraph ats        PDF parseability + JD keyword coverage
  (embedded in the binary)                            workgraph exporters  list output formats

  ohi.yaml  -> ohi install   (pins the mapped standard ontologies; documentation only)
  RenderCV  -> rendercv render cv.yaml   (turns the rendercv export into a PDF)
```

The [LinkML](https://linkml.io) schema is the source of truth. `make schema-json` compiles it to JSON Schema, which is committed and embedded in the Go binary, so running `workgraph` needs no Python. Python is only needed if you edit the LinkML schema and want to regenerate the JSON Schema.

The pipeline has four steps:

1. **Load**: a `records/` folder (one YAML file per record) or a single knowledge-base YAML file, plus an optional `taxonomy.yaml` and `collections.yaml`.
2. **Check**: the embedded JSON Schema (required fields, types, date formats, unknown fields, ID pattern), plus file names, ID prefixes, duplicate IDs and YAML keys, broken references, dates out of order, and your optional taxonomy lists. A bullet tag that matches no resume focus is a warning.
3. **Resolve**: `Resolve(kb, resumeID, jdText, scorer)` picks and orders records for one resume and returns a renderer-agnostic `ResolvedResume` with a manifest of included IDs and left-out IDs with the reason for each.
4. **Export**: an `Exporter` turns the resolved resume into a format.

## Quickstart

```bash
go build -o workgraph ./cmd/workgraph

./workgraph check examples/records                       # folder layout
./workgraph check examples/workgraph_kb.example.yaml     # single-file layout
./workgraph resolve examples/records --resume RES-fde-ai --out out/resolved.json
./workgraph export examples/records --resume RES-fde-ai --format rendercv --out out/cv.yaml --manifest out/manifest.json
./workgraph export examples/records --resume RES-fde-ai --format markdown --out out/resume.md
./workgraph export examples/records --resume RES-fde-ai --format json-resume --out out/resume.json
(cd out && rendercv render cv.yaml)
./workgraph snapshot examples/records --resume RES-fde-ai --out applications/2026-01-example
./workgraph ats out/rendercv_output/*.pdf --kb examples/records
./workgraph rename examples/records SKILL-dbt SKILL-dbt-core --dry-run
./workgraph exporters
```

`--resume` may be left out when the knowledge base has only one resume.

Add `--jd job.txt` to `workgraph resolve` or `workgraph export` to rank achievements against a job description.

Or run the whole pipeline with `make all` (build, check, export all formats, render with RenderCV, ATS-check, `go test`).

## Core model

| Record | ID prefix | Folder | What it holds |
|---|---|---|---|
| Person | `PER-` | `person/` | Name, email, location, links |
| Company | `COMP-` | `companies/` | An employer, client, or independent practice |
| Role | `ROLE-` | `roles/` | A position at a company: `title`, optional `alt_titles`, `company`, optional `team`, `start_date`, `end_date`, `location`, `summary`, `kind`, optional `parent_role` for promotions and role changes |
| Achievement | `ACH-` | `achievements/` | One piece of work in a `role` or `project`: `title`, optional STAR notes, `metrics`, `skills`, `bullets`, optional `source` |
| Bullet | (inside an Achievement) | | `text`, optional `id`, optional `label`, optional `tags` |
| Skill | `SKILL-` | `skills/` | `name`, `category`, optional `aliases`, optional `hide: true` |
| Project | `PRJ-` | `projects/` | A side, independent, or open-source project |
| Certification | `CERT-` | `certifications/` | A credential, optional `status` |
| Education | `EDU-` | `education/` | A degree or program |
| Language | `LANG-` | `languages/` | A spoken language and proficiency |
| Resume | `RES-` | `resumes/` | A tailored resume: `focus`, `headline`, `summary`, optional lists to include, filters and `render_options` |

A role looks like this:

```yaml
# roles/ROLE-northwind-fde.yaml
id: ROLE-northwind-fde
title: Forward Deployed Engineer
alt_titles:
  - title: Solutions Engineer
    focus: solutions
company: COMP-northwind-labs
team: Platform Engineering
start_date: 2025-03
end_date: present
```

Promotions and role changes are modeled as another `Role` at the same company, optionally linked with `parent_role`. `workgraph check` fails if a child role names a different company from its parent, because its bullets print under the parent.

IDs are an uppercase prefix, a hyphen, and a lowercase slug, for example `ACH-northwind-dbt-pipeline`. The pattern `^[A-Z][A-Z0-9]*-[a-z0-9]+(-[a-z0-9]+)*$` accepts any prefix, so new record types (`PUB-`, `TALK-`, `AWARD-`) need no schema change.

### Extra record types

Declare them in `records/collections.yaml` (or a top-level `collections:` block in a single-file KB), and every command accepts them:

```yaml
- folder: talks
  prefix: TALK-
  refs:                                 # optional: fields that hold ids of other records
    - {field: role, target: roles}
    - {field: skills, target: skills}
```

`workgraph check` covers their file names, IDs and the references you declare, not their other fields, and they are not printed on resumes. In Go, you can pass `LoadOptions{Collections: cols}` instead.

### Renaming a record

```bash
./workgraph rename records ROLE-northwind-fde ROLE-northwind-engineer --dry-run
./workgraph rename records ROLE-northwind-fde ROLE-northwind-engineer
```

This changes the record, its file name and every reference to it, and keeps comments and layout. The old ID goes into the record's `former_ids`, so a reference that still uses it gets an error naming the new ID. Nothing is written unless the knowledge base passes `workgraph check` before and after. Text that mentions the old ID is listed, not changed.

`hide: true` keeps something in your history without putting it on resumes by default.

### Resume filters and render options

```yaml
# resumes/RES-example.yaml
id: RES-example
focus: fde
headline: Forward Deployed Engineer
exclude_role_kinds: [contract]          # roles with these kinds are left off
exclude_cert_statuses: [expired]        # certifications with these statuses are left off
render_options:                         # free-form map read by exporters
  label_current_role_bullets: true      # print the current role's bullets as "**Label:** text"
  show_work_authorization: false        # add Person.work_authorization under the summary
  rendercv:
    design:
      theme: classic                    # deep-merged over the built-in RenderCV design
```

### Categories are open strings; your taxonomy is optional

Fields that classify records (`disciplines`, `Skill.category`, `Resume.focus`, `Role.show_on`, `good_for`, `Role.kind`, `Certification.status`, `Language.proficiency`, `Company.company_type`, `ExternalCode.vocabulary`) are plain strings. Add `records/taxonomy.yaml` (or a top-level `taxonomy:` block in a single-file KB) to have your own lists checked. A list that is absent accepts any non-empty string; a list that is present must contain every value your records use.

### How a resume is built

- A Resume uses the roles, achievements, projects, certifications and education it lists, in that order. A list it leaves out defaults to everything that isn't hidden; an empty list (`certifications: []`) means none.
- Records with `hide: true` stay in the knowledge base but are left off resumes. A hidden child role's achievements still appear under its visible parent role. `exclude_role_kinds` and `show_on` do leave out a child role's achievements.
- Each achievement prints one bullet: a bullet tagged with the resume's `focus` if there is one, otherwise its first bullet that isn't hidden.
- `max_bullets_per_role` caps bullets per role. Without a JD, the cap keeps the first bullets in `sort_order`. With a JD, it keeps the highest-scoring bullets, which stay in `sort_order`.
- Default JD score = `weight` + 2 per priority discipline + 3 per highlighted skill + 2 per skill named in the JD + 1 per discipline named in the JD + 1 if the resume's focus is in the achievement's `good_for` list. Ties break by `sort_order`, then ID.

## Keeping what you sent

`workgraph snapshot` saves one application to a folder:

```bash
./workgraph snapshot records --resume RES-fde-ai --jd job.txt --out applications/2026-01-example-fde
```

| File | What it holds |
|---|---|
| `resolved.json` | All the text of the resume |
| `cv.yaml` | The RenderCV file |
| `job.txt` | The job description, when you pass `--jd` |
| `manifest.json` | The records used and left out, the hash of every printed wording, the workgraph version, and the hashes of the records, the job description and the files |

A snapshot is never overwritten. The folder can hold other files, such as a cover letter. To export it again after your records change:

```bash
./workgraph export applications/2026-01-example-fde/resolved.json --format markdown --out resume.md
```

To follow one wording over time, give its bullet an `id`:

```yaml
# achievements/ACH-northwind-dbt-pipeline.yaml
bullets:
  - id: short
    text: Built dbt pipelines with 400+ tests that load finance data nightly.
```

The manifest then names it `ACH-northwind-dbt-pipeline#short`. The name stays the same when you edit the text, and `text_sha256` changes. Bullets without an id have only the hash. To learn what gets replies, keep the outcome in your own tracker with a link to the snapshot folder.

Snapshots hold personal data. Keep them in a private repository.

## Tailoring a resume to one job

A resume can hold other headlines and summaries. Each summary names the achievements behind it:

```yaml
# resumes/RES-fde-ai.yaml
headline_options:
  - id: platform
    text: Platform Engineer
summary_options:
  - id: data
    text: I build data pipelines that finance teams trust.
    supported_by: [ACH-northwind-dbt-pipeline]
```

A selection file chooses from what is already written. Keep it outside the records:

```yaml
# applications/2026-01-example-fde/selection.yaml
resume: RES-fde-ai
headline: RES-fde-ai#platform
summary: RES-fde-ai#data
bullets: [ACH-northwind-dbt-pipeline#short, ACH-northwind-mcp-server]
```

```bash
./workgraph snapshot records --select applications/2026-01-example-fde/selection.yaml --out applications/2026-01-example-fde
```

Parts you leave out use the resume's defaults. If you list bullets, only those are printed. A bullet that cannot be printed is an error.

## Approving wording

Use this when an agent helps write your records. It is off until you approve something.

```bash
./workgraph approve records --list                 # what is not approved
./workgraph approve records --resume RES-fde-ai    # read and approve what one resume prints
./workgraph approve records ACH-northwind-mcp-server
```

`approve` shows each text with the achievements behind it, and waits for you to type `yes`. It writes the name and hash of each text to `records/approvals.yaml`. From then on, `snapshot` refuses text that is not approved, and `resolve` and `export` warn. If a text changes, it needs approval again.

Approval covers bullets, headlines, summaries, role summaries, alternative titles and skills lines. It does not cover facts such as dates, employers, official titles, project names and certifications.

Approval prevents mistakes. It does not stop an agent that can edit `approvals.yaml`. Let agents work on a branch, and merge their changes yourself.

## Extending workgraph

Import `github.com/junlov/workgraph/pkg/workgraph`.

A custom exporter (under 10 lines):

```go
type plain struct{}

func (plain) Name() string      { return "plain" }
func (plain) Extension() string { return ".txt" }
func (plain) Export(r *workgraph.ResolvedResume) ([]byte, error) {
	return []byte(r.Person.Name + "\n" + r.Headline + "\n"), nil
}

func init() { workgraph.RegisterExporter(plain{}) }
```

A custom scorer:

```go
type byWeight struct{}

func (byWeight) Score(a, resume map[string]any, kb workgraph.KB, jd string) float64 {
	if w, ok := a["weight"].(int); ok {
		return float64(w)
	}
	return 3
}

res, err := workgraph.Resolve(kb, "RES-fde-ai", jdText, byWeight{})
```

To change only the weights, use `&workgraph.DefaultScorer{Weights: workgraph.Weights{...}}`.

`resolved.json` is a plain contract, so exporters in any language can read it from a file or stdin.

## ATS checks and JD keywords

`workgraph ats resume.pdf` checks glyph problems, reading order, page count and contact extraction.

With `--jd job.txt` it also reports JD keyword coverage. There is no built-in list of technology terms:

- `--kb <records|kb.yaml>` uses the skill names and aliases in that knowledge base as the keyword vocabulary (aliases of the same skill count as matches for each other).
- `--keywords keywords.yaml` uses your own list (`keywords: [...]` and optional `aliases: {...}`).
- With neither, keywords are extracted generically from the JD itself.

## Tests

`go test ./...` covers the competency questions and the extension points: finding achievements by skill or discipline, keeping hidden records off resumes, identical output from both storage layouts, custom and absent taxonomies, extra collections and open ID prefixes, generic resume filters, `render_options`, `Role.team`, custom exporters and scorers, resolved JSON, Markdown and JSON Resume output, and KB-driven ATS keywords.

```bash
go test ./...
go test ./pkg/workgraph -kb ../my-private-kb/records
```

## Specs

`openspec/specs/` says what workgraph guarantees, in [OpenSpec](https://openspec.dev) format. A change to behaviour starts as a proposal in `openspec/changes/` and is archived into the specs in the pull request that builds it. OpenSpec is a development tool; running workgraph does not need it.

```bash
npm install -g @fission-ai/openspec
openspec init --tools claude            # optional: add skills for your coding agent
openspec validate --all --strict
```

## Standard mappings (ohi)

`ohi.yaml` pins four standard ontologies from the [ohi](https://ohi.dev) catalog: `schemaorg/schemaorg@30.1`, `w3c/prov-o@2013`, `w3c/org@2014` and `w3c/skos@2009`. The schema cites their terms by CURIE in `class_uri`, `slot_uri`, `exact_mappings` and `close_mappings`. It does not import them.

| Record | Mapped to |
|---|---|
| Person | `schema:Person`, `foaf:Person` |
| Company | `schema:Organization`, `org:Organization` |
| Role | `schema:EmployeeRole`, `org:Membership` |
| Role `team` | `org:OrganizationalUnit` (close mapping) |
| Achievement `source` | `prov:hadPrimarySource` |
| Project | `schema:Project`, `schema:SoftwareSourceCode` |
| Certification | `schema:EducationalOccupationalCredential` |
| Education | `schema:EducationalOccupationalProgram` |
| Skill | `skos:Concept` |

`ohi install` downloads the pinned artifacts, which are gitignored.

## Keeping personal data private

Keep your own records outside this repository, or under `private/`, which is gitignored. Only synthetic examples belong in a public fork.

## License

MIT. See [LICENSE](LICENSE).
