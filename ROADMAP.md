# Coverage roadmap

The RFC index spans the full published series. Implementation profiles advance independently in the order below. Each profile should name its applicable editions and amendments, list observable behavior and link every coverage claim to reproducible evidence.

| Phase | Area | Planned coverage |
| --- | --- | --- |
| P0 | L2 | Ethernet, VLAN, QinQ, FDB, STP, [RSTP](profiles/l2/rstp.md), MSTP |
| P1 | L2 management | LACP, LLDP, IGMP/MLD snooping, 802.1X |
| P2 | L3 | IPv4, IPv6, ARP, NDP, ICMP, DHCP |
| P3 | Routing | OSPF, BGP, IS-IS, BFD, VRRP, ECMP |
| P4 | Overlay and forwarding | VXLAN, EVPN, GRE, Geneve, MPLS |
| P5 | L4 | TCP, UDP, SCTP, NAT, load balancing |
| P6 | L7 and supporting transports | DNS, HTTP/1.1, HTTP/2, HTTP/3, TLS, QUIC, WebSocket |
| P7 | Management | NETCONF, RESTCONF, YANG, SNMP, gNMI, OpenConfig |

## First audit

1. Establish the applicable published IEEE 802.1Q edition and amendments for each RSTP behavior.
2. Check the exact clauses against the official text. Record each discrepancy separately with a minimal input, expected outcome and observed outcome.
3. Link the reviewed requirement to a revision of the model, an AnTT theorem with explicit assumptions and a Go differential test. Exercise both successful and failing paths on identical inputs.
4. Publish the immutable evidence for each independent check. Keep unresolved cases visible when adding the next profile.
