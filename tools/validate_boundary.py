"""Host-side runtime-boundary checks for the local training compose stack.

Run on a machine with Docker + Compose v2 (the stack itself is never run on
this training repo's CI host):

    python tools/validate_boundary.py

Asserts, from `docker compose config`:
  * exactly one network is declared and it is internal-only
  * every service attaches only to that internal network
  * no service publishes any host port
"""

import json
import subprocess
import sys

COMPOSE_DIR_NAME = "koality-bad-service"


def compose_config_json(compose_dir):
    out = subprocess.run(
        ["docker", "compose", "config", "--format", "json"],
        cwd=compose_dir,
        capture_output=True,
        text=True,
        check=True,
    )
    return json.loads(out.stdout)


def fail(messages):
    for message in messages:
        print(f"FAIL: {message}")
    return 1


def validate(config):
    problems = []

    networks = config.get("networks") or {}
    if set(networks) != {"internal"}:
        problems.append(f"expected exactly one network named 'internal', got {sorted(networks)}")
    internal = networks.get("internal", {})
    if not internal.get("internal"):
        problems.append("network 'internal' is not marked internal: true")

    for name, service in (config.get("services") or {}).items():
        if service.get("ports"):
            problems.append(f"service '{name}' publishes host ports: {service['ports']}")
        attached = service.get("networks")
        if not attached:
            problems.append(f"service '{name}' does not declare a network (would join the default bridge)")
            continue
        if isinstance(attached, list):
            extra = set(attached) - {"internal"}
        else:
            extra = set(attached) - {"internal"}
        if extra:
            problems.append(f"service '{name}' attaches to non-internal networks: {sorted(extra)}")

    if problems:
        return fail(problems)

    print("PASS: one internal-only network, all services attached, no published ports")
    return 0


def main(argv):
    compose_dir = argv[1] if len(argv) > 1 else "."
    try:
        config = compose_config_json(compose_dir)
    except FileNotFoundError:
        print("FAIL: docker CLI not found; run this where Docker is installed")
        return 1
    except subprocess.CalledProcessError as err:
        print(f"FAIL: docker compose config failed: {err.stderr.strip()}")
        return 1
    return validate(config)


if __name__ == "__main__":
    sys.exit(main(sys.argv))
