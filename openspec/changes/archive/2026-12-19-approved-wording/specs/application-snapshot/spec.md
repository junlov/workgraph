## ADDED Requirements

### Requirement: A snapshot keeps its selection
The system SHALL copy the selection file to `selection.yaml` in the snapshot and record its hash in the manifest.

#### Scenario: Snapshot with a selection
- **WHEN** a snapshot is made with `--select`
- **THEN** the folder holds `selection.yaml` and the manifest holds its hash
