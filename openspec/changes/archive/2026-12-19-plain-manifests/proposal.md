## Why

Manifests and resolved resumes hold a hash for almost every line. The hashes make the files hard to read and to load into a database or a graph. They add nothing, because the text is in `resolved.json` in the same folder.

## What Changes

- **BREAKING** Remove every hash from `resolved.json`, the snapshot manifest and the export manifest.
- Keep the record ids, the bullet ids, the names of the printed wordings and the workgraph version.

`approvals.yaml` is optional and still uses hashes, because an approval is for exact words.

## Capabilities

### Modified Capabilities
- `resume-resolution`: printed wordings have names, not hashes
- `application-snapshot`: the manifest names records and wordings only

## Impact

`pkg/workgraph`, `cmd/workgraph` and the README. Snapshots from earlier versions can still be exported.
