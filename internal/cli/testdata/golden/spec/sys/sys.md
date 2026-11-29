# System Requirements

Intro prose for the system document.

## Platform

SYS-001 is broad on purpose: it has a section parent.

### SYS-001: Platform services

```yaml reqmd
status: approved
variant: [Base, Premium]
asil: C
version: 2
```

The platform hosts every software component.

*Rationale:* One boundary to own keeps the interfaces auditable.

### SYS-002: Diagnostics port

```yaml reqmd
status: draft
variant: [Base]
asil: B
```

Diagnostics stay optional while the port is under review.

## SYS-003: Fault containment

```yaml reqmd
status: approved
variant: [Base, Premium]
asil: D
version: 1
```

Faults are contained per component.
