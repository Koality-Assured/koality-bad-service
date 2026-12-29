"""Functional tests for the local pickle result cache."""

from worker import cache


class TestSaveLoadRoundtrip:
    def test_dict_roundtrip(self, tmp_path):
        cache.save(str(tmp_path), "analysis-1", {"word_count": 9, "categories": ["retail"]})
        loaded = cache.load(str(tmp_path), "analysis-1")
        assert loaded == {"word_count": 9, "categories": ["retail"]}

    def test_missing_entry_returns_none(self, tmp_path):
        assert cache.load(str(tmp_path), "nope") is None


class TestResumeOrCompute:
    def test_second_call_reuses_cached_value(self, tmp_path):
        calls = []

        def compute():
            calls.append(1)
            return {"word_count": len(calls)}

        name = "analysis-42"
        first = cache_module_resume(str(tmp_path), name, compute)
        second = cache_module_resume(str(tmp_path), name, compute)
        assert first == second == {"word_count": 1}
        assert len(calls) == 1


def cache_module_resume(cache_dir, name, compute):
    """Resume helper matching the worker flow: load, else compute and save."""
    cached = cache.load(cache_dir, name)
    if cached is not None:
        return cached
    payload = compute()
    cache.save(cache_dir, name, payload)
    return payload
