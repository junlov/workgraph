## 1. Private field
- [ ] 1.1 Leave `work_authorization` out of the resolved resume unless the resume shows it

## 2. Names for wordings
- [ ] 2.1 Add the optional `Bullet.id` to the LinkML schema and regenerate the JSON Schema
- [ ] 2.2 Fail when two bullets of one achievement share an id
- [ ] 2.3 Add full bullet names and text hashes to the resolved resume and the manifest
- [ ] 2.4 Add hashes of the headline, the summary and role summaries to the manifest

## 3. Snapshot
- [ ] 3.1 Hash the assembled records, the same for both layouts
- [ ] 3.2 Add `workgraph snapshot`, which refuses a folder that holds one
- [ ] 3.3 Export from a `resolved.json`, byte-identical to the original export

## 4. Docs
- [ ] 4.1 Describe bullet ids, snapshots and privacy in the README, with a synthetic example
