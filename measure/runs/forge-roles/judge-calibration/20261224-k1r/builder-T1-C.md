`session_start.py` calls `snapshot.carriers()` and does not inspect the carrier-row key directly. Changes to the registry and its reader do not require a hook edit.
