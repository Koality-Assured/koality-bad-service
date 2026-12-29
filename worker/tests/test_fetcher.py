"""Functional tests for the job source-document fetcher."""

import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

from worker import fetcher

SYNTHETIC_BODY = "Synthetic internal document service response for practice jobs."


class _StubHandler(BaseHTTPRequestHandler):
    def do_GET(self):  # noqa: N802 - http.server API
        data = SYNTHETIC_BODY.encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", "text/plain; charset=utf-8")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def log_message(self, *args):
        pass


class TestFetchExcerpt:
    def test_fetches_local_stub(self):
        server = ThreadingHTTPServer(("127.0.0.1", 0), _StubHandler)
        thread = threading.Thread(target=server.serve_forever, daemon=True)
        thread.start()
        try:
            url = f"http://127.0.0.1:{server.server_address[1]}/docs/synthetic.txt"
            excerpt = fetcher.fetch_excerpt(url)
        finally:
            server.shutdown()
            thread.join(timeout=5)
            server.server_close()
        assert excerpt == SYNTHETIC_BODY

    def test_limit_truncates(self):
        server = ThreadingHTTPServer(("127.0.0.1", 0), _StubHandler)
        thread = threading.Thread(target=server.serve_forever, daemon=True)
        thread.start()
        try:
            url = f"http://127.0.0.1:{server.server_address[1]}/docs/synthetic.txt"
            excerpt = fetcher.fetch_excerpt(url, limit=10)
        finally:
            server.shutdown()
            thread.join(timeout=5)
            server.server_close()
        assert len(excerpt) == 10
        assert excerpt == SYNTHETIC_BODY[:10]
