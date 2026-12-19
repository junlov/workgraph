## Context

LinkML ranges say which fields hold references, but the JSON Schema turns them into plain strings, so the checker cannot read them from there.

## Goals / Non-Goals

**Goals:** one source for references; renames that are safe on files people edit by hand.

**Non-Goals:** a general graph query, or typed fields for extra record types.

## Decisions

- **Generate a Go table from the LinkML file** instead of reading the schema at run time. The binary needs no extra file, and CI fails when the table is out of date. The generator refuses a reference inside an inlined object, because the checker would not see it.
- **Declare record types in the knowledge base**, not in a flag. The declaration travels with the records, and every command sees it.
- **Keep readable ids and add `former_ids`**, instead of opaque ids. People type these ids, and a knowledge base is small.
- **A reference to a former id is an error**, not an alias. Each record then has one name in use.
- **Rename edits the text in place.** Writing the YAML again would lose comments and layout. Where a value cannot be edited in place, such as an anchor, the rename stops.
- **Rename checks a copy first.** Nothing is written unless the result passes the checks.

## Risks / Trade-offs

- A disk error part way through a rename can leave some files changed → the error says so; keep the records in version control.
- Prose that names the old id is not changed → the command lists each place.
