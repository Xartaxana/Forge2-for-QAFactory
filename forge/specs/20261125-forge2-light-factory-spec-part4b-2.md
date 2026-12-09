Files: this part is split by cards into 4 files, read in this order: `20261125-forge2-light-factory-spec-part4b.md`, `20261125-forge2-light-factory-spec-part4b-2.md`, `20261125-forge2-light-factory-spec-part4b-3.md`, `20261125-forge2-light-factory-spec-part4b-4.md`. This file's cards B7, B9 and B10 are built and stand in forge/archive/spec-history (fold round 4, H5 ruling); sections 5 and 6 stay.

## 5. Accepted cards whose keys or lines change
- C0-4 run row (`tokens` per model, `harness_cost`, `price`/`from`/`to`, `rate_rows`, `agree`), K2, test row (B4); `stand: none` (B1; its eval withdrawn, W-245); C0-5 Delivers, K3 (B4); C0-1 unchanged.
- C1-1: fp:A6 (B2); edge + K3 W-id and D-id (B3); COORDINATOR registry rule (words and decisions) and the designer/critic kind-and-scope rule (B3); K1 with BOOT (B1); rules B5 (stop duty in `CLAUDE.md` worker duties, cut hand-back in COORDINATOR), B6, B7; B9 `ask_owner` rule (W-82). C1-2 BOOT key (B1). C1-3 exit 3 meaning unchanged; its handling in `ci.py` (local `not judged here`, Actions red) is C1-6 (B8).
- C1-4: the whole closed event list (B2, F12); `dispatch.py` `role:` and `caps:` lines (B5); `--close` (B7); B9 events `refuse`, `ask_owner` and `logs/journal/git-hooks.jsonl` (W-82).
- C1-5: owns, K3 (B2, B5); pre-push range scan, one scanner `secret_scan.py`, run-time fixtures, `measure/` clearance refusal, "no remote" edge, K5 (B8); pre-compaction miss logged as `hook_failed` (B2 list); B9 `refuse` lines (W-82).
- C1-6: rows `words` (B3), `rates` (B4), `secrets` (B8); `state: built | not_built` and the shrink check; `all-green` and its `not built: N` line; exit 3 local vs Actions; edges, K5, K6, K7 (B8).
- C1-7: `forge/calibration.md` row "retro reading" (B9; W-82).
- C2-6, C2-7, C2-8 money lines, K4; C4-6 wording, K3 kept; C4-7 Delivers (per agent), K3 key-level (all B4).
- B7 gains the retro step (B9; W-82).
- Frame: P18 (two sources kept), 2f, F7, F14, layout rows (B3, B9), index (B1, B9), section 4 Order, section 6 row 1 (B8). Part 2: Common, Order, F15, F21. Part 3: Common, the rates gap line.

## 6. Readers of every touched file (rule 7)
No `owns_readers.py` block came with the brief (forge 2 holds one README commit); readers below are from the accepted cards (no shell for a hand grep; the plan critic may re-run the tool once files exist).
- `forge/BOOT.md`: B2 hook (prints), C1-2 size ratchet (counts), `words.py check` (line classes, B3) -- new.
- `forge/owner-words.yaml`: `words.py` (B3, one writer and checker), B1 lines, C1-1 rule cases, designer and critic, C1-5 pre-push when `measure_cleared` names a W-id (B8) -- new; C1-1 changes in its round.
- plan copy under `forge/archive/` (C0-1): `words.py check` reads `###` headings and numbered items for B1's class 2 -- C0-1 unchanged.
- `measure/rates.yaml`: `price.py` (B4, `add-rate` the one writer, `check` the append-only job); `dashboard.py --rates` may be pointed at it for display -- C4-6 unchanged.
- `measure/tools/price.py`: `arm.py collect` (C0-4, changes: per-model tokens, `harness_cost`, calls `compute`), C0-5, C2-6..C2-8, C4-7 result writers (cite its output), `ci-jobs.json` row `rates` -- changes in those cards' lines (section 5).
- run rows of `arm.py`: `score.py` (C0-4), `seeded.py` (C2-6) -- new fields `price`, `harness_cost`, `agree`, `rate_rows`, per-model `tokens` (C0-4, C2-6 change: they read the token total as the sum over models); `compare` fingerprint unchanged (price is no fingerprint field).
- `forge/caps.json`: `budget.py` (B5), `dispatch.py` (C1-4, changes: `caps:` line). `forge/carriers.json`: B2 hook, `snapshot.py --close` (C1-4, changes). `forge/remote.json`: C1-5 pre-push (changes: origin, `measure_cleared`).
- journal event list (C1-4): `journal.py`, `snapshot.py`, B2 hook (open tasks: `accept|reject|return` close), B5 hook (writes), B9 `retro.py` (reads) -- C1-4 changes.
- `logs/journal/*.jsonl`: B2, `snapshot.py`, B9 `retro.py`; `logs/journal/git-hooks.jsonl` written by C1-5's git hooks (B9).
- `logs/retro/`: `retro.py` (B9, writes counts), the Lead (reasons), the weekly reading in `forge/calibration.md` -- new, B9 only.
- `forge/hooks/secret_scan.py` (C1-5 owns): pre-commit, pre-push, `ci-jobs.json` row `secrets` -- C1-5, C1-6 change; reads the one table `factory/data/secret-patterns.yaml` (C4-5 and `rows.py` unchanged).
- `.claude/settings.json` (C1-5, Lead-placed): gains SessionStart (B2) and the budget PreToolUse (B5) -- Lead at placement.
- `ci-jobs.json`: `ci.yml`, `ci.py`, pre-push via `ci.py` -- gains `words` (B3), `rates` (B4), `secrets` (B8) and the `state` field; `all-green` lives in `ci.yml` only (reads the matrix, holds no list).
- `CLAUDE.md` (C1-1): every worker reads it at entry -- gains the B5 stop duty, B6 rules; C1-1 changes in its round.
