## Context

0.2.0 gave every printed bullet, headline, summary and role summary a text hash, and bullets an optional name. Approval and selection can both build on those.

## Goals / Non-Goals

**Goals:** nothing new is sent before the person has read it; an agent can tailor a resume without editing the career graph.

**Non-Goals:** a security boundary, or a judgement of truth or fit.

## Decisions

- **Approvals live in one file, not in a field on each wording.** A `status: approved` field stays `approved` when the text beside it is edited, and an agent that writes a bullet can write the field too. One file is easy to review and to protect in a pull request.
- **An approval is for exact words.** It holds the name and the text hash. Any edit needs a new approval.
- **The file turns the rule on.** Existing users see no change, and a missing approval can never pass for an approved one.
- **`approve` needs a terminal.** It prints the text and waits for a typed `yes`. This stops an agent from approving by accident, not on purpose. The real gate is a pull request that the person merges.
- **Approval covers free text**: bullets, headlines, summaries, role summaries, alternative titles and skills lines. Names reuse the bullet form, such as `ACH-example#short`, `RES-example#data` and `ROLE-example#summary`. A wording without an id uses the record id and its hash.
- **Skills lines are approved as printed.** When a resume has no written lines, they are built from the skill records, so a new skill record needs approval too.
- **A bullet is approved with its label**, because an exporter can print it.
- **Options live on the resume they were written for**, because a headline or summary is written for a focus. The current `headline` and `summary` stay and are the defaults.
- **A summary option needs `supported_by`.** Bullets do not, because they are inside the achievement that supports them.
- **A selection is strict.** Its bullets are the only ones printed, in its order within each role. A name that cannot be printed is an error, never a silent gap. `max_bullets_per_role` still applies, as an error.
- **A selection is not a record.** It is about one job, so it goes into the snapshot folder.

## Risks / Trade-offs

- An agent with write access can edit `approvals.yaml` → keep agents on a branch, and merge their changes yourself.
- Facts such as dates, employers and official titles are not covered → review them in the pull request.
- The first approval of existing records takes some reading → `approve --resume RES-id` goes through one resume at a time.

## Resolved Questions

1. Approval does not cover facts, such as dates, employers and official titles. They change rarely, and a pull request shows the edit.
2. `approvals.yaml` holds hashes, not text, because `approve` shows the text.
