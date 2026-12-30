# Reading the evidence

A record identifies one behavior, its profile, the edition under review and the precise clause once known. The initial RSTP records are audit targets. Split them into atomic assertions before recording evidence for narrower claims.

| Field | What the reviewer should be able to reproduce |
| --- | --- |
| `source_review` | Compare the requirement with the cited clause and amendments in the official text. |
| `implementation` | Locate the exact model symbol and its input and error semantics. |
| `proof` | Check the AnTT theorem, model revision, assumptions and proof result. |
| `test` | Repeat the differential test of model and Go code on identical inputs, including boundaries and errors. |

Each independent field starts as `null`. A record of evidence names a `symbol`, full Git commit `sha`, HTTPS `url` to the reviewed artifact at that SHA and HTTPS `ci` link to its run. Use a GitHub file permalink containing `/blob/<sha>/<file>` or a GitLab file permalink containing `/-/blob/<sha>/<file>`. A line anchor may follow the file path. The source review artifact is the versioned review note, with the official edition and clause recorded on the requirement. Cite only material approved for public release.

Coverage counts linked evidence separately for each field. A reviewer must inspect the cited result and scope before accepting a link. An offline structural check cannot validate a remote job or prove the theorem. An uncovered requirement remains in the denominator.
