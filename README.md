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
