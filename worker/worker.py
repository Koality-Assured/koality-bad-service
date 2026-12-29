"""Local training worker.

Claims queued review jobs from the API, runs the synthetic-document analysis,
stores the report in the shared reports volume, and posts the result back.
Runs only inside the documented local isolation boundary.
"""

import json
import os
import sys
import time
import urllib.error
import urllib.request

from worker import analyze as analyze_module
from worker import cache as cache_module
from worker import fetcher

API_URL = os.environ.get("API_URL", "http://127.0.0.1:8080")
CACHE_DIR = os.environ.get("CACHE_DIR", "localbench-data/cache")
REPORTS_DIR = os.environ.get("REPORTS_DIR", "localbench-data/reports")
POLL_SECONDS = float(os.environ.get("POLL_SECONDS", "0.5"))


def _post(api_url, path, payload=None):
    data = None
    headers = {}
    if payload is not None:
        data = json.dumps(payload).encode("utf-8")
        headers["Content-Type"] = "application/json"
    req = urllib.request.Request(
        api_url.rstrip("/") + path, data=data, headers=headers, method="POST"
    )
    try:
        with urllib.request.urlopen(req, timeout=15) as resp:
            body = resp.read()
            if resp.status == 204 or not body:
                return None
            return json.loads(body.decode("utf-8"))
    except urllib.error.HTTPError as err:
        if err.code == 204:
            return None
        raise


def claim_job(api_url):
    """Claim the next queued review, or return None when the queue is empty."""
    return _post(api_url, "/internal/jobs/claim")


def post_result(api_url, payload):
    _post(api_url, "/internal/results", payload)


def process_once(api_url, cache_dir, reports_dir):
    """Claim and finish at most one job. Returns True when a job was handled."""
    job = claim_job(api_url)
    if job is None:
        return False

    job_id = job["id"]
    sample_id = job["sample_id"]
    sample_text = job.get("sample_text", "")

    cached = cache_module.load(cache_dir, f"analysis-{job_id}")
    if cached is not None:
        stats = cached
    else:
        stats = analyze_module.analyze(sample_id, sample_text, cache_dir)
        cache_module.save(cache_dir, f"analysis-{job_id}", stats)

    source_url = job.get("source_url") or ""
    if source_url:
        stats["source_url"] = source_url
        try:
            stats["source_excerpt"] = fetcher.fetch_excerpt(source_url)
        except Exception as err:  # noqa: BLE001 - keep the practice job moving
            stats["source_excerpt"] = f"(fetch failed: {err})"

    summary = analyze_module.summarize(sample_id, stats)
    report_name = f"report-{job_id}.txt"
    report_body = analyze_module.report_text(sample_id, sample_id, stats)
    report_path = os.path.join(reports_dir, report_name)
    os.makedirs(reports_dir, exist_ok=True)
    with open(report_path, "w", encoding="utf-8") as handle:
        handle.write(report_body)

    post_result(api_url, {
        "id": job_id,
        "summary": summary,
        "stats": analyze_module.dumps(stats),
        "report_file": report_name,
    })
    return True


def main(argv):
    api_url = argv[1] if len(argv) > 1 else API_URL
    cache_dir = os.environ.get("CACHE_DIR", CACHE_DIR)
    reports_dir = os.environ.get("REPORTS_DIR", REPORTS_DIR)
    print(f"local training worker connecting to {api_url}", flush=True)
    while True:
        try:
            process_once(api_url, cache_dir, reports_dir)
        except Exception as err:  # noqa: BLE001 - a local training loop never crashes the host
            print(f"worker step failed: {err}", file=sys.stderr, flush=True)
        time.sleep(POLL_SECONDS)


if __name__ == "__main__":
    main(sys.argv)
