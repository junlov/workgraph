# application-snapshot Specification

## Purpose

Keep exactly what one application said, so that outcomes can be linked to wordings and the resume can be exported again.

## Requirements

### Requirement: One command keeps what was sent
The system SHALL write the resolved resume, the manifest, the RenderCV file and a copy of the job description, if one is given, to one folder from a single read of the records.

#### Scenario: Snapshot with a job description
- **WHEN** a snapshot is made with `--jd job.txt`
- **THEN** the folder holds `resolved.json`, `manifest.json`, `cv.yaml` and `job.txt`

#### Scenario: Invalid records
- **WHEN** the knowledge base fails its checks
- **THEN** the command fails and writes nothing

### Requirement: Snapshots are not overwritten
The system SHALL refuse to write to a folder that already holds a snapshot.

#### Scenario: Second snapshot
- **WHEN** the folder already holds a `manifest.json`
- **THEN** the command fails and no file changes

### Requirement: A snapshot names its inputs
The manifest SHALL hold the workgraph version and the hashes of the assembled records, the job description and each output file.

#### Scenario: Same inputs
- **WHEN** two snapshots are made from the same records, in either storage layout
- **THEN** their files are byte-identical

### Requirement: A sent resume can be exported again
The system SHALL export from a `resolved.json` in any format, without the records.

#### Scenario: Records have changed
- **WHEN** the records change after a snapshot, and the same version of workgraph exports its `resolved.json` to RenderCV
- **THEN** the result is byte-identical to the snapshot's `cv.yaml`

### Requirement: A snapshot keeps its selection
The system SHALL copy the selection file to `selection.yaml` in the snapshot and record its hash in the manifest.

#### Scenario: Snapshot with a selection
- **WHEN** a snapshot is made with `--select`
- **THEN** the folder holds `selection.yaml` and the manifest holds its hash
