# Requirements

This is a sample requirements document. The `status` and `trace` attributes
are built-in; `owner` is declared in the schema.

## {{ id .IDPrefix 1 }}
```reqmd
status: draft
owner: Team Alpha
```
The system shall provide a login mechanism.

*Rationale: Authentication is required for secure access.*

## {{ id .IDPrefix 2 }}
```reqmd
status: draft
owner: Team Beta
trace:
  - {{ id .IDPrefix 1 }}
```
The system shall enforce role-based access control.
