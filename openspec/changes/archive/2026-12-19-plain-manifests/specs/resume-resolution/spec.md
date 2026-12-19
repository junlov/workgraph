## MODIFIED Requirements

### Requirement: Printed wordings can be identified
The system SHALL give each printed bullet its achievement id, and its full name when it has an id, in the resolved resume and the manifest. The manifest SHALL also name each printed headline, summary, skills section, role summary and alternative title. Neither SHALL hold hashes.

#### Scenario: Bullet with an id
- **WHEN** a printed bullet of `ACH-example` has the id `short`
- **THEN** the manifest names it `ACH-example#short`, and the resolved resume holds that name with the text

#### Scenario: Wording is edited
- **WHEN** the text of a bullet changes and its id does not
- **THEN** the name stays the same

#### Scenario: Bullet without an id
- **WHEN** a printed bullet has no id
- **THEN** the manifest holds its achievement id
