# Design Review Report

## Summary

- **Overall Status**: PASS
- **Compatibility Score**: 100/100
- **Authority Mode**: Requirements-first
- **Readiness**: Ready for Planning
- **Round**: 1

Checked the [design](design.md) against [all nine specification items](spec.md), the confirmed account scope and the Go dependency rules. Both provider factories exist, public Go composition validates explicit model definitions, and terminal model updates have a persistence callback. The proposed leaf client and composition callbacks preserve the engine boundary. Separate identity, registration and provider selection prevent a running invocation from following a new default.

## Requirement Coverage

| Source | Design reference | Result |
|---|---|---|
| REQ-001 | Connection and accounts, Terminal controls | Covered |
| REQ-002 | Connection and accounts, Credential lifecycle | Covered |
| REQ-003 | Profile resolution, Explicit authorization | Covered |
| REQ-004 | Terminal controls, Live discovery | Covered |
| REQ-005 | Responses adapter, Stream completion | Covered |
| REQ-006 | Responses adapter, Profile resolution | Covered |
| REQ-007 | Terminal controls, Failure handling | Covered |
| NFR-001 | Connection and accounts, Credential lifecycle, Explicit authorization | Covered |
| NFR-002 | Profile resolution, Failure handling, Stream completion | Covered |

## Verified Defects

### Critical

None.

### Warnings

None.

### Minor

None.

## Risk Advisories

The preview constrains tools and request fields. Confirm serialized requests and terminal events against fixtures. File permissions alone cannot isolate a credential from another program running as the same user.

## Design Opportunities

None required for the confirmed scope.

## Score Derivation

Critical root causes 0, warning root causes 0, minor root causes 0. The no-defect formula yields 100. Advisories have no score impact.

## Final DEC-003 boundary

The confirmed scope retains Fox's credential isolation and direct whole-file protection. It removes external fragment recognition and special log lookahead. NFR-001, the output design, phase P5 and T007-4 now follow that same boundary.

### 2026-12-16 — Input and extension scope

The confirmed CON-001 and DEC-003 boundary applies to Fox-managed credentials, built-in file reads and captured command output. NFR-001, the design, P5 and T007-4 preserve existing handling of user input and independently supplied extension messages. The earlier whole-file checks apply at the point where Fox reads data from files or commands.
