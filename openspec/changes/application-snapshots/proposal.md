## Why

People want to know which wording gets replies. That needs an exact record of what each application said, and a name for each wording that stays the same over time. Today:

- A bullet has no id, so two wordings of one achievement can only be told apart by their text.
- `resolved.json`, `manifest.json` and the rendered file come from separate commands, so they can come from different versions of the records.
- The manifest does not say which records, job description or workgraph version produced it.
- A resume that was sent cannot be exported again after the records change.
- `resolved.json` always holds `work_authorization`, even when the resume does not print it. The schema calls that field private.

## What Changes

- Add an optional `id` to a bullet. Its full name is `ACH-example#short-slug`.
- Put the bullet's full name and a hash of its text in `resolved.json` and `manifest.json`. The manifest also gets hashes of the headline, the summary and each printed role summary.
- Add `workgraph snapshot <kb> --resume RES-id [--jd job.txt] --out <folder>`. It writes the resolved resume, the manifest, the RenderCV file and a copy of the job description in one step, and never overwrites a snapshot.
- Record the workgraph version and hashes of the records, the job description and each output file in the snapshot's manifest.
- Let `workgraph export` read a `resolved.json`, so a sent resume can be exported again without the records.
- **BREAKING** for custom exporters: `work_authorization` is in the resolved resume only when `show_work_authorization` is on.

Every knowledge base that passes 0.1.0 still passes. Bullets without an id keep working, and their text hash still identifies them.

**Out of scope:**

- Storing outcomes such as replies, interviews and offers. They belong in the tracker a person already uses, which can link to the snapshot folder.
- Reports on which wording works best. A few real applications should show what to ask first.
- Evidence rules for numbers and free text, and visibility levels for confidential work. Both wait until real records need them.

## Capabilities

### New Capabilities
- `application-snapshot`: keep exactly what one application said, and export it again

### Modified Capabilities
- `knowledge-base-check`: optional bullet ids
- `resume-resolution`: names and hashes for printed text, and private fields left out

## Impact

`schema/workgraph.yaml`, the JSON Schema, `pkg/workgraph` (resolve, manifest, export) and `cmd/workgraph`. Files written by 0.1.0 can still be read, but have no hashes.
