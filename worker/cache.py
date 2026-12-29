"""Local result cache for the training worker.

Analysis results are cached in the shared cache volume so a repeated claim
for the same review resumes instead of recomputing. Files are written with
pickle because the cache is only ever read back by this same worker.
"""

import pickle
from pathlib import Path


def _path(cache_dir, name):
    return Path(cache_dir) / f"{name}.pkl"


def save(cache_dir, name, payload):
    path = _path(cache_dir, name)
    path.parent.mkdir(parents=True, exist_ok=True)
    with open(path, "wb") as handle:
        pickle.dump(payload, handle)


def load(cache_dir, name):
    """Return the cached payload or None when it is not present."""
    path = _path(cache_dir, name)
    if not path.exists():
        return None
    with open(path, "rb") as handle:
        return pickle.loads(handle.read())
