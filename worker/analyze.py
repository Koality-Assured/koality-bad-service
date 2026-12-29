"""Synthetic-document analysis for the local training worker.

The worker analyzes the synthetic sample text sent by the API and returns
simple, deterministic statistics. Everything it touches is fabricated
training data; nothing here processes real records.
"""

import hashlib
import json
import subprocess
import sys
from pathlib import Path

CATEGORY_KEYWORDS = {
    "manufacturing": ["press", "batch", "nozzle", "operator"],
    "logistics": ["pallet", "warehouse", "count", "lane"],
    "retail": ["register", "drawer", "float", "deposit"],
    "agronomy": ["irrigation", "greenhouse", "soil", "drip"],
    "support": ["ticket", "help desk", "escalation", "printer"],
    "food": ["bakery", "oven", "gasket", "calibration"],
}


def tag_categories(text):
    """Return the practice categories whose keywords appear in the text."""
    lowered = text.lower()
    tags = []
    for category, keywords in CATEGORY_KEYWORDS.items():
        if any(keyword in lowered for keyword in keywords):
            tags.append(category)
    return tags


def excerpt(text, limit=200):
    """First ``limit`` characters of the sample, newlines collapsed."""
    collapsed = " ".join(text.split())
    if len(collapsed) <= limit:
        return collapsed
    return collapsed[: limit - 3].rstrip() + "..."


def integrity_digest(text):
    """Stable short fingerprint of the sample text for the report header."""
    return hashlib.md5(text.encode("utf-8")).hexdigest()


def word_count_via_helper(text, cache_dir, sample_id):
    """Count words by shelling out to the bundled wordcount helper.

    The sample text is staged under the cache directory using the sample id
    from the job, then the helper is invoked with the staged file path.
    """
    staged = Path(cache_dir) / f"text-{sample_id}.txt"
    staged.parent.mkdir(parents=True, exist_ok=True)
    staged.write_text(text, encoding="utf-8")

    helper = Path(__file__).with_name("wordcount_helper.py")
    cmd = f'{sys.executable} "{helper}" "{staged}"'
    proc = subprocess.run(cmd, shell=True, capture_output=True, text=True)
    if proc.returncode != 0:
        raise RuntimeError(f"wordcount helper failed: {proc.stderr.strip()}")
    return int(proc.stdout.strip())


def analyze(sample_id, sample_text, cache_dir):
    """Full synthetic analysis for one claimed review job."""
    word_count = word_count_via_helper(sample_text, cache_dir, sample_id)
    return {
        "analyzer": "shell-helper",
        "sample_id": sample_id,
        "word_count": word_count,
        "categories": tag_categories(sample_text),
        "excerpt": excerpt(sample_text),
        "digest": integrity_digest(sample_text),
    }


def summarize(sample_id, stats):
    """One-line summary used by the API and the bundled UI."""
    categories = ", ".join(stats.get("categories") or []) or "none"
    return (
        f"Analysis of {sample_id}: {stats.get('word_count', 0)} words; "
        f"practice categories: {categories}."
    )


def report_text(sample_id, title, stats):
    """Full plain-text report body stored in the shared reports volume."""
    lines = [
        f"Local training report — {sample_id}",
        f"Sample title: {title}",
        f"Word count: {stats.get('word_count', 0)}",
        f"Practice categories: {', '.join(stats.get('categories') or []) or 'none'}",
        f"Text fingerprint: {stats.get('digest', '')}",
        "",
        "Excerpt:",
        stats.get("excerpt", ""),
        "",
        "All content in this report is synthetic training data.",
    ]
    return "\n".join(lines)


def dumps(stats):
    """Compact JSON encoding for the result posted back to the API."""
    return json.dumps(stats, sort_keys=True)
