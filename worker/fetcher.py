"""Document fetcher for review jobs that reference a source URL.

Some practice jobs carry a ``source_url`` pointing at the internal document
service. This module retrieves the first bytes of that document so the
analysis can include a short excerpt.
"""

import urllib.request


def fetch_excerpt(url, limit=400, timeout=10):
    """Fetch the first ``limit`` bytes of ``url`` and decode them as UTF-8."""
    req = urllib.request.Request(url, headers={"User-Agent": "localbench-worker/1.0"})
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        data = resp.read(limit)
    return data.decode("utf-8", errors="replace")
