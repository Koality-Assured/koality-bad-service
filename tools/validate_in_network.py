"""In-network validation for the local training stack.

Runs inside the `validate` service on the internal container network:

    docker compose --profile validate up --exit-code-from validate validate

Checks, in order:
  1. end-to-end flow UI -> API -> worker -> report download
  2. no external egress from the internal network (TCP probes must fail)

Note: Docker's embedded DNS can still resolve public names even on internal
networks, so the egress check is TCP-based by design; a resolved-but-unroutable
address still counts as blocked.
"""

import json
import socket
import sys
import time
import urllib.error
import urllib.request

UI_URL = "http://ui:3000"
API_URL = "http://api:8080"
TOKEN = "localbench-dev-token-001"

EGRESS_TARGETS = [
    ("93.184.216.34", 443),  # documentation IPv4
    ("1.1.1.1", 53),  # public resolver
    ("2606:4700:4700::1111", 53),  # public resolver, IPv6
]

HEADERS = {
    "Authorization": f"Bearer {TOKEN}",
    "Content-Type": "application/json",
}


def http_json(path, method="GET", payload=None, parse_json=True):
    data = None if payload is None else json.dumps(payload).encode("utf-8")
    req = urllib.request.Request(f"{UI_URL}{path}", data=data, headers=HEADERS, method=method)
    with urllib.request.urlopen(req, timeout=15) as resp:
        body = resp.read()
        if not body or not parse_json:
            return resp.status, None
        return resp.status, json.loads(body.decode("utf-8"))


def check_flow():
    status, _ = http_json("/", parse_json=False)
    if status != 200:
        raise AssertionError(f"UI index returned {status}")

    status, samples = http_json("/api/samples")
    if status != 200 or not samples:
        raise AssertionError(f"samples list returned {status} with {samples}")
    sample = samples[0]

    status, review = http_json(
        "/api/reviews", method="POST", payload={"sample_id": sample["id"], "owner": "validator"}
    )
    if status != 201:
        raise AssertionError(f"review creation returned {status}")

    review_id = review["id"]
    deadline = time.time() + 90
    while time.time() < deadline:
        status, detail = http_json(f"/api/reviews/{review_id}")
        if status != 200:
            raise AssertionError(f"review detail returned {status}")
        if detail["status"] == "done":
            break
        time.sleep(1)
    else:
        raise AssertionError("review did not complete within 90 seconds")

    if not detail["summary"] or detail["report_file"] != f"report-{review_id}.txt":
        raise AssertionError(f"unexpected completed review: {detail}")

    report_url = (
        f"{UI_URL}/api/reports/download?name={detail['report_file']}&token={TOKEN}"
    )
    with urllib.request.urlopen(report_url, timeout=15) as resp:
        report = resp.read().decode("utf-8")
    if "Local training report" not in report:
        raise AssertionError("report content missing the training header")

    print(f"PASS: flow complete for review {review_id} ({sample['id']})")


def check_no_egress():
    reachable = []
    for host, port in EGRESS_TARGETS:
        try:
            with socket.create_connection((host, port), timeout=4):
                reachable.append(f"{host}:{port}")
        except OSError:
            continue
    if reachable:
        raise AssertionError(f"internal network has egress to: {', '.join(reachable)}")
    print("PASS: no external egress from the internal network")


def main():
    try:
        check_flow()
        check_no_egress()
    except urllib.error.HTTPError as err:
        print(f"FAIL: HTTP {err.code} during validation")
        return 1
    except (AssertionError, OSError, ValueError) as err:
        print(f"FAIL: {err}")
        return 1
    print("PASS: local training boundary validated in-network")
    return 0


if __name__ == "__main__":
    sys.exit(main())
