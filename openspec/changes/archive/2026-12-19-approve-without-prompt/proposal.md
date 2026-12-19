## Why

`workgraph approve` needs a typed `yes` in a terminal. People who work with agents cannot use it through the agent, and it protects nothing: an agent can edit `approvals.yaml`. The real check is the pull request that the person merges.

## What Changes

- `approve` prints the texts and records them, with no prompt. `--list` still shows them without a change.

## Capabilities

### Modified Capabilities
- `wording-approval`: approving does not need a terminal

## Impact

`cmd/workgraph` and the README. The format of `approvals.yaml` does not change.
