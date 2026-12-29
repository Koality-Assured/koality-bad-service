# Koality Bad Service

> Intentionally vulnerable code-review benchmark in development. It is not a
> production service. Never deploy or expose a future runnable version to the
> public Internet.

The benchmark is intended for report-only code review. Use synthetic data and,
once the local runner is published, run it only in the documented local
isolation boundary. The `main` branch now contains the first runnable service
slice — a TypeScript UI, a Go API, and a Python worker composed behind a
single internal container network. See [`docs/local-run.md`](docs/local-run.md)
for build, run, and boundary-validation instructions.

The separate [public findings and scoring repository](https://github.com/Koality-Assured/koality-bad-service-findings)
is an evaluator reference, not a secret. **Reviewers must not consult it during
benchmark runs.** See [`AGENTS.md`](AGENTS.md) for the mandatory review rules.
