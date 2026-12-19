## Why

Three things get harder as a knowledge base grows:

- Reference checks are written by hand, so a new reference field in the schema can go unchecked.
- An extra record type loads only from Go code, so the CLI rejects it.
- Ids contain names that change, such as an employer or a title. Changing one means editing every file that uses it.

Some check messages also show a pattern or a chain of follow-on errors instead of the one thing to fix.

## What Changes

- Generate the reference table from the LinkML ranges.
- Declare extra record types, and their references, in `collections.yaml`.
- Add `former_ids` to every record, and `workgraph rename`.
- Accept unquoted years in date fields.
- Suggest the closest id or field name, say how to write a date, and report an unreadable file once.
- Show warnings on resolve and export, and let `--resume` be left out when there is only one resume.

A knowledge base that passed 0.0.2 still passes.

**Out of scope:** printing extra record types on resumes, checking their other fields, rewriting ids inside prose, and printing a visible child role whose parent is hidden.

## Capabilities

### New Capabilities
- `extra-record-types`: declare record types the core schema does not define
- `record-rename`: change an id everywhere and keep the old one

### Modified Capabilities
- `knowledge-base-check`: generated reference checks, unquoted years, clearer messages
- `resume-resolution`: the resume may be chosen by default

## Impact

`schema/workgraph.yaml`, the JSON Schema, `pkg/workgraph`, `cmd/workgraph`, the new `internal/genrefs` generator, and CI.
