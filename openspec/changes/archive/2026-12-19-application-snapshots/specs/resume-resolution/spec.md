## ADDED Requirements

### Requirement: Printed wordings can be identified
The system SHALL give each printed bullet its text hash in the resolved resume and the manifest, and its full name when it has an id. The manifest SHALL also hold the hashes of the headline, the summary and each printed role summary.

#### Scenario: Bullet with an id
- **WHEN** a printed bullet of `ACH-example` has the id `short`
- **THEN** the manifest names it `ACH-example#short` and holds its text hash

#### Scenario: Wording is edited
- **WHEN** the text of a bullet changes and its id does not
- **THEN** the name stays the same and the hash changes

#### Scenario: Bullet without an id
- **WHEN** a printed bullet has no id
- **THEN** the manifest holds its achievement id and its text hash

### Requirement: Private fields stay out
The system SHALL include `work_authorization` in the resolved resume only when the resume sets `show_work_authorization`.

#### Scenario: Not shown
- **WHEN** a person has `work_authorization` and the resume does not set `show_work_authorization`
- **THEN** the resolved resume does not contain it
