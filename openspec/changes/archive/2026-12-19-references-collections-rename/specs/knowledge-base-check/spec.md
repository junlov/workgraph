## ADDED Requirements

### Requirement: References follow the schema
The system SHALL check every field whose LinkML range is another record, using a table generated from the schema.

#### Scenario: Unknown reference
- **WHEN** a reference names no record of the target type
- **THEN** the check fails and names the record, the field and the id

#### Scenario: Former id
- **WHEN** a reference uses an id listed in a record's `former_ids`
- **THEN** the check fails and names the current id

#### Scenario: Schema changed without its table
- **WHEN** a reference field is added to the schema and the table is not regenerated
- **THEN** CI fails

### Requirement: Former ids are unambiguous
The system SHALL fail when a former id is the id of a record, or is listed by two records.

#### Scenario: Former id in use
- **WHEN** a record lists another record's id in `former_ids`
- **THEN** the check fails

### Requirement: Unquoted years are dates
The system SHALL accept a four-digit year without quotes in a date field.

#### Scenario: Bare year
- **WHEN** a role has `start_date: 2022`
- **THEN** it is read as the year 2022

### Requirement: Messages name the fix
The system SHALL say how to write a malformed date, SHALL suggest the closest known id or field name when the difference looks like a typo, and SHALL report an unreadable file once.

#### Scenario: Malformed date
- **WHEN** a role has `start_date: June 2022`
- **THEN** there is one error, which asks for YYYY or YYYY-MM

#### Scenario: Misspelled id
- **WHEN** an achievement names `SKILL-dtb` and `SKILL-dbt` exists
- **THEN** the error suggests `SKILL-dbt`

#### Scenario: Unreadable record
- **WHEN** a skill's file is not valid YAML and two achievements use the skill
- **THEN** there is one error
