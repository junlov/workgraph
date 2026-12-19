# knowledge-base-check Specification

## Purpose
Find the mistakes in a knowledge base that would make a resume wrong, before anything is exported.

## Requirements

### Requirement: Both storage layouts are equivalent
The system SHALL accept a records folder or a single YAML file, and SHALL apply the same checks to both.

#### Scenario: Same records in both layouts
- **WHEN** the same records are stored in each layout
- **THEN** both pass or fail the same checks
- **AND** their exports are byte-identical

### Requirement: Structure is checked
The system SHALL report records that do not fit the schema, file names that differ from the id, wrong id prefixes, duplicate ids, and a key written twice in one YAML mapping.

#### Scenario: Repeated key
- **WHEN** a file sets `title` twice
- **THEN** the check fails and names the file, the key and both lines

### Requirement: A child role shares its parent's company
The system SHALL fail when a role and its `parent_role` name different companies, because the child's bullets print under the parent's company.

#### Scenario: Different company
- **WHEN** a child role names another company than its parent
- **THEN** the check fails and names both companies

### Requirement: Dates are in order
The system SHALL fail when an end date is certainly before its start date, comparing only the precision both have.

#### Scenario: End before start
- **WHEN** a role starts in 2022-06 and ends in 2019-02
- **THEN** the check fails

#### Scenario: Year only
- **WHEN** a role starts in 2022-06 and ends in 2022
- **THEN** the check passes

### Requirement: Categories are open unless listed
The system SHALL accept any non-empty string in a category field, unless the taxonomy has a list for that field.

#### Scenario: Value missing from a list
- **WHEN** the taxonomy lists disciplines and a record uses one that is not in the list
- **THEN** the check fails and names the value

### Requirement: Likely mistakes are warnings
The system SHALL warn, without failing, about a bullet tag that matches no resume focus.

#### Scenario: Misspelled tag
- **WHEN** a bullet has a tag that matches no focus
- **THEN** the check passes with a warning that names the tag and the achievement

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
