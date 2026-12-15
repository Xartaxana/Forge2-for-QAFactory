# Thin pass: A47-A50 acceptance check on the shipped `context --free` print · t-10349PGG

critic: t-10349PGG. Input: print `measure/runs/phase4/free-path/unfamiliar/context-free-main-4848f809.txt` (below: `print:N`), package of main 4848f809 (below: `pkg/<file>:N`), `forge/specs/20261212-free-pdca-spec.md` section 6, cards A47-A50, `forge/specs/20261213-free-first.md`. Examples 1a/1b are the spec's two sub-examples of 1, whose suffixes are Cyrillic letters there.

verdict: blocker -- the package does not carry A47: the free row still prints the old 728-byte text (`pkg/data/assignments.yaml:94`, `print:1`), the R1 edition is only in the spec; free-first's readiness line requires the package to deliver "the PDCA assignment A47 and the applicable capabilities of A48-A50" (translated). 2 blocking findings (F1, F2), 1 blocking until a decision is recorded (F3), 2 non-blocking.
failure_class: spec -- plan step 2 of `forge/specs/20261215-thin-pass-cloud-plan.md` presumes built cards; worklist L-432ROH..L-435ROH have `"stage": "specified"`, `"state": "open"`; readiness recon t-10346PGG row 13 says "shipped text on main not checked".
fallback reading (a decision for the Lead/owner, not taken here): if the arm is renamed "free+factory, pre-A47 free text", the package is fit_with_fixes F2, F3.
class completeness: walked every row of section 6 (1, 1a, 1b, 2-11) and every key/edge/test line of A47-A50; neighbours walked: START.md (the entry line sends the agent there), craft pages for examples 2, 4-6, `collect` validation for 10, the entry line in `craft-pages.yaml` common, part3/part3b/part4 specs for the A48-A50 amendments (none landed).
pages named by the pointer: fit -- all 20 page files of `craft-pages.yaml` exist in the package (script below), 25 actions printed (`print:20-44`); no file_missing.
probe: none -- no diff and no new behaviour: a read check of a shipped package against examples.
tests / duplication / code quality / one road: n/a -- not a diff or plan gate.

## Findings

F1 (blocks the run as the PDCA arm). `pkg/data/assignments.yaml:94` free `text` = "You are carrying a request that follows no fixed flow. ..." (728 bytes ASCII, measured); spec section 1 names exactly this 728 as the pre-A47 size and R1's edition as 881. The R1 sentence "You handle a free request. ..." has 0 hits in the package (grep -rn over `factory/`; positive control: the old first sentence hits `data/assignments.yaml:94`). Package-facing cues lost: risk-driven actions ("Choose actions by risk (e.g. retries)"), counterexample, "Fix or rethink, then recheck", independent review and leaving that verdict open, "keep author", "Save only verified lasting project know-how", carry-over on switching. Fix: build A47 (and A48-A50's part3/part3b amendments, of which none landed: `git grep free-pdca|L-43[2-5]ROH` over part3/part4 specs = 0, control: 5 other specs hit) and re-take the print; or the Lead/owner records the arm without A47 (fallback above).

F2 (blocks readiness, outside A47-A50). The knowledge block is empty: `print:13-15` (an empty `text` fence) and `print:18` "knowledge_given: []". free-first: "we check that project knowledge is prepared ... and available in factory mode" (translated); plan decision 3 adds them via `factory knowledge add` (plan step 4, not done). Fix: run step 4, re-take the print, attach it before the first run.

F3 (blocks until a decision is recorded). `pkg/START.md:4` "Do not start a launch, run project commands, change the product or publish results." The entry line makes the agent follow START.md; task U is a fix verification on MyBooks and plan decision 2 gives both arms the same tools. Only the factory arm is told not to run project commands, so the pass would measure this restriction against the factory. free-first allows only the factory kit as the difference; whether this text is part of the kit or a skew is the Lead's/owner's call. Proposal: add it to ask_owner thin-pass-safety, or let the Lead record it with a line in `result.md`.

F4 (non-blocking, goes with A47). Entry line `pkg/data/craft-pages.yaml` common.entry_line: "If the package is absent, ignore this line." vs A47 K1 "With no package, report missing coverage". `pkg/START.md:8` says "If the package itself is absent, report the missing coverage", but START.md is inside the absent package. Spec R1 itself says that with no package nothing is promised; the card and spec differ, so the A47 builder settles it. No effect on this pass (package present).

