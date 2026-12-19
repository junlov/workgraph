# record-rename Specification

## Purpose

Change a record id safely, because ids contain names that change, such as employers and titles.

## Requirements

### Requirement: Rename updates every reference
The system SHALL change the id in the record, in its file name and in every reference to it, in both storage layouts and for extra record types. It SHALL keep all other text as it was.

#### Scenario: Role with achievements
- **WHEN** a role used by three achievements is renamed
- **THEN** the role, its file name and the three references have the new id
- **AND** comments, quotes and line endings are unchanged

### Requirement: The old id is kept
The system SHALL add the old id to the record's `former_ids`.

#### Scenario: Renamed back
- **WHEN** a record is renamed to an id it had before
- **THEN** that id leaves `former_ids` and the one just replaced takes its place

### Requirement: A refused rename changes nothing
The system SHALL write nothing when the knowledge base fails its checks before or after the rename, when the new id is invalid or taken, when a reference cannot be edited in place, or on a dry run.

#### Scenario: Id in use
- **WHEN** the new id belongs to another record
- **THEN** the command fails and no file changes

### Requirement: Other mentions are reported
The system SHALL list the places where other text still names the old id, and SHALL NOT change them.

#### Scenario: Id in a comment
- **WHEN** a comment names the old id
- **THEN** the command lists the file and line
