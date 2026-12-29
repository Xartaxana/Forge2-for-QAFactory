# Build report: talk texts, node N1 (t-11665ZSB)

Branch `w/t-11665ZSB`, worktree C:/QAFactory/forge2-wt/t-11665ZSB, not pushed. Commits: df3bc8fc0 (code), 08ab18eae (test fix, same subject by my slip), fb47f543c (three test rows).

## dispatch check

1. Claims: holds -- `convert` writes no form line; `orphans` kept a grown foreign text's old date (red before); memory.py and spend_share.py ship, the new files do not (build below); the counts' tests use local bare repositories.
2. Silent or conflicting, each settled by the simplest reading:
   - Two cloud transcripts with messages: which uuid `cloud/<id>` names is not said. Direction of error: texts go, no `cloud/` file, the line says so. Question: `CLAUDE_CODE_SESSION_ID` could pick it (set on this machine; not verified on a cloud host).
   - The sentence "send removes text/<id>.txt when cloud/<id> names its uuid" stands under `missing` and `take`: left to N2, NOT built.
   - The reused clone's refusals print the address, against send step 8 and edge 21: address and path are replaced by "the repository".
   - `--dry` with no setting file: the "not switched on" line.
   - "sent: N" counts this machine's own texts written; "masked" counts them and the branch's texts the mask changed.
3. Outside owns: none.
4. Mechanism paths: the dispatch named talk_share.py and mechanisms.json. The diff also touches memory.py, spend_share.py, project.json, PAGES.md, session-handoff/SKILL.md (all in df3bc8fc0).

## Items

- DONE shipped changes: `Clone.ref`, `Clone.folder`, `Clone.check_held`; `take` returns whether the branch stands. `orphans` reads a changed `text:` entry again.
- DONE `talk_share.py`: `send`, `send --dry`, `find`, the mask.
- DONE project rows: project_files, mechanisms.json, PAGES (two entries and two test-table lines for `mask` and `beats`; TESTING.md gives that line to the Lead, so check them), the skill's line.
- NOT DONE `missing`, `take` (N2).

Size: talk_share.py has 325 non-blank, non-comment lines against "about 300"; not split. Branch: test lines 279, code lines in forge/tools 406.

New config key: `talks` in `~/.forge/spend/setting.json`, default absent (off); `true` lets a computer send. New variable read: `CLAUDE_CODE_REMOTE_SESSION_ID`.

## Verification

Scratch HOME and USERPROFILE.
- test_talk_share.py: `38 passed in 26.95s` (after the last edit).
- test_memory.py: `47 passed`; test_spend_share.py: `50 passed` (on df3bc8fc0; no code changed since). The counts' tests are not edited.
- Red before: `test_a_foreign_text_that_grew` on the old memory.py `1 failed`; the file restored by byte copy (`cmp`).
- `ci.py --local --head HEAD` on fb47f543c: exit 0. `crap` not judged here (coverage not importable).
- Release build at df3bc8fc0: 191 files; `*talk_share*` 0 hits; control `*spend_share*` 2 hits.

Complexity (`crap_ratchet.py --local --list`, limit 20): talk_share: Talks.send 15, places 14, send 11, cloud_texts 9, find 9, replaced 8, fetch 6, take_back 6, the rest 5 or less; memory.orphans 12; Clone.send 7, check_held 4, take 3, __init__ 1.

Tests not written: a branch text that is not UTF-8; the mask not settling in 10 passes; `sk-`, `AIza` and named values at the exact limit are covered only as limit minus one and at or above it.

Unproven: no real cloud host, repository or archive was touched; the form of the cloud session id there; `gh` and the proxy for `find`; the mask's speed over the real texts (the plan review's 2.0 s was the table rows alone, `send` runs the mask over every text twice or more); the mask rows were never seen red against a broken mask.

similar: `grep -rniE "def (mask|scrub|redact|masked)|memory\.orphans|def take_back" forge/tools forge/hooks measure/tools` -> chat_gateway.scrub, arm.mask_* (positive control: talk_share.mask); each: differs: one line or given keys, not a whole text by the table. The clone, rounds, lock, private test, `convert`, `head_of`, `live_sources`, `blocks_in`: reused.

friction: n/a -- no tool a role calls changed its calls or refusals.

Read beyond given: spend_counts.py's test helpers (test_spend.py, test_spend_counts.py), session_start.py::cloud_text, journal.py (lock, git_rc), dispatch.py::mechanism_paths, factory/data/secret-patterns.yaml.

No process left running by me that I know of; every background command ended.
