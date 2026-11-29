# Software Requirements

## Parser

### SW-001: Tokenizer

```yaml reqmd
status: approved
variant: [Base, Premium]
verify: Test
version: 1
trace: [sys/SYS-001~2]
```

Splits input into tokens.

### SW-002: Grammar

```yaml reqmd
status: approved
variant: [Premium]
verify: Test
trace: [sys/SYS-003~1]
```

Parses the token stream.

### SW-003: Diagnostics writer

```yaml reqmd
status: approved
variant: [Base]
verify: Review
trace: [sys/SYS-002]
```

Writes diagnostic messages.

### SW-004: Broken reference

```yaml reqmd
status: approved
variant: [Base]
verify: Test
trace: [sys/SYS-999]
```

References a requirement that does not exist.
