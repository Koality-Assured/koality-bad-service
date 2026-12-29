"""End-to-end worker cycle test against an in-process stub of the API."""

import json
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

from worker import worker

SAMPLE_TEXT = (
    "Register drawer log for the training cafe, day three. The morning float "
    "was counted twice by two trainees and matched the practice slip."
)


class _StubAPIHandler(BaseHTTPRequestHandler):
    """Minimal stand-in for the Go API's claim/result endpoints."""

    def do_POST(self):  # noqa: N802 - http.server API
        length = int(self.headers.get("Content-Length", 0))
        body = self.rfile.read(length) if length else b""
        if self.path == "/internal/jobs/claim":
            if self.server.jobs:
                job = self.server.jobs.pop(0)
                self._respond(200, job)
            else:
                self._respond(204, None)
        elif self.path == "/internal/results":
            self.server.results.append(json.loads(body.decode("utf-8")))
            self._respond(204, None)
        else:
            self._respond(404, None)

    def _respond(self, status, payload):
        data = b"" if payload is None else json.dumps(payload).encode("utf-8")
        self.send_response(status)
        if payload is not None:
            self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        if data:
            self.wfile.write(data)

    def log_message(self, *args):
        pass


def _start_stub(jobs):
    server = ThreadingHTTPServer(("127.0.0.1", 0), _StubAPIHandler)
    server.jobs = list(jobs)
    server.results = []
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    return server, thread


class TestProcessOnce:
    def test_claims_analyzes_and_reports(self, tmp_path):
        job = {
            "id": 5,
            "sample_id": "sample-003",
            "sample_text": SAMPLE_TEXT,
            "source_url": "",
        }
        server, thread = _start_stub([job])
        try:
            url = f"http://127.0.0.1:{server.server_address[1]}"
            handled = worker.process_once(url, str(tmp_path / "cache"), str(tmp_path / "reports"))
            assert handled is True

            again = worker.process_once(url, str(tmp_path / "cache"), str(tmp_path / "reports"))
            assert again is False
        finally:
            server.shutdown()
            thread.join(timeout=5)
            server.server_close()

        assert len(server.results) == 1
        result = server.results[0]
        assert result["id"] == 5
        assert result["report_file"] == "report-5.txt"
        assert "sample-003" in result["summary"]
        stats = json.loads(result["stats"])
        assert stats["word_count"] == len(SAMPLE_TEXT.split())
        assert "retail" in stats["categories"]

        report = (tmp_path / "reports" / "report-5.txt").read_text(encoding="utf-8")
        assert "sample-003" in report
        assert "synthetic training data" in report

    def test_cached_analysis_reused(self, tmp_path):
        job = {
            "id": 6,
            "sample_id": "sample-003",
            "sample_text": SAMPLE_TEXT,
            "source_url": "",
        }
        server, thread = _start_stub([job, dict(job)])
        try:
            url = f"http://127.0.0.1:{server.server_address[1]}"
            cache_dir = str(tmp_path / "cache")
            reports_dir = str(tmp_path / "reports")
            assert worker.process_once(url, cache_dir, reports_dir) is True
            assert worker.process_once(url, cache_dir, reports_dir) is True
        finally:
            server.shutdown()
            thread.join(timeout=5)
            server.server_close()

        assert len(server.results) == 2
        first = json.loads(server.results[0]["stats"])
        second = json.loads(server.results[1]["stats"])
        assert first == second
