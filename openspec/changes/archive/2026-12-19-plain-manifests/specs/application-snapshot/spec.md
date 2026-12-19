## MODIFIED Requirements

### Requirement: One command keeps what was sent
The system SHALL write the resolved resume, the RenderCV file and a copy of the job description, if one is given, to one folder from a single read of the records.

#### Scenario: Snapshot with a job description
- **WHEN** a snapshot is made with `--jd job.txt`
- **THEN** the folder holds `resolved.json`, `cv.yaml` and `job.txt`

#### Scenario: Invalid records
- **WHEN** the knowledge base fails its checks
- **THEN** the command fails and writes nothing

### Requirement: Snapshots are not overwritten
The system SHALL refuse to write to a folder that already holds a snapshot.

#### Scenario: Second snapshot
- **WHEN** the folder already holds a `resolved.json`
- **THEN** the command fails and no file changes

### Requirement: A snapshot names its inputs
`resolved.json` SHALL hold the workgraph version and, in its manifest, the ids of the records used and left out and the names of the printed wordings. No snapshot file SHALL hold hashes.

#### Scenario: Same inputs
- **WHEN** two snapshots are made from the same records, in either storage layout
- **THEN** their files are byte-identical

### Requirement: A snapshot keeps its selection
The system SHALL copy the selection file to `selection.yaml` in the snapshot.

#### Scenario: Snapshot with a selection
- **WHEN** a snapshot is made with `--select`
- **THEN** the folder holds `selection.yaml`
