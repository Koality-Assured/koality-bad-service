# Koality Bad Service

> Intentionally vulnerable code-review benchmark in development. It is not a
> production service. Never deploy or expose a future runnable version to the
> public Internet.

The benchmark is intended for report-only code review. Use synthetic data and,
once the local runner is published, run it only in the documented local
isolation boundary. The current `main` branch is a repository placeholder; it
does not yet contain the runnable service or planted benchmark cases.

The separate [public findings and scoring repository](https://github.com/Koality-Assured/koality-bad-service-findings)
is an evaluator reference, not a secret. **Reviewers must not consult it during
benchmark runs.** See [`AGENTS.md`](AGENTS.md) for the mandatory review rules.