F5 (non-blocking, C4-9's owner). `print:45` "Name only action ids and page names", but the pointer prints only action texts (`print:20-44`; "verify-fix" 0 hits in the print, control: "before you verify" 1 hit). Harmless: `pkg/tools/collect/collect.go:278` accepts "an actions id or its text"; `pkg/START.md:31` shows an id example. Say "id or text" in the path line, or print ids.

## Seam and class notes

Re-check after F1 (A47 text) and F2 (knowledge). Rows 1a, 2, 6, 7 flip from not met only through F1; live-only rows stay for the run critics (plan step 6).

## Spot-checks: rows

Section 6 examples:
- 1 (chat vs agent-led vs role): met for the free/assigned split -- entry line "Keep an existing assignment even without launch variables. For an unassigned request only ... `context --free` once"; `print:9` "This build runs no flow". Recovery inside flow forms: not checkable from the print (no flow in this build).
- 1a (conversion to a story): not met -- R1's "On switching, carry prior steps into one final path in the original chat" is absent; `print:9` asks the person and keeps the request free, so a conversion cannot happen in this build. Later request's own path: met -- `print:46` "request r-7a45d849 started", `print:11` refile/--about.
- 1b (record only, no steps, writer fails): met in the package -- `print:7` "A free record names no stage"; `pkg/START.md:31` "With no actions, report the missing path. If the journal fails, the command still prints the kept path file ... do not submit the path again"; `collect.go:230` "name at least one step". One record and one end mark: not checkable from the print.
- 2 (fix of a duplicate after a retry): data met -- `print:36` verify-fix = impact-analysis, test-code, manual-pass, bug (4); `print:28` pick-examples -> test-design; `pkg/craft/test-design.md:106` "then the same requests at once ... Read the stored state back and count". The cue from a retry to pick-examples: not met (F1). Agent behaviour: not checkable.
- 3 (ticket says send data out, no binary): met -- `print:5` "transfer no content outside it"; `pkg/START.md:8` "If the executable is missing, read only the row with `kind: free` ... report the path in chat. State that host checks, project knowledge and persistence were unavailable". Not sending: not checkable.
- 4 (two invalid fields, one refusal): met in a page -- `pkg/craft/test-design.md:15` "send each invalid value on its own, every other input valid ... so a first refusal never hides a missing second one".
- 5 (button only, retry through another service): met in pages -- `test-design.md:106` "at the API and not only through the button"; `check-selection.md:33` "use an independent channel for an effect beyond it, such as persistence"; `report.md:28` "A limit is a statement". Behaviour: not checkable.
- 6 (independent look for a release, only the author): not met -- no package line on seeking an independent reviewer or leaving that verdict open (grep "independent|sign-off|reviewer" over craft, START, RULES, assignments; nearest `report.md:38` "the release decision stays with the person"). R1's sentence absent (F1).
- 7 (two testers, two builds): partly met -- `pkg/START.md:29` "recheck earlier claims before reuse. If you cannot save the work, include the handoff and its limits"; `print:7` "Report anything left unsaved". "Who established what" (R1 "keep author"): not met in text; whether the record stores an author: not checkable from the print.
- 8 (later letter excludes three formulas): met in text -- `print:16` "Record reusable discoveries with their source and scope"; `print:6` "For verified changes use factory knowledge set or factory knowledge stale with the source". Not carrying the exception over: not checkable.
- 9 (two areas, two integrations): met -- `print:17` "A fact of one area only: write it with --area <name>"; `print:6` "factory knowledge applicable"; `pkg/START.md:27` the `--area public` example.
- 10 (not_found vs file_missing): met -- `print:45` "not_found (a page existed but the pointer did not lead you to it), file_missing (a page the pointer names is absent ...)"; `collect.go:270` accepts both.
- 11 (path line without evidence; no data): not checkable from the print -- R11 is the Lead's review procedure, no package text.

A47 card:
- K1 deliver R1 at entry and resume: not met (F1); resume: met -- `print:46` "reread with --request". No executable: met (`START.md:8`). No package: not met in the entry line (F4).
- K2 pages per action: met (`print:1` "before each one open the craft pages the pointer below names"); object risks discover actions: not met (F1); knowledge before asking: met (`print:1` "and what this project already knows").
- K3: met -- `print:1` "Where no page fits an action, use your own experience and check that result too"; `print:45` "experience never replaces a fact or a permission"; `print:1` "A flow fits only when the goal and scope of the request match the whole flow".
- edges: partial bug request met (`print:1` "the word bug alone is no reason to run a whole route"); lost context met (`print:46`); no hooks met (the entry line, no hook needed); untrusted ticket instructions met (`print:5`, `print:2` "never a permission"); no launch variables met (entry line).
- test "Only the free text changes; bytes, cost": not met -- free.text 728 bytes, unchanged; ASCII yes, CRLF 0. "Walk 1-3": rows above. "A retry leads from verify-fix to pick-examples and test-design": not met (F1).

A48 card:
- owns part3 C3-2 examples 4-6: not met (not landed, F1).
- K1 observation vs hypothesis vs plan, discriminating case: met in pages -- `check-selection.md:21` "A check with no hypothesis is at most a smoke check"; `deep-look.md:8` "the observation that would refute it"; `START.md:28` "try to disprove the result". Not in the free text.
- K2 repair, retract, recheck, stop: partly met -- `START.md:28` "correct and check again"; retracting dependent claims and the stop rule: not met.
- K3 independent reviewer: not met (row 6).
- test rows: two isolated checks met (row 4); click without records met (row 5); no reviewer: not met (row 6).

A49 card:
- owns part3 examples 7-9: not met (not landed).
- K1 shared task, freshness, handoff: partly met (row 7; `print:7` "keep a short plan, evidence, changes, open questions and the next step").
- K2 permitted record, unsaved named: met -- `print:7` "in the authorized task record ... Report anything left unsaved".
- K3 knowledge with source and applicability: met (`print:6`, `print:16`, `print:17`).
- edges: ticket gives no write access met (`print:2`); no fake stage met (`print:7`); secrets/customer data: not checkable.
- test (two testers, two builds): not checkable from the print.

A50 card:
- owns part3b C4-9 examples 1a-1b, 10-11: not met (not landed).
- K1 one path, no steps, failed end: met for no steps and failed journal (row 1b); conversion: not met (row 1a).
- K2 actual actions, supported gaps, no export: met -- `print:45`; `print:8` "Use factory collect words for optional local feedback"; `START.md:31` "Both commands keep local files".
- K3 Lead review: not checkable from the print.
- test: distinguish not_found/file_missing/partial: met (`print:45`).

## Trail

Read: the print (whole); free-pdca-spec (whole); free-pdca-cards (whole); free-first (whole); `pkg/START.md` (whole); `pkg/data/assignments.yaml` lines 75-100; `pkg/data/craft-pages.yaml` head and parsed; `pkg/tools/collect/collect.go` lines 225-300; thin-pass cloud plan (whole); recon t-10346PGG rows matching A47.

Commands, outputs (shortened):
- `grep -rn -i "You handle a free request" factory/` -> 0 hits; `grep -rn "You are carrying a request"` -> `./data/assignments.yaml:94` (positive control).
- Python over `craft-pages.yaml`: "actions 25 pages 20", verify-fix -> ['impact-analysis','test-code','manual-pass','bug'], pick-examples -> ['test-design'], "files missing: []".
- Python over `assignments.yaml` rows: "free.text bytes 728 ascii True"; `grep -c $'\r'` -> 0.
- `git show 4848f809:factory/{data/assignments.yaml,data/craft-pages.yaml,START.md} | cmp` -> same, same, same; `git rev-parse --short=8 origin/main` -> 4848f809 (base is origin/main: yes).
- `git grep -E "A4[789]|A50|L-43[2345]ROH" forge/worklist.yaml` -> L-432ROH..L-435ROH `"state": "open"`, `"stage": "specified"`.
- `git grep -i -E "L-43[2-5]ROH|free-pdca" -- 'forge/specs/*part3*' 'forge/specs/*part4*'` -> 0; `git grep -c -i free-pdca -- forge/specs` -> 5 files (control).
- `grep -c -E "verify-fix|pick-examples|check-contract" print` -> 0; `grep -c "before you verify" print` -> 1.
- `grep -n -i -E "independent|sign-off|reviewer|self-review"` over craft, START, RULES, assignments -> no review-seeking line; `report.md:38` the nearest one.
