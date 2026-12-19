## ADDED Requirements

### Requirement: Headline and summary options are named and supported
The system SHALL accept headline and summary options on a resume. Each SHALL have an id that is unique within the resume, and each summary option SHALL name at least one existing achievement in `supported_by`.

#### Scenario: Summary without evidence
- **WHEN** a summary option has no `supported_by`
- **THEN** the check fails and names the option

#### Scenario: Unknown evidence
- **WHEN** `supported_by` names an achievement that does not exist
- **THEN** the check fails and names the option and the id

### Requirement: Approvals point to something
The system SHALL warn about an approval whose wording no longer exists.

#### Scenario: Approved bullet was removed
- **WHEN** an approval names a bullet that is gone
- **THEN** the check passes with a warning that names it
