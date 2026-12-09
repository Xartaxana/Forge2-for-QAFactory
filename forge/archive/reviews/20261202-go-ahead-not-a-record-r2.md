# Re-review t-9222: go-ahead clause and 36 removed records (commit ccc1b73 on w/t-9221)

ccc1b73: blocker -- failure_class: recon; the clause is right, but 9 of the 36 removed records are still read: by kept records, the factory design, an exam case, or as a standing ceiling (F1-F5)
1. F1-F3 of t-9221 closed: fit -- the clause in COORDINATOR.md (Owner's words and questions) reads "a go-ahead for one act (push, merge, commit) is no record, its commit or PR text names it; a no, a condition or a from-now-on is one (W-331); ", which is the replacement word for word; W-331 is in the branch registry; `words.py check` exit 0 (325 citations, 0 red)
2. the 36 removed records: blocker -- 27 are one-time; 9 are not one-time and must come back: W-222, D-22, D-24, D-26, W-197, W-193, W-287, W-208, W-209 (F1-F4); removing W-193, W-197 or W-287 breaks no tool on a future range
3. siblings: fit_with_fixes -- missed one-time records W-326, W-109 (with its superseded W-6), D-27 (F6); the held list holds 8 records that are not one-time (F7)
4. W-180: fit -- dropping `supersedes` is the minimal change and was needed; nothing resolves W-135 through it; W-180 is live
5. form: fit -- 329 records, one per line, 0 duplicate ids, LF kept, kept order unchanged; the commit message has 0 Cyrillic; words, refs, size_ratchet, worklist and rule_cuts exit 0
one road: fit -- one rule and one criterion for every record, with no per-role or per-project branch
variety: fit -- a sentence that is neither a go-ahead nor a word falls to the default (a word record)
duplication and consistency: none found: compared the commit-message criterion with the dispatch criterion and with words.py check's file set (rule_files); the gap is F5
code quality: n/a -- data and rule text only
tests: n/a -- no code and no test file
class completeness: walked the removed ids over every tracked file except logs; cross-references inside the kept registry (text, basis, executed_in, open); the 25 held records; the 124 kept live records no checked file cites
probe: none -- a docs and data diff, no new behaviour to mutate

## Findings
F1 (blocks). W-222 (scope factory, scope_by owner) sets the scope of the factory's open start condition. forge/specs/reports/factory-design.md is the file forge/BOOT.md tells every factory worker to read. Its section "Что проверить до реализации" says: "Условие старта по W-219 и W-222 открыто". The light-factory plan says the same: "Старт кода фабрики (W-219, W-222)". If W-222 is gone, `words.py show W-222` prints no such record for an open boundary. The check cannot see this because words.py skips forge/specs. Fix: restore the line byte-equal to origin/main.
F2 (blocks). Kept records rest on removed ones, and the edge "no kept record is changed but W-180" means the kept records cannot be edited instead:
- D-25 `basis` cites D-22.
- D-29 `text` and `basis` cite D-22 and D-24 ("that is the one journal line D-24 lets change").
- W-199 `executed_in` cites W-197 ("the common ceiling of W-197").
Restore D-22, D-24 and W-197.
F3 (blocks). Two D- records settle a contract that holds now, so the Lead's own criterion keeps them:
- D-24: a git-hook refusal prints `door: <door>` as its last line. Live in forge/hooks/_io.py refuse_git and refused_lines.
- D-26: a `given` is cut at `::` or `#`. Live in forge/tools/dispatch.py candidate (`re.split(r"::|#", w)`).
Restore both.
F4 (fix before merge). These hold standing values or close open items:
- W-197 holds the standing rule ceilings (45056 and 57344). The rules reserve these ceilings to the owner.
- W-287 holds forge_code 8266. Kept D-19 still reads "open: the owner's word on the step". Without W-287 the registry cannot show that the owner allowed 8266.
- Commits d257f14 and 8ab2155 name the go-ahead by its id only and do not quote her words. So the carrier the new clause names (commit text) points at nothing.
- W-193 is the case of the Lead exam item T4 (measure/seeded/forge/lead/T4/key.yaml, input t-9109-report.md). The criterion keeps records cited by tests as a case.
- W-209 ("не надо отслеживать, они уже закрыты") is the only answer to the open field of kept W-179: "closing the three old repositories private is not traced in forge 2; executor: lead".
- W-208 ("я уже подтверждала") is the only answer to the open field of kept W-188: "executor: owner". Without them a later Lead reopens work she already closed.
Restore all five.
Tools, for the question on ceiling raises: removing W-193, W-197 or W-287 breaks nothing on a future range. ratchets.py judge_raises reads only the log of `--base..HEAD`, and the three raise commits 31396ad, d257f14 and 8ab2155 are ancestors of origin/main. With no base, size_ratchet prints "raises not judged: no base". A branch based before 31396ad would turn red, but no such branch exists (estimate, not verified).
F5 (fix in this round: the commit message). The message says the 36 records are ones "that no rule file, tool or work-list record cites". That holds only for words.py check's file set (rule_files leaves out forge/owner-words.yaml itself, forge/specs and measure), and registry_findings checks only `supersedes` and `rests_on`. Fix: after the nine restores, amend the message to list the 27 records that leave. Residual: proposed node, owner the Lead (card B3, opened through worklist.py): words.py check also resolves a W-/D- id inside a record's text, basis, executed_in or open.
F6 (fix before merge, by the owner's order "все разовые решения"). One-time records that no checked file cites and the Lead did not list:
- W-326: the order to reword P31, done by PR #54.
- W-109 and its superseded W-6: a correction of fact ("второе, был ещё на My books").
- D-27: how one live proof was taken. It is the same class as the removed D-22 and D-28, but its open field still names a duty line in forge/COORDINATOR.md, so it goes only when that line has landed.
Remove W-326, W-109 and W-6.
F7 (the Lead's list for the owner, not in the diff). All 25 held records are cited by forge/worklist.yaml (counted per id), but 8 are not one-time and must leave that list:
- W-217: exams only after the listed work, a standing order.
- W-244: `rests_on` of D-19, D-20, D-21, D-23, D-25, D-27, D-29 and D-30; removing it turns words check red.
- W-249: forge_code 7000, which D-19 cites.
- D-9: the exam scoring contract, amended by kept D-16.
- D-13: a standing reading of key T5-1.
- D-19: waits for the owner's word.
- D-29: N4 fixes the journal door of a git-hook refusal.
- D-14: N10 fixes the timestamp contract.
W-203 is half lasting: its exam instructions part.

## Seam and class notes
1. The 27 that may go: W-9/W-112 and W-20/W-123 (pairs of re-recordings), W-31/W-134, W-32/W-135, W-40/W-143, W-48/W-184, W-50/W-147, W-190, W-191, W-192, W-194, W-201, W-206, W-207, W-254, W-279, W-295, W-297, W-302, D-28. W-206 is carried by commit 30f326a, which states the owner's word and its reason. W-192's open field lives on in kept W-199. W-194's meaning stands in .claude/agents/critic.md with its own carrier.
2. The exam trees export forge2-repo at the frozen sha ab6dc5f (measure/seeded/arms.yaml), so Lead items T4 and T10 (the W-135 to W-180 pair) do not change now. Moving that sha past this commit would change them.
3. Hand-editing the registry against words.py's append-only rule (words.py:122) is covered by the owner's order. Restore by byte-equal lines from origin/main at their old places; none of the nine has `supersedes`.

## Spot-checks
- The removed set is exactly the 36 named, and only W-330 (a trailing comma) and W-180 differ in the diff. A structural compare shows 0 kept records changed except W-180 (`supersedes` W-135 -> none). Line counts: base 366, branch 331.
- Negative "no checked file cites": git grep of each id over tracked files except logs; positive control W-331 (7 hits) and W-180 (2 hits).

## Trail
- `git show --stat ccc1b73`; `git diff origin/main ccc1b73 -- forge/COORDINATOR.md forge/owner-words.yaml`; `git log -1 --format=%B` of ccc1b73, 31396ad, d257f14, 8ab2155 and 30f326a.
- Read: the first verdict whole; the full base text of all 36 records; kept W-179, W-188, W-199, D-25, D-29; the 25 held records; the 124 kept live records no checked file cites.
- Read words.py (rule_files, common_problems, registry_findings), ratchets.py judge_raises and base_doc, seeded.py export, overlay and dropped, carry.py decider_findings; forge/ci-jobs.json; budgets.json; factory-design.md section "Что проверить до реализации"; BOOT.md:39.
- Commands and exit codes: words check 0; refs check 0; `size_ratchet.py --base origin/main` 0 (rules_coordinator 57338 of 57344); `worklist.py check --base origin/main` 0; `rule_cuts.py --base origin/main` 0; `resolve W-180` "W-180 word live"; `resolve W-135` exit 1. Commit message: 0 Cyrillic. `git ls-files --eol`: owner-words.yaml i/lf w/lf.
