## 1. References
- [x] 1.1 Generate the reference table from the LinkML ranges
- [x] 1.2 Check every reference field, with a test that breaks each one
- [x] 1.3 Fail CI when the table is out of date

## 2. Extra record types
- [x] 2.1 Load `collections.yaml` and the `collections:` block
- [x] 2.2 Check their ids and declared references

## 3. Rename
- [x] 3.1 Add `former_ids` and its checks
- [x] 3.2 Add `workgraph rename` with `--dry-run`, for both layouts
- [x] 3.3 Test comments, quotes, flow style, line endings and refused renames

## 4. Messages and defaults
- [x] 4.1 Accept unquoted years and explain malformed dates
- [x] 4.2 Suggest the closest id and field name
- [x] 4.3 Report an unreadable file and a missing path once
- [x] 4.4 Show warnings on resolve and export
- [x] 4.5 Choose the only resume by default
