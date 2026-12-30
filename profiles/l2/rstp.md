# Rapid Spanning Tree Protocol (RSTP)

This profile defines candidate audit cases for [IEEE 802.1Q-2022](../../ieee/802.1Q.md).
The requirement IDs below identify work awaiting clause review. No case
has a verified expected result, implementation, proof or test result yet.

## Audit matrix

| Requirement ID | Positive case | Negative or boundary case | Observations |
| --- | --- | --- | --- |
| `RSTP-TIMERS` | Receive a fresh bridge protocol data unit (BPDU), then refresh it before expiry. | Stop refreshes. Sample one tick before expiry, at expiry and one tick after. Repeat with a delayed BPDU. | Record received timer fields, units, conversion to local ticks, remaining lifetime and the first role change. |
| `RSTP-ROLES` | Give two ports paths to the same root with different costs. Reverse the costs. | Tie the costs and vary one bridge or port identifier at a time. Repeat with reversed arrival order and then disable the selected port. | Capture candidate priority vectors, selected root, role of each port and forwarding state after every event. |
| `RSTP-HANDSHAKE` | Exchange Proposal and Agreement on a point-to-point link with a second non-edge port initially forwarding. | Delay synchronization, drop the Agreement, then deliver it after a role change. Repeat on a shared link. | Capture each port's synchronization state, BPDU flags and the ordering of agreement, learning and forwarding. |

## Recording evidence

1. Pin the edition, applicable amendments and exact clause. Derive the
   expected transitions and any permitted timing range from that text.
2. Fix the topology, initial port states, clock resolution and event order.
   Supply the same events to the model and the Go implementation.
3. Compare intermediate states, emitted BPDUs and errors. For a discrepancy,
   retain the smallest reproducing trace, expected and observed values,
   first diverging event and affected revision.
4. Track source review, implementation, theorem and differential test
   independently. Link the theorem and its assumptions, test case, commit
   and CI result to the same requirement ID.
