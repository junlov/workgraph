## REMOVED Requirements

### Requirement: The person approves
**Reason**: The prompt stopped agents that work for the person, and protected nothing.
**Migration**: None. Review approvals in the pull request.

## ADDED Requirements

### Requirement: Approving prints what it approves
The system SHALL print each wording's full text and evidence, and record the approval without a prompt.

#### Scenario: One bullet
- **WHEN** `workgraph approve records ACH-example#short` runs
- **THEN** the text is printed, the approval is added and other lines of the file do not change

#### Scenario: Unknown name
- **WHEN** one of the names does not exist
- **THEN** the command fails and approves nothing

#### Scenario: What is waiting
- **WHEN** `workgraph approve records --list` runs
- **THEN** it lists every wording that is not approved, and changes nothing
