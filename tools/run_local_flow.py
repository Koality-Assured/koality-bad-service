"""Native (non-Docker) end-to-end check of the full training flow.

Builds and runs the three components on loopback with temporary state and
drives one complete review through the bundled UI proxy:

    python tools/run_local_flow.py

This validates application logic only. The container runtime boundary
(internal network, no published ports, no egress) is validated separately by
tools/validate_boundary.py and tools/validate_in_network.py on a Docker host.
"""

import json
import os
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
UI_PORT = 18080
API_PORT = 18081
UI_URL = f"http://127.0.0.1:{UI_PORT}"
API_URL = f"http://127.0.0.1:{API_PORT}"
TOKEN = "localbench-dev-token-001"

HEADERS = {
    "Authorization": f"Bearer {TOKEN}",
    "Content-Type": "application/json",
}


def http_json(url, method="GET", payload=None):
    data = None if payload is None else json.dumps(payload).encode("utf-8")
    req = urllib.request.Request(url, data=data, headers=HEADERS, method=method)
    with urllib.request.urlopen(req, timeout=15) as resp:
        body = resp.read()
        return resp.status, (json.loads(body.decode("utf-8")) if body else None)


def wait_ready(url, timeout=30):
    deadline = time.time() + timeout
    last_error = None
    while time.time() < deadline:
        try:
            with urllib.request.urlopen(url, timeout=3) as resp:
                if resp.status == 200:
                    return
        except (urllib.error.URLError, OSError) as err:
            last_error = err
        time.sleep(0.3)
    raise RuntimeError(f"{url} not ready: {last_error}")


def stop(proc):
    if proc.poll() is None:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            if os.name == "nt":
                subprocess.run(["taskkill", "/F", "/T", "/PID", str(proc.pid)], check=False)
            else:
                proc.kill()


def main():
    tmp = tempfile.mkdtemp(prefix="localbench-flow-")
    goos = "windows" if os.name == "nt" else "linux"
    api_bin = os.path.join(tmp, f"api-{goos}")
    print(f"building API into {api_bin}")
    subprocess.run(
        ["go", "build", "-o", api_bin, "."],
        cwd=os.path.join(ROOT, "api"),
        check=True,
    )

    api_env = dict(
        os.environ,
        API_ADDR=f"127.0.0.1:{API_PORT}",
        DB_PATH=os.path.join(tmp, "reviews.db"),
        REPORTS_DIR=os.path.join(tmp, "reports"),
        SAMPLES_PATH=os.path.join(ROOT, "data", "samples.json"),
    )
    api = subprocess.Popen([api_bin], cwd=ROOT, env=api_env)

    worker_env = dict(
        os.environ,
        API_URL=API_URL,
        CACHE_DIR=os.path.join(tmp, "cache"),
        REPORTS_DIR=os.path.join(tmp, "reports"),
        POLL_SECONDS="0.2",
    )
    worker = subprocess.Popen(
        [sys.executable, "-m", "worker.worker", API_URL], cwd=ROOT, env=worker_env
    )

    ui_env = dict(os.environ, PORT=str(UI_PORT), API_URL=API_URL)
    ui = subprocess.Popen(["node", os.path.join("ui", "server.mjs")], cwd=ROOT, env=ui_env)

    try:
        wait_ready(f"{API_URL}/healthz")
        wait_ready(f"{UI_URL}/")

        status, _ = http_json(f"{UI_URL}/api/samples")
        assert status == 200, f"samples status {status}"

        status, samples = http_json(f"{UI_URL}/api/samples")
        sample = samples[0]
        status, review = http_json(
            f"{UI_URL}/api/reviews",
            method="POST",
            payload={"sample_id": sample["id"], "owner": "flow-check"},
        )
        assert status == 201, f"create status {status}"

        review_id = review["id"]
        deadline = time.time() + 60
        detail = None
        while time.time() < deadline:
            _, detail = http_json(f"{UI_URL}/api/reviews/{review_id}")
            if detail["status"] == "done":
                break
            time.sleep(0.5)
        else:
            raise AssertionError("review did not complete within 60 seconds")

        assert detail["summary"], "completed review has no summary"
        assert detail["report_file"] == f"report-{review_id}.txt", detail

        report_url = (
            f"{UI_URL}/api/reports/download?name={detail['report_file']}&token={TOKEN}"
        )
        with urllib.request.urlopen(report_url, timeout=15) as resp:
            report = resp.read().decode("utf-8")
        assert "Local training report" in report

        print(
            "PASS: UI -> API -> worker -> report flow complete for review "
            f"{review_id} ({sample['id']})"
        )
        return 0
    finally:
        for proc in (ui, worker, api):
            stop(proc)


if __name__ == "__main__":
    sys.exit(main())
