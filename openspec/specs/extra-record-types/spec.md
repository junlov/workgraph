# extra-record-types Specification

## Purpose

Let people keep records the core schema does not define, such as talks or publications, without changing the schema or writing Go.

## Requirements

### Requirement: Record types are declared with the records
The system SHALL load extra record types declared in `collections.yaml`, or in a `collections:` block in a single-file knowledge base, for every command.

#### Scenario: Declared type
- **WHEN** `collections.yaml` declares the folder `talks` with the prefix `TALK-`
- **THEN** the records in `talks/` pass the check

#### Scenario: Undeclared folder
- **WHEN** a records folder has a folder that no type declares
- **THEN** the check fails

### Requirement: Ids and declared references are checked
The system SHALL check the file names, ids and declared references of extra record types. It SHALL NOT check their other fields, and SHALL NOT print them on resumes.

#### Scenario: Broken reference
- **WHEN** a talk's declared `role` reference names no role
- **THEN** the check fails

### Requirement: Declarations cannot clash
The system SHALL reject a declaration whose folder or prefix is already in use, or whose reference target does not exist.

#### Scenario: Prefix in use
- **WHEN** a declaration uses the prefix `ROLE-`
- **THEN** the check fails
