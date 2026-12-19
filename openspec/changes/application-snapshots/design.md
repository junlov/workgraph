## Context

A resolved resume already holds all the text an exporter prints. It is close to a complete record of an application, but nothing names the wordings in it or ties it to its inputs.

## Goals / Non-Goals

**Goals:** name every printed wording; keep each application exactly as sent; let any tool join outcomes to wordings.

**Non-Goals:** an outcomes database, statistics, or a tracker integration.

## Decisions

- **A bullet id is a slug inside its achievement**, not a new prefixed id. Bullets live inside achievements, and the full name `ACH-example#slug` is built when needed. `workgraph rename` on the achievement then needs no extra work.
- **Use both an id and a text hash.** The id says "the same idea, perhaps edited". The hash says "these exact words". The hash works without an id, so nobody has to add ids before the first application.
- **A snapshot stores the resolved text**, not only a pointer to the records. A pointer needs the right version of the records to be found again; the text does not.
- **A snapshot is never overwritten.** It records what was sent. To replace one that was not sent, delete the folder.
- **No timestamp in the files.** The same inputs give the same bytes, and the folder name can carry the date.
- **Hash the assembled records, not the files**, so both storage layouts and any formatting give the same hash.

## Risks / Trade-offs

- Outcomes will be few, and one resume holds many bullets, so a reply cannot be credited to one bullet → compare whole resumes first, and change one thing at a time.
- A snapshot folder holds personal data and a copy of the job posting → the README says to keep it in a private repository.
- A later exporter may lay out an old snapshot differently → the manifest records the version and the hash of the original file.

## Open Questions

1. Should `snapshot` also write Markdown, or only the RenderCV file? Proposed: RenderCV only, since `export` can make the rest from `resolved.json`.
2. Should `check` warn when two resumes print the same text? It would show that two versions cannot be compared. Proposed: not in this change.
