## 1. Headline and summary options
- [x] 1.1 Add `headline_options` and `summary_options` to the LinkML schema and regenerate the JSON Schema
- [x] 1.2 Check references inside inlined objects, from the generated table
- [x] 1.3 Follow those references in `rename`

## 2. Selection
- [x] 2.1 Read a selection file and report every name that cannot be printed
- [x] 2.2 Add `--select` to `resolve`, `export` and `snapshot`
- [x] 2.3 Save the selection and its hash in the snapshot

## 3. Approval
- [x] 3.1 Name and hash all printed free text, including skills lines and alternative titles
- [x] 3.2 Load `approvals.yaml` and the `approvals:` block
- [x] 3.3 Refuse unapproved text in `snapshot`; warn in `resolve` and `export`
- [x] 3.4 Add `workgraph approve`
- [x] 3.5 Update approvals in `rename`

## 4. Docs
- [x] 4.1 Describe approval, its limits and selection in the README, with a synthetic example
