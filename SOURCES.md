# Sources and import decisions

Use an official HTTPS endpoint. Record the edition or identifier, URL, redistribution basis and file digest for each imported original. Keep unrelated text, contact details from errata, drafts, mirrored standards, binary files and PDFs out of the repository. When rights are uncertain, keep only a factual reference and a link.

## RFC series

Use the [RFC Editor index](https://www.rfc-editor.org/rfc-index.xml) for publication metadata and the directed `updates` and `obsoletes` relationships. Derive inverse links when reading the catalog. Check the status and stream of imported originals against the [IETF Datatracker API](https://datatracker.ietf.org/api/). A new RFC does not automatically replace an earlier one.

Keep only the erratum number, RFC number, type and [official status](https://www.rfc-editor.org/series/rfc-errata/) from the [errata feed](https://www.rfc-editor.org/api/v1/errata.json). Only `Verified` counts as confirmed. Read any correction at the RFC Editor before applying it to a requirement. Never patch the original.

### Full-text allowlist

| Document | Stream and date | Redistribution basis |
| --- | --- | --- |
| [RFC 8200](https://www.rfc-editor.org/rfc/rfc8200.txt) | IETF, July 2017 | TLP 5.0 §3.c.i, full unchanged text including notices |
| [RFC 9293](https://www.rfc-editor.org/rfc/rfc9293.txt) | IETF, August 2022 | TLP 5.0 §3.c.i, full unchanged text including notices |

Check the [applicable version by publication date](https://trustee.ietf.org/documents/trust-legal-provisions/), [license grant and restrictions](https://trustee.ietf.org/documents/trust-legal-provisions/tlp-5/) and individual copyright notices. Both originals include notices about pre-November 2008 contributions. Preserve every byte, including any BOM, page breaks, spaces and line endings. Treat any change to a pinned original as a review event. Indexing a document does not add it to this allowlist.

## IEEE

Cite the designation, edition, amendment and official page. Write original notes and audit questions. Consult the licensed official text before recording a clause as reviewed. Follow [IEEE permissions](https://standards.ieee.org/ipr/stdspermission/) for any proposed reproduction. Do not import standards text, tables, figures or third-party copies.

## IANA

The initial source is the [Protocol Numbers registry](https://www.iana.org/assignments/protocol-numbers/) in [CSV format](https://www.iana.org/assignments/protocol-numbers/protocol-numbers-1.csv). The [joint licensing statement](https://www.iana.org/help/licensing-terms) covers applicable IANA and IETF rights in technical registry data. It does not extend to linked references or grant third-party rights.
