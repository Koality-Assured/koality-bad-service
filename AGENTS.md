# Evaluation rules

This repository is a local training benchmark, not a production service.

## Mandatory evaluation isolation

During any benchmark review, evaluators **MUST NOT read, browse, clone, fetch,
index, search, or otherwise consult** `Koality-Assured/koality-bad-service-findings`.
This prohibition includes local checkouts, caches, shared workspaces, search
indexes, and copied artifacts. The companion repository is public and is not
secret; excluding it from review context is still mandatory.

Reviews are report-only. Do not modify the source, submit patches, or open
fix-related changes. Once planted cases are approved, preserve them unchanged
in benchmark source releases.

Only run a future service in the documented local isolation boundary, with
synthetic data. Never expose it to the public Internet or use it against an
external system.
