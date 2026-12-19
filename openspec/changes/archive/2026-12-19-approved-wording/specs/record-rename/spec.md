## ADDED Requirements

### Requirement: Approvals survive a rename
The system SHALL update the renamed id in approvals and in `supported_by`, so that approved text stays approved.

#### Scenario: Achievement with an approved bullet
- **WHEN** an achievement with an approved bullet is renamed
- **THEN** the bullet is still approved under its new name
