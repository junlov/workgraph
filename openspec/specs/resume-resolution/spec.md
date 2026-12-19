# resume-resolution Specification

## Purpose
Choose and order the records for one resume, and account for every choice.

## Requirements

### Requirement: Text is copied as written
The system SHALL print bullet text exactly as it is stored and SHALL NOT write new claims.

#### Scenario: Printed bullet
- **WHEN** an achievement is printed
- **THEN** its text is the stored text of one of its bullets

### Requirement: Lists choose records
The system SHALL use the records a resume lists, in that order. A list that is absent means the default, and an empty list means none.

#### Scenario: Empty list
- **WHEN** a resume sets `certifications: []`
- **THEN** no certification is printed

### Requirement: Filters cover child roles
The system SHALL apply `exclude_role_kinds` and `show_on` to the bullets of a child role. `hide` on a child role SHALL drop only its own entry.

#### Scenario: Excluded child role
- **WHEN** a resume excludes a child role's kind
- **THEN** the child's bullets are not printed under the parent

#### Scenario: Hidden child role
- **WHEN** a child role has `hide: true` and its parent is shown
- **THEN** the child's bullets are printed under the parent

### Requirement: The manifest accounts for every record
The system SHALL list every role, achievement, project, certification and education record as either included or left out with a reason.

#### Scenario: Hidden parent role
- **WHEN** a parent role is hidden and its child is not
- **THEN** the child and its achievements are left out, each with a reason

### Requirement: Hidden skills stay out
The system SHALL NOT list a hidden skill as included, even when a printed achievement uses it.

#### Scenario: Printed achievement uses a hidden skill
- **WHEN** a printed achievement names a skill with `hide: true`
- **THEN** the achievement is printed and the manifest does not include the skill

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

### Requirement: Private fields stay out
The system SHALL include `work_authorization` in the resolved resume only when the resume sets `show_work_authorization`.

#### Scenario: Not shown
- **WHEN** a person has `work_authorization` and the resume does not set `show_work_authorization`
- **THEN** the resolved resume does not contain it
