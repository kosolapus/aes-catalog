# Project Check

## ADDED Requirements

### Requirement: Layered analyzer
One analyzer MUST evaluate a manifest plus its resolved atoms in layers — format, dependencies, conflicts, applicability, coverage, budget, freshness — and return findings `{id, severity, atom?, message, hint}`. The CLI and MCP MUST use the same implementation.

#### Scenario: Uncovered requirement
- GIVEN requirement `R1` needs `capability:mr-jira-link` and no resolved atom provides it
- WHEN check runs
- THEN it reports `coverage.requirement` for `R1` with a hint listing published atoms that provide the capability

### Requirement: Always-on budget
Check MUST estimate the token size of always-apply rules plus `AGENTS.md` and report `budget.always-on` above a configurable threshold (default 8000).

#### Scenario: Budget exceeded
- GIVEN always-apply rules totalling about 12000 tokens
- THEN check reports `budget.always-on` with the three largest contributors

### Requirement: Waivers
A finding MUST be suppressible only by a manifest waiver with a non-empty reason; a waiver MAY carry `until`. `aes sync` MUST fail on unwaived errors and MUST print waived findings as such. Expired waivers MUST NOT suppress.

#### Scenario: Expired waiver
- GIVEN a waiver for `budget.always-on` with `until` in the past
- WHEN check runs
- THEN the finding is reported as unwaived
