# resume-selection Specification

## Purpose

Tailor a resume to one job from wordings that already exist, without adding anything to the career records.

## Requirements

### Requirement: A selection chooses existing wordings
The system SHALL accept a selection file that names a resume and, optionally, a headline option, a summary option and bullets. It SHALL print stored text only, and a part the file leaves out SHALL use the resume's default.

#### Scenario: Another summary
- **WHEN** a selection sets `summary: RES-example#data`
- **THEN** that summary is printed, and the headline and bullets are the defaults

#### Scenario: Text instead of a name
- **WHEN** a selection sets `summary` to a sentence
- **THEN** the command fails

### Requirement: Selected bullets are exact
The system SHALL print only the selected bullets, under their own roles and projects, in the order listed. It SHALL fail when one cannot be printed.

#### Scenario: Two wordings
- **WHEN** an achievement has the bullets `short` and `long`, and the selection names `ACH-example#long`
- **THEN** only the `long` wording is printed

#### Scenario: Role is not shown
- **WHEN** a selected bullet belongs to a role the resume leaves out
- **THEN** the command fails and names the bullet and the role

#### Scenario: Too many bullets
- **WHEN** a selection names more bullets for a role than `max_bullets_per_role`
- **THEN** the command fails and names the role

### Requirement: Selections stay outside the records
The system SHALL NOT change the knowledge base when it uses a selection.

#### Scenario: Export with a selection
- **WHEN** a resume is exported with `--select`
- **THEN** no file in the knowledge base changes
