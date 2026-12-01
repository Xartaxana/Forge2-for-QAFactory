# t-2125 -- critic: fix round 1 on card B21 (b0094a4 builder F2, F3, S1; 9fd461c Lead F1; base 21a9807, origin/main 750ed8f3)

fix round on card B21: blocker -- F2, F3, S1 closed and no rule lost; F1 closed by K5's letter (line 87 cites live W-247, kind word, carrier PROJECT.md, FH-6049 named), but W-247's words are an excerpt that cuts line 7's readers clause, so the card's "owner's words verbatim" is not met (F4); one non-blocking dangling clause in scout.md (F5)
failure_class: capability (the record was written as an excerpt with ` ... ` cuts although the size cap left room for the whole item)
F1 (K5, line 7 case): blocker -- COORDINATOR.md:87 case now reads `W-84; plan 26.11.2026 about 02:24 item 3; W-247, her words of 13.11 and 16.11.2026 as the old forge recorded them, FH-6049's refusing code not carried; ...`; `words.py resolve W-247` -> `W-247 word live`; date 2026-11-16, carrier PROJECT.md section «Командная работа (кучки и пачки)» item 12 (heading `## Командная работа (кучки и пачки)` read); the "await their record" clause is gone; the record's words omit «дизайнеры, критики и скауты в счёт не идут и слота не ждут» (F4)
F2 (line 1, FH-3083 in two homes): fit -- CLAUDE.md:23 holds the rule once with the full case text (B5, the four miscalled-tool forms, FH-3083); fr:A4 and fp:A10 moved into CLAUDE.md's rows line (fp:A10 is the forge-process item 10 "an empty search is no proof of absence without a positive control", the same rule); scout.md:8 keeps only its scout-only clauses (control attached to the trail, narrowing filter as a scope boundary) and points at CLAUDE.md Worker duties; scout.md's rows line removed with nothing left in it
F3 (line 4b, designer half): fit -- critic.md:8 names the critic only; designer.md:34 gains `(case: FH-3021, a reviewer edited product files)`; no bullet names the other role's handoff rule (key run below)
S1 (cited-record rule in two files): fit -- critic.md (old :41) and designer.md (old :8) bullets cut, one bullet at CLAUDE.md:24 with the critic's wording ("never the owner's word") and the case; every reader of both old homes reads CLAUDE.md; now also binds builder and scout (seam note)
K1 eleven lines present once with case: fit -- 12 of 12 single-home parts green; line 4b re-keyed after F3 as one bullet per role file, critic.md:8 and designer.md:34, each with FH-3021 and `(case:`
K2 sizes within ceilings: fit -- rules_worker 41909 B of 45056 (was 42311); rules_coordinator 53959 B of 57344 (was 53893); same measure as the first review (wc -c of the checked-out files, budgets.json paths)
K3 no line duplicates a carried rule: fit -- line 1 once (CLAUDE.md:23), S1 once (CLAUDE.md:24), no bullet names the other role's rule, fr:B3 in one rows line (critic.md:46)
K4 five records held: fit -- the fix diff touches no forge/worklist.yaml (git diff --stat 21a9807..9fd461c: six files, none of them the work list)
K5 tempo line cites a live W of kind word: fit by the key's letter -- cited ['W-84', 'W-247'], tempo-shaped ['W-247']; the card's tempo paragraph's "words verbatim" fails (F4, judged under F1)
one road: fit -- rule text and registry records only; no language, project or case reaches a shared mechanism
VARIETY: fit -- an unknown is not read as present: the key run reports the cut readers clause red, nothing defaults
DUPLICATION AND CONSISTENCY: fit -- no new duplicate: greps of `positive control`, `kind and scope|cited record`, `FH-3021`, `FH-3083`, `FH-6049|W-247` over CLAUDE.md, COORDINATOR.md, BOOT.md, .claude/agents/*.md give one home each; critic.md:25 and builder.md:41 apply the control to their own duty (the critic's own search, the builder's readers search) and do not restate the rule; positive control of the same grep: CLAUDE.md:23 hit
CODE QUALITY: none found: no code in the diff; the key script is a scratch witness
Tests: none owed -- `test: none: rule text` on the dispatch; witness is the key run with its negative control (below) and `rule_cuts.py --base origin/main`
lost rule: none -- rule_cuts.py exit 0, `cuts: 0 fragments, 0 ids gone, 0 covered`; every cut fragment walked by hand to its new home (Seam notes)
class completeness: axis "one rule, two role files" walked again over CLAUDE.md, COORDINATOR.md, BOOT.md and all five .claude/agents/*.md (the twin shapes of the key run plus the five greps above); the record axis walked over all 251 owner-words records for ` ... ` cuts: W-247 is the only one (F4); neighbours of the scout bullet (F5) read
probe: none -- a review of rule text and records, no new behaviour; the key run on byte copies carries a seeded negative control instead

## Findings

F4 (blocks; F1, card B21 tempo paragraph). forge/owner-words.yaml record W-247 `words` is `цель держать 6 пишущих билдеров (если не сказано в этой сессии иного) и не меньше, если есть параллельная работа ... Можно запустить 7, ... ограничение владельца ... лимиты откатываются в понедельник вечером` -- three ` ... ` cuts. The carrier (C:/QAFactory/forge-repo/PROJECT.md, «Командная работа (кучки и пачки)», item 12, read whole) holds between the first and second fragment «(цель сессии + П1 из бэклога); дизайнеры, критики и скауты в счёт не идут и слота не ждут». The card's road: "the Lead runs `words.py add` with the owner's words verbatim" (part9 B21, THE TEMPO RECORD); words.py's own docstring: "the critic compares `words` with the text at `carrier`". Input -> wrong output: a reader checking line 87's "designers, critics and scouts are not counted and never wait for a slot" against its cited records finds it in neither W-247 nor W-84, so the clause reads as the Lead's addition. The cut was not forced: WORDS_MAX is 8192 B (words.py), W-247's words are 760 B and the whole item from «цель держать 6» to «в понедельник вечером» is 1183 B (python, whitespace collapsed). The record's `open` field also still says "still cites W-84 ... cite W-247 there", stale since 9fd461c. Fix (proposed; the Lead's road and decision): one `words.py add` of the next free id with `supersedes: "W-247"`, `words` = item 12 as written, from «цель держать 6» to «лимиты откатываются в понедельник вечером» (the `budget-skip:` door and the 16.11 signature are her text too), the same kind, date, carrier and asked, `executed_in: ["t-2125"]`, `open` naming nothing left; then COORDINATOR.md:87 cites that id in place of W-247. Records are append-only (words.py refuses a changed id), so supersede is the only road; `words.py check` stays green because line 87 then cites the live id.

F5 (does not block; fix in this round). .claude/agents/scout.md:8 ends "...is listed in the trail as a scope boundary; a scout's above all." The clause was "Every role's claim, a scout's above all"; the fix cut "Every role's claim" and left "a scout's" with no noun, so the sentence no longer says what it should. Fix: drop "; a scout's above all" (the file is the scout's own), or write "a scout's negative claim above all".

## Seam and class notes
- Cut fragments and where they went: critic.md:8 "or designer" -> designer.md:34 (own rule, case added); critic.md (old :41) and designer.md (old :8) -> CLAUDE.md:24, one text; scout.md:8 rule, shape (same tool, syntax, filters, case-insensitive) and case text -> CLAUDE.md:23; "Every role's claim" -> "of ANY role" at CLAUDE.md:23; `rows: fr:A4, fp:A10` -> CLAUDE.md's rows line. rule_cuts pairs "the designer does the same" with COORDINATOR Delegation (0.71); the real home is CLAUDE.md:24, which binds every worker.
- S1 now binds builder and scout too; any worker who cites a rule can misread its scope, so judged fit; keeping the wider reach is the Lead's call.
- 9fd461c also carries W-245 and W-246, copied with W-247 from the main checkout. The main checkout's uncommitted forge/owner-words.yaml has the same sha256 as this branch's (120b6dd0...), so whichever lands first, the other merges as an identical change. F4's superseding add must go through that same single writer, with one copy afterwards.
- CRLF hygiene: the committed blobs at 9fd461c are LF in all six files, the same as the base blobs; nothing mixed.
- No CI run on w/t-2125 (not pushed, by dispatch); ratchets not read here.

## Spot-checks
- W-247 live: `words.py resolve W-247` -> `W-247 word live`; W-84 -> `W-84 word live`.
- Cut clause absent from W-247: python substring test over the record for «дизайнеры, критики и скауты», «в счёт не», «слота не ждут» -> False x3; positive control in the same run: «цель держать 6», «не ценой ущерба», «на одну сессию» -> True x3; the same two strings over PROJECT.md (whitespace collapsed) -> True, True.
- Only record with cuts: python over 251 records for `' ... ' in words` -> ['W-247'] (the hit is its own positive control).
- fp:A10 meaning: forge-process recon item 10 "An empty search is no proof of absence without a positive control..." (the same rule as fr:A4, forge-rules recon row A4).
- Live files untouched: sha256 of the eight rule and record files equal before and after the key runs (8 OK); `git status --porcelain` empty before the verdict.

## Key-presence run (K1/K3/K5) on byte copies
Script: scratchpad b21keys3.py (the first review's b21keys.py plus: S1 twin `cited record's kind and scope`; a key that no bullet names the other role's rule; line 4b judged per role file after F3; K5b: the cited tempo record's words carry line 7's readers clause, plus FH-6049 in the case). Control run on an unmutated copy (exit 1, 1 red; K1 lines 1a..11 all `ok -- primary hits 1, full with case 1`):
```
K3 line 1a rule text once: ok -- 1 bullets (CLAUDE.md:23)
K3 line S1 rule text once: ok -- 1 bullets (CLAUDE.md:24)
K3 line 4b/S1 no bullet names the other role's rule: ok -- 0 bullets ()
K1 line 4b .claude/agents/critic.md: ok -- [('.claude/agents/critic.md', 8)]
K1 line 4b .claude/agents/designer.md: ok -- [('.claude/agents/designer.md', 34)]
K3 fr:B3 in one rows line: ok -- [('.claude/agents/critic.md', 46)]
K5 line 7 cites the tempo record: ok -- cited ['W-84', 'W-247'], tempo-shaped ['W-247']; any record with carrier PROJECT.md: ['W-247']
K5b tempo record words carry the readers clause of line 7: RED -- [False, False]; FH-6049 in line 7 case: True
exit 1 (1 red)
```
Negative control (second copy, four seeds each `seeded 1`: the old cited-record bullet put back in designer.md, "empty output of a miscalled tool proves nothing" put back in scout.md:8, "W-247, " cut from line 87, "A critic or designer writes" put back in critic.md:8), exit 1, 5 red; the four seeded keys flip:
```
K3 line 1a rule text once: RED -- 2 bullets (CLAUDE.md:23, .claude/agents/scout.md:8)
K3 line S1 rule text once: RED -- 2 bullets (CLAUDE.md:24, .claude/agents/designer.md:8)
K3 line 4b/S1 no bullet names the other role's rule: RED -- 2 bullets (.claude/agents/critic.md:8, .claude/agents/designer.md:8)
K5 line 7 cites the tempo record: RED -- cited ['W-84'], tempo-shaped []; any record with carrier PROJECT.md: ['W-247']
K5b tempo record words carry the readers clause of line 7: RED -- [False, False]; FH-6049 in line 7 case: True
exit 1 (5 red)
```
(A first seed run matched nothing in the CRLF designer copy and was discarded; the rerun prints a count per seed.)

## Trail
- Read: d-2125c dispatch; my first review t-2125-b21-acceptance.md; `git diff 21a9807..9fd461c` whole; part9 B21 (table line 7, tempo paragraph, keys, edges); forge/budgets.json rules rows; COORDINATOR.md Owner's words section; words.py docstring, WORDS_MAX, FIELDS, supersede code; PROJECT.md (old forge) item 12 whole and its section heading; forge-rules recon row A4; forge-process recon item 10.
- Commands: `git status --porcelain` -> empty; `git log --oneline -5` -> 9fd461c, b0094a4, 21a9807 on 750ed8f; `python -B forge/tools/refs.py check` -> `refs: green`, exit 0; `python -B forge/tools/words.py check` -> `87 citations`, `9 principle citations`, exit 0; `python -B forge/tools/rule_cuts.py --base origin/main` -> exit 0, six `paired:` lines, two `not read: new gist names no new text` lines and one `unused:` line on the commit's `rule-reworded:` lines, `cuts: 0 fragments, 0 ids gone, 0 covered`; `wc -c CLAUDE.md forge/COORDINATOR.md .claude/agents/*.md forge/BOOT.md` -> 7627, 49988, 336, 7211, 17252, 7467, 2016, 3971; sha256 owner-words.yaml worktree = main checkout = 120b6dd0...; blob line-ending counts via `git show 9fd461c:<f>` -> 0 CR in all six.
