## Why

People now let agents help with job applications. An agent can suggest good wording, but it can also write a claim that is not true. Today workgraph cannot help with that:

- `check` tests structure. A new sentence passes whether or not the person has read it.
- If an agent edits a sentence that was fine, nothing shows that the words changed.
- A headline or summary has no link to the work that supports it.
- Choosing other wording for one job means editing the records or adding a `Resume` record. A hundred applications would fill the career graph with records that are not about the career.

## What Changes

- Add an optional `approvals.yaml`, which lists the exact wordings the person has approved, by name and text hash. Editing a wording ends its approval.
- Add `workgraph approve`, which shows the text and asks the person to confirm.
- When `approvals.yaml` exists, `snapshot` refuses a resume that prints a wording that is not approved. `resolve` and `export` warn, so drafts can be read.
- Let a resume hold several headlines and summaries, each with an `id`. Each summary option names the achievements that support it.
- Add `--select <file>` to `resolve`, `export` and `snapshot`. The file picks the headline, summary and bullets for one job, and stays outside the records.

Every knowledge base that passes 0.2.0 still passes. Without `approvals.yaml`, nothing needs approval.

**Out of scope:**

- Finding jobs, judging fit, filling in forms, answering screening questions and tracking outcomes. They are about jobs, not about a career, and belong to the tool that applies.
- Deciding whether a claim is true. Only the person can.
- Picking skills lines for one job. They come from the resume, and need approval like other text.

## Capabilities

### New Capabilities
- `wording-approval`: print only words the person has approved
- `resume-selection`: choose wordings for one job without changing the records

### Modified Capabilities
- `knowledge-base-check`: headline and summary options, and their evidence
- `record-rename`: renames also update approvals and evidence links
- `application-snapshot`: a snapshot keeps its selection

## Impact

`schema/workgraph.yaml`, the JSON Schema, `internal/genrefs` (references inside inlined objects), `pkg/workgraph` and `cmd/workgraph`.
