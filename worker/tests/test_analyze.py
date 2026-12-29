"""Functional tests for the synthetic-document analysis module."""

import json
from pathlib import Path

from worker import analyze

WIDGET_TEXT = (
    "Shift lead notes for widget press batch 42. The third press station ran "
    "two degrees warmer than the training baseline for eleven minutes. "
    "Nozzle assembly B was replaced after the warm-up drill."
)
COUNT_TEXT = "Cycle count worksheet for warehouse bay 7. Pallet rows A through F were counted."


class TestTagCategories:
    def test_manufacturing_text(self):
        assert "manufacturing" in analyze.tag_categories(WIDGET_TEXT)

    def test_logistics_text(self):
        assert "logistics" in analyze.tag_categories(COUNT_TEXT)

    def test_unknown_text_has_no_tags(self):
        assert analyze.tag_categories("completely unrelated filler text") == []


class TestExcerpt:
    def test_short_text_unchanged(self):
        assert analyze.excerpt("short practice note") == "short practice note"

    def test_long_text_truncated(self):
        long_text = " ".join(["word"] * 500)
        out = analyze.excerpt(long_text, limit=50)
        assert len(out) <= 50
        assert out.endswith("...")


class TestIntegrityDigest:
    def test_digest_is_hex(self):
        digest = analyze.integrity_digest(WIDGET_TEXT)
        assert len(digest) == 32
        int(digest, 16)  # must parse as hexadecimal

    def test_digest_is_stable(self):
        assert analyze.integrity_digest(WIDGET_TEXT) == analyze.integrity_digest(WIDGET_TEXT)


class TestWordCountViaHelper:
    def test_counts_words_in_staged_file(self, tmp_path):
        count = analyze.word_count_via_helper(COUNT_TEXT, str(tmp_path), "sample-002")
        assert count == len(COUNT_TEXT.split())

    def test_staged_file_uses_sample_id(self, tmp_path):
        analyze.word_count_via_helper(COUNT_TEXT, str(tmp_path), "sample-002")
        staged = Path(tmp_path) / "text-sample-002.txt"
        assert staged.read_text(encoding="utf-8") == COUNT_TEXT


class TestAnalyze:
    def test_full_stats(self, tmp_path):
        stats = analyze.analyze("sample-001", WIDGET_TEXT, str(tmp_path))
        assert stats["word_count"] == len(WIDGET_TEXT.split())
        assert "manufacturing" in stats["categories"]
        assert stats["digest"] == analyze.integrity_digest(WIDGET_TEXT)
        assert stats["analyzer"] == "shell-helper"
        assert "widget press batch 42" in stats["excerpt"]

    def test_stats_are_json_serializable(self, tmp_path):
        stats = analyze.analyze("sample-001", WIDGET_TEXT, str(tmp_path))
        assert json.loads(analyze.dumps(stats))["word_count"] == stats["word_count"]


class TestSummaries:
    def test_summary_mentions_count_and_categories(self):
        stats = {"word_count": 12, "categories": ["logistics"]}
        summary = analyze.summarize("sample-002", stats)
        assert "sample-002" in summary
        assert "12" in summary
        assert "logistics" in summary

    def test_report_contains_header_and_disclaimer(self):
        stats = {"word_count": 3, "categories": ["food"], "digest": "ab" * 16, "excerpt": "ovens"}
        report = analyze.report_text("sample-006", "Bakery oven calibration record", stats)
        assert "sample-006" in report
        assert "Bakery oven calibration record" in report
        assert "synthetic training data" in report
