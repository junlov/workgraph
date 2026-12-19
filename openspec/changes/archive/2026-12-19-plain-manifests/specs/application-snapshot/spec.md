## MODIFIED Requirements

### Requirement: A snapshot names its inputs
The manifest SHALL hold the workgraph version, the ids of the records used and left out, and the names of the printed wordings. No snapshot file SHALL hold hashes.

#### Scenario: Same inputs
- **WHEN** two snapshots are made from the same records, in either storage layout
- **THEN** their files are byte-identical

### Requirement: A snapshot keeps its selection
The system SHALL copy the selection file to `selection.yaml` in the snapshot.

#### Scenario: Snapshot with a selection
- **WHEN** a snapshot is made with `--select`
- **THEN** the folder holds `selection.yaml`
