## ADDED Requirements

### Requirement: Bullet ids are optional and unique
The system SHALL accept an optional lowercase slug as a bullet's `id`, and SHALL fail when two bullets of one achievement have the same id.

#### Scenario: No id
- **WHEN** no bullet has an id
- **THEN** the check passes

#### Scenario: Repeated id
- **WHEN** two bullets of one achievement have the id `short`
- **THEN** the check fails and names the achievement and the id

#### Scenario: Same id in two achievements
- **WHEN** bullets of two different achievements have the id `short`
- **THEN** the check passes
