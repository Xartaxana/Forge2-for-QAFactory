Files: this part is split by cards into 4 files, read in this order: `20261125-forge2-light-factory-spec-part4b.md`, `20261125-forge2-light-factory-spec-part4b-2.md`, `20261125-forge2-light-factory-spec-part4b-3.md`, `20261125-forge2-light-factory-spec-part4b-4.md`.

Amendment part 4b: forge 2 side of the v1.6-v1.8 round. Amends the frame `forge/specs/20261125-forge2-light-factory-spec.md` and parts 2-3b by pointer (`amends:` names the key or text replaced; the Lead applies it). Intent: plan v1.8 3.9-3.12, 1g.9, "Reshila sama" v1.6-v1.8; plan v1.10 and plan question 11; the owner's words W-181, W-183, W-46 and W-185 (19:20), W-179 (20:50), W-457JGZ (21:22) and W-82 (21:38); evidence: `forge/archive/reports/20261125-forge2-ideas-audit.md` section 4 (`audit` below). Paths relative to `C:/QAFactory/forge2-repo/` unless absolute. Until B3, B4, B8, B13 leave (the Forks and Small choices sections of these files are in forge/archive/spec-history): `spec:`, `part2:`, `part2b:`, `part3:`, `part3b:`, `plan:`, `audit:` there = those files by line (`plan:` pinned to 481d9dfb4 unless marked `v1.10:` or 48fc63155).

## 1. Scope, invariants, owners of checks

**Adds:** nine cards B1-B9 (forge side; built and in forge/archive/spec-history: B1-B5, B7-B9; live here: B6); forks F80-F89 (decided), F100. B9 by the owner's word W-82 (plan question 11); no card depends on it. **Not here:** factory stages, gates, person documents, caps of factory stage launches (part 4); the CI setup skill (phase 9).

**Frame invariants touched** (frame section 1): P18 (B4 splits "money not in files" by side; the two-source equality kept whole on both sides; the factory side unchanged); AR-14 one writer per store (B3 `words.py add` writes the registry; B4 `price.py add-rate` writes `measure/rates.yaml`, `arm.py` the run rows, `price.py` compute and print write nothing else; B7 `carriers.json` by the Lead; B9 `retro.py` writes the counts block, the Lead the reasons block); AR-20 a raise is named (B5 cap raises, B1 size); P13 a person's word before an outward act (B8 publication, `measure/` clearance); AR-27/AR-28 unknown never read as zero (B2, B4, B5, B9).

**Checks added or altered** (owner served; class as frame section 3):

| Check | Card | Owner | Class |
|---|---|---|---|
| BOOT.md <= 4096 B | B1 | data | shape |
| each BOOT line: owner word (`W-<n>`, kind word) or plan line (plan id), state and pointer lines exempt | B1 via B3 `words.py check` | data | xref |
| registry shape; citation exists; kind; scope mismatch (owner-named red, Lead-named listed) | B3 | data | shape, xref |
| price present with tariff date, or `unmeasured`; two sources agree or range printed | B4 | data | presence, equality |
| `rates.yaml` rows append-only | B4 (job `rates`) | data | ratchet |
| no money key in factory files and their copies (key-level) | B4 (C4-6, C4-7) | data | presence |
| worker cap warn/cut; `role:`/`caps:` lines in the dispatch | B5 | data | safety (spend) |
| `similar:` and `friction:` hand-back lines | B6 | judgment (critic, Lead) | presence by Lead |
| `session_end` line per session | B7 | judgment (Lead) | presence |
| push only to a named remote; every pushed commit secret-scanned; `measure/` cleared by the owner; `all-green` before merge; `not_built` list shrink-only | B8 | data (clearance: intent, the person) | safety |
| retro counts from the journal; reasons; skipped retro listed | B9 | data (counts); judgment (Lead, read weekly) | presence |

variety: none -- forge-side amendment; no factory axis is held, widened or narrowed (B4 keeps the factory's documents money-free; B8 concerns the forge repository only).

**Order:** B3 before B1 (B1 cites W-ids, B3 holds the line-class rule); B2 after C1-4, C1-5; B1 after B2, C0-4; B4 after C0-4, before C0-5; B5 after C1-5, C1-4; B6, B7 inside C1-1's round; B8 at phase 0 per F87; B9 after C1-4 and C1-7 (the owner's word W-82 given).

## 2. Cards

### B6 Change-loop step: similar places and friction (P12)
- amends: C1-1 (CLAUDE.md builder and critic sections; COORDINATOR acceptance): two rules added; C1-1 K2 rows gain their ids; plan v1.7; audit section 1.5.
- Delivers: CLAUDE.md builder rule: before hand-back, for each new or changed function the builder searches the repo for the same PROBLEM (not the helper's name) and writes `similar: <command> -> <hits>; each: reused | changed too | differs: <why>`, with a positive control of the same shape (hygiene 6); and `friction: <tool a role calls>: before/after <calls, refusals> | not measured: <why> | n/a -- no tool a role calls`. Critic rule: a code review checks both lines against the diff. COORDINATOR acceptance: a hand-back missing either line is returned before review. A found twin (same logic at two sites) -> a `forge/siblings.md` axis row (C1-7: an axis is born from a caught case). Case: P12 and plan catalog "test code: duplicate helpers", cited as W-ids once B3 holds them.
- owns: none of its own -- text inside C1-1's owns (`CLAUDE.md`, `forge/COORDINATOR.md`), written by C1-1's builder, or as C1-1's revision if C1-1 is accepted first.
- keys: K1 both rules present once (C1-1 K2 form); K2 each carries its case (C1-1 K3); K3 within the ceilings (C1-1 K1).
- edges: a text-only change -> `similar: n/a -- no code`; a search with no hits -> valid only beside its positive control (invariant: an empty search never stands as "no similar place"); friction unmeasurable (the role never ran) -> `not measured: <why>`, never omitted; over budget -> merged into an existing rule, the ceiling never raised; the Lead skipping the return before review -> detected by nothing (forge 2 carries no calibration check for it, plan 3.8) -- residual named; the critic's check of the two lines is the one net.
- test: none -- rule text; witness: C1-1's key script extended by the two ids, with a negative control | expected from: P12; plan v1.7.

