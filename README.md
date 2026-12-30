# Network specifications

[Русская версия](README.ru.md) · [Roadmap](ROADMAP.md) · [Sources](SOURCES.md) · [Licenses](LICENSES.md)

An offline reference for engineers building switches and network services from Layer 2 to Layer 7. Use the catalog to find a specification and its successors, then use a profile to see which behavior has actually been checked.

## Start with RSTP

The [RSTP profile](profiles/l2/rstp.md) covers timer boundaries, port role selection and the Proposal/Agreement exchange. The [requirement records](requirements/rstp.json) identify what needs evidence. An empty evidence field means the corresponding check is still open.

| Question | Where to look |
| --- | --- |
| Which edition applies to bridging? | [IEEE 802.1Q](ieee/802.1Q.md) |
| How do link aggregation and Ethernet fit in? | [IEEE 802.1AX](ieee/802.1AX.md) and [IEEE 802.3](ieee/802.3.md) |
| What justifies a conformance claim? | [Evidence rules](requirements/README.md) |
| What can be copied into this repository? | [Import policy](SOURCES.md) |

Only text files belong in this repository. Original documents, reference metadata and implementation evidence have distinct origins and licensing terms. A reference in a profile makes no claim that a switch conforms to a standard.

## Query the snapshot

Use Go 1.24 or newer in a clean checkout. The CLI uses only the standard library. Run it from the repository root and keep compiled binaries outside the tree.

```sh
go run ./cmd/specctl verify
go run ./cmd/specctl search rstp
go run ./cmd/specctl show rfc9293
go run ./cmd/specctl dependencies rfc8200
go run ./cmd/specctl coverage l2
go run ./cmd/specctl outdated rfc2460
```

For example, `dependencies rfc8200` distinguishes the replacement of RFC 2460 from the update by RFC 9673. Search spans titles, status, IEEE references, requirements and IANA protocol numbers. Use `show RSTP-TIMERS` to inspect a requirement. Omit the RFC argument to `outdated` to list all known replacements.

The full [RFC index](catalog/documents.json), [relationships](catalog/relationships.json) and [errata index](errata/index.json) are independent of the [full-text allowlist](SOURCES.md). The [IEEE catalog](catalog/ieee.json) links to original notes.

## Updates

Only `sync` contacts upstream services. Run `go run ./cmd/specctl sync --check` to compare the snapshot without writing. On a clean update branch run `go run ./cmd/specctl sync`, inspect the diff, then run `go run ./cmd/specctl verify`. Submit data changes as a separate pull request for CI and independent review. See [maintenance](SOURCES.md#maintaining-the-snapshot) for failure handling.
