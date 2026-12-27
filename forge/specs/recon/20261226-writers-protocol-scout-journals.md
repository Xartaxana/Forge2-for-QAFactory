# Scout t-11116NVY: parallel-writer defects the journals record (final message, verbatim)

Saved by the coordinator of session 024e3060 (forge/COORDINATOR.md, Acceptance: a scout's final message is kept verbatim). Record L-677NVY. The measurement file that uses it: `measure/runs/20261226-writers-protocol/README.md`.

DIGEST (t-11116NVY, parallel-writers question; read-only, nothing written, no journal.py run)
Result: 13 clear cases. By class: id-collision 7, lock 4, clone-vs-worktree 1, lost-write 1, double-take 0, merge-loss 0. Total 13. Three borderline rows are listed apart and not counted.
Id-collision: t-9284..t-9289 and t-9298 were each issued in two journals. First issue: 4a36c8e4 (t-9284..9289, 2026-12-03 17:01-17:53Z) and 01a23d20 (t-9298, 2026-12-03 19:21Z). Reissue: 339087cb (2026-12-08 00:31-00:47Z). Notes in 339087cb say "other clones" (t-9289 launch refused; t-9298 accept snag "L-id collision across clones"). The journals do not state clone or worktree for 4a36c8e4 or 01a23d20. The journal-open collision lines match these seven ids.
Lock: a dead-pid journal lock gives "record busy" (b7dfdfe3, t-10267PGG); "index.lock after a killed status" (1bb43bad, t-10922EVD); CI red from a maintenance.lock in a copied .git (342d3ce6, t-11066XHI); a CI "lock failure" with no detail (81c55668, t-10799IMT).
Clone-vs-worktree: main checkout 17 behind with uncommitted drafts, ask_owner (0e4776ae, 2026-11-30). Lost-write: hook side record lost from a linked worktree, journal.py refused (0e4776ae, t-2135, 2026-12-01).
Russian patterns: 0 hits each, both cases. Cyrillic control: 6 hits. "journal busy" literal: not present (busy: 7 hits, none literal). hook_failed: 0. defect_found 89, refuse 438 (302 are foreign_write guard refusals, not cases).
Scout verdict for the Lead's decision: 13 clear cases as above; no accept or reject written.

CASE TABLE (lines are journal line numbers; stem = file name without .jsonl)
| stem | task | event (lines) | ts | note fragment | class |
| 339087cb-547c-5ccd-9b78-35a53332a327 | t-9284 | prepare/dispatch/return/reject/accept (2,9,12,25,27,30,33,40,46); first issue 4a36c8e4 lines 346-347 | 2026-12-08T00:38:32Z (return l.12) | "builder hand-back: commit 366585a on w/t-9284, DoD green; merged into w/merge-1208" | id-collision |
| 339087cb | t-9285 | lines 3,8,13,26,28,29,34,41-45; first 4a36c8e4 lines 352-353,356 | 00:38:32Z (l.13) | "builder hand-back: commit 648ae64 on w/t-9285, DoD green" | id-collision |
| 339087cb | t-9286 | lines 4,6,14,23; first 4a36c8e4 lines 354-355 | 00:38:32Z (l.14) | "builder hand-back: commit 1973de7 on w/t-9286, DoD green" | id-collision |
| 339087cb | t-9287 | lines 5,7,15,24; first 4a36c8e4 lines 361-362,372 | 00:38:32Z (l.15) | "builder hand-back: commit 610a04a on w/t-9287, DoD green" | id-collision |
| 339087cb | t-9288 | lines 10,11,21,22; first 4a36c8e4 lines 368-369,373 | 00:45:38Z (l.21) | "critic verdict forge/specs/reviews/bugs-1208-review.md on w/merge-1208" | id-collision |
| 339087cb | t-9289 | lines 16,17 (reject); first 4a36c8e4 lines 374-376 | 00:39:40Z (l.17) | "failure_class: tooling; launch failed: ids up to t-9297 are already used by other clones" | id-collision (refused at launch) |
| 339087cb | t-9298 | lines 18,19,31,32; first 01a23d20 lines 27-28 | 00:47:44Z (l.32) | "dropped: L-id collision across clones (snag) -- another clone's unpushed records are readable nowhere locally" | id-collision |
| b7dfdfe3-b108-5178-ba39-b0463a85689d | t-10267PGG | accept (36), architect | 2026-12-14T23:38:43Z | "finding F6 measured on the built binary, a dead-pid journal lock gives record busy, retry after 10 s" | lock |
| 1bb43bad-8068-5ca6-9582-e225f6067625 | t-10922EVD | return (57), lead | 2026-12-24T01:16:00Z | "critic: blocker F1 (index.lock after a killed status), F2 F3" | lock |
| 342d3ce6-a603-5d41-8d0e-4e87348992fa | t-11066XHI | reject (20), architect | 2026-12-25T07:13:01Z | "CI run 51744802536 ... red by the same cause as T1 (a copy of .git met maintenance.lock" | lock |
| 81c55668-0237-411b-9e9b-5195a1a93867 | t-10799IMT | accept (341), lead | 2026-12-22T04:05:55Z | "CI's two go-crap lines and the lock failure read in run 50966638006" | lock (no detail; counted) |
| 0e4776ae-4a66-4981-9aad-e6105568537c | t-2135 | defect_found (226), lead | 2026-12-01T04:08:48Z | "_io.journal passes the hook's own tree as --root; from a linked worktree ... the hook's side record is lost" | lost-write |
| 0e4776ae | (task empty) | ask_owner (8), lead | 2026-11-30T21:18:00Z | "main-checkout-sync: the main checkout is 17 behind with uncommitted drafts of 27-28.11" | clone-vs-worktree |

BORDERLINE, NOT COUNTED
- 26fa1600-13ca-5175-a88e-96244a352b2c, t-10996AQF, reject (49), architect, 2026-12-25T00:58:32Z: "the dispatch was silent on a lagging local main ... a failed overwrite" (clone-vs-worktree?).
- 26fa1600, t-10993AQF, reject (104), architect, 2026-12-25T01:21:08Z: "a stale origin/main makes the false finding read as real" (clone-vs-worktree?).
- 81af7cf6-fd14-5e88-9c90-7ea94a74581d, t-10650LOQ, defect_found (1712), lead, 2026-12-19T23:47:16Z: "the accept-time secret scan falls back to origin/main when a rebased branch lost its cut point".
Names the rule or a risk only: 01a21dac-01ca-7c21-9c11-60d846214861 line 3 ("takeover can lose its journal line"; ts not captured).

TRAIL
Read: forge/COORDINATOR.md offset 84 limit 3; measure/runs/20261226-writers-protocol/journal-open.txt; Glob logs/journal/** (listing only). Grep "Parallel writers" in forge/COORDINATOR.md: 2 hits (l.84, l.170).
Grep, path logs/journal, glob *.jsonl (jsonl only; snapshots and headers not searched except collision count), output count unless stated, -i where marked. Hits in parentheses:
collision -i: 10 (0e4776ae 3, 339087cb 5, 9866fdd0 2); all-files count incl. snapshots 12 (2 in snapshots/20261208T203803Z.md, not read).
\brace\b -i: 19 (5 files). racing -i: 0 (control: \bevent\b -i count 12018).
lost -i: 45 (11 files). take-over|takeover|take over -i: 25 (6 files). merge driver -i: 1. overwr -i: 5 (4 files). concurren -i: 16 (2 files). \block -i: 32 (11 files). busy -i: 7 (5 files). duplicate -i: 66 (13 files). clobber -i: 0. reverted -i: 4 (1 file). diverg -i: 1 (1 file). stale -i: 81 (18 files).
Controls for the English set: "event": "accept" count 1900 (43 files), same glob.
Russian, no -i, each pattern count 0: гонк, Гонк, коллизи, Коллизи, потер, Потер, перехват, Перехват, драйвер слияни, Драйвер слияни, затёр|затер, Затёр|Затер, одновременн, Одновременн, дубл, Дубл. Control [а-яё]: 6 hits (3 files).
"event": "defect_found" 89 (18 files); "event": "refuse" 438 (37 files); "event": "hook_failed" 0 (control: accept 1900). "event": "refuse", "by": "foreign_write" 302 (34 files).
t-928[4-9]|t-9298 -o (all jsonl) and per-file: 4a36c8e4 "ts...task t-92(8[4-9]|98)...by" 16 lines (346-376); 339087cb 41 lines (2-46 range, t-9289 l.16-17); 01a23d20 2 lines (27-28).
clone|worktree -i -o: 4a36c8e4 and 01a23d20 fragments; neither states the session kind.
index.lock|maintenance.lock|lock failure|lock held|stayed held|record busy|journal busy -i: 5 (4 files).
Read of individual hits (-o with 80-100 char context) for every pattern with hits; the keyword filter on defect_found|refuse lines by non-foreign_write agents gave 7 lines, all reviewed.

Not done: (1) 136 refuse lines other than foreign_write, and the 89 defect_found lines outside the keyword filter, were not read one by one. (2) The 2 collision hits in snapshots/*.md were not read; headers/ and .lock/.gitignore are not journals and were not searched. (3) Prepare-line notes for 339087cb lines 2, 10, 18 were not captured (their ts are). (4) 01a21dac line 3 ts not captured. (5) Not read per the sibling rule: logs/retro, forge/worklist.yaml, forge/owner-words.yaml; forge/tools not read. (6) The kind (clone or worktree) of sessions 4a36c8e4 and 01a23d20 is not stated in the sampled lines; not checked further. (7) Per-pattern "other meaning" counts are estimates from the sampled fragments, not a line-by-line classification of every hit.
