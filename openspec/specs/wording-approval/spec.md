# wording-approval Specification

## Purpose

Make sure that nothing is sent in a person's name in words they have not approved.

## Requirements

### Requirement: Approval is for exact words
The system SHALL treat a wording as approved only when `approvals.yaml`, or the `approvals:` block of a single-file knowledge base, lists its name with the hash of its current text.

#### Scenario: Approved text is edited
- **WHEN** the text of an approved bullet changes
- **THEN** the bullet is not approved

### Requirement: Snapshots hold only approved text
When the knowledge base has approvals, the system SHALL refuse a snapshot that prints a bullet, headline, summary, role summary, alternative title or skills line that is not approved.

#### Scenario: One draft bullet
- **WHEN** a resume prints a bullet that is not approved
- **THEN** the snapshot fails, names the bullet and writes nothing

#### Scenario: New skill record
- **WHEN** skills lines are built from the skill records and a record is added
- **THEN** the skills lines need approval again

#### Scenario: Reading a draft
- **WHEN** the same resume is exported
- **THEN** it is exported, with a warning that names the bullet

#### Scenario: Approval is not in use
- **WHEN** the knowledge base has no approvals
- **THEN** the snapshot is written as in 0.2.0

#### Scenario: Approvals are empty
- **WHEN** `approvals.yaml` exists and lists nothing
- **THEN** every printed wording needs approval

### Requirement: The person approves
The system SHALL show each wording's full text before it is approved, and SHALL record an approval only after a typed confirmation in a terminal.

#### Scenario: Confirmed
- **WHEN** a person runs `workgraph approve records ACH-example#short` and types `yes`
- **THEN** the approval is added and other lines of the file do not change

#### Scenario: No terminal
- **WHEN** the command runs without a terminal
- **THEN** it fails and approves nothing

#### Scenario: What is waiting
- **WHEN** `workgraph approve records --list` runs
- **THEN** it lists every wording that is not approved, and changes nothing
