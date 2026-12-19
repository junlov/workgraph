## ADDED Requirements

### Requirement: A sole resume is the default
The system SHALL use the only resume when none is named, and SHALL list the choices when there are several.

#### Scenario: One resume
- **WHEN** a knowledge base has one resume and `--resume` is left out
- **THEN** that resume is exported

#### Scenario: Several resumes
- **WHEN** a knowledge base has two resumes and `--resume` is left out
- **THEN** the command fails and lists both ids

### Requirement: Warnings are shown on export
The system SHALL print check warnings to standard error on resolve and export, and never in the exported document.

#### Scenario: Export with a warning
- **WHEN** a knowledge base with a warning is exported to standard output
- **THEN** the warning is on standard error only
