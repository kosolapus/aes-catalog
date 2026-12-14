# Delta for Export

## MODIFIED Requirements

### Requirement: Package export target model
The renderer MUST take a resolved lock (not a live package row) plus project variables and render it for each target in the manifest. Cursor workspace and Cursor plugin are the implemented targets. Every rendered file MUST be listed in the lock with its digest.

#### Scenario: Lock-driven render
- GIVEN a lock v2 with atoms and revisions
- WHEN rendering for `cursor-plugin`
- THEN the output equals rendering the same lock again, byte for byte
