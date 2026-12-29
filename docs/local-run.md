# Local run guide

The runnable service in this repository is a local training bench: a bundled
web UI, a Go API, and a Python worker that analyzes synthetic sample
documents. It is **not** a production service, has no deployment path, and
must never be exposed beyond the isolated local runtime.

## Boundary

`docker-compose.yml` enforces the entire runtime boundary:

- exactly one container network, declared `internal: true` — no external
  connectivity for any component
- **no published host ports** anywhere; the UI, API, and worker are reachable
  only from inside the internal network
- no host-facing proxies or relay services; nothing in the stack can dial out
- persistent state lives only in disposable named volumes
  (`localbench-db`, `localbench-cache`, `localbench-reports`)

Interactive browser access is intentionally not provided by the compose file.
The UI is a real component of the flow and is exercised in-network by the
validator below; enabling host access would require a separate, explicitly
approved boundary change.

## Prerequisites

- Docker with Compose v2 (a recent, supported engine — older engines have
  known localhost-port-publishing caveats that this stack does not rely on,
  but validation assumes a current engine)
- Optional, for the native logic check: Go 1.22+, Node 22+, Python 3.11+

## Run in the isolated boundary

```sh
docker compose up --build
docker compose logs -f api worker ui
docker compose down -v   # stop and discard all disposable state
```

All data is synthetic (see `data/samples.json`). No secrets, real records, or
network egress are involved at runtime.

## Validate the runtime boundary

```sh
# host-side config assertions (networks, attachment, published ports)
python tools/validate_boundary.py

# in-network flow + egress check
docker compose --profile validate up --exit-code-from validate validate
```

The validator drives one full review through the UI proxy, the API, and the
worker, downloads the resulting report, and then confirms that TCP egress to
public addresses fails from the internal network. Docker's embedded DNS may
still resolve public names even on internal networks, so the egress check is
TCP-based by design.

## Native logic check (no Docker)

```sh
python tools/run_local_flow.py
```

Builds the API, starts all three components on loopback with temporary
state, and asserts the queued → analyzed → reported flow. This validates
application logic only and is not a substitute for the boundary checks above.

## Component-level tests

```sh
go test ./...            # from api/
npm test                 # from ui/ (vitest)
python -m pytest worker/tests -q
```

## Reviewer rules

See `AGENTS.md`. Reviews are report-only; the companion findings repository
must never be consulted during a benchmark run; planted cases are preserved
unchanged in benchmark source releases.
