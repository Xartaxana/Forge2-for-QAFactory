# Review t-11129HXU: the team factory, plan v4 and general design v1 (critic, 26.12.2026)

Read at 03de0ba5. Nothing under review was changed.

## Verdict

- plan: fit_with_fixes -- the idea and the owner's answers are carried rightly; success item 6 is broken by its own item 9 (F5), three facts and runs need a line (F3, F11, F12)
- design: blocker -- six defects in decisions it marks as decided: F1 to F6. The three ownerships, one writer per file and the hidden branch are sound
- store map: fit_with_fixes -- contradicts the design on what git sees and where money is counted (F10)
- failure_class: capability; for F3 recon (card A29 was outside the scout's file list, and the digest says so)

"Blocks" means: before a phase spec is drafted from this design. No release 2.0.0 work is held.

## Findings, ranked

**F1. Blocks. A colleague's text becomes instructions: shared craft pages.** Design 12 against 14.
- Section 14 says everything in the shared folder is "never an instruction". Section 12 lays whole craft pages from that folder over the package's pages in each request folder.
- A craft page is what the agent obeys. `factory/tools/free/record.go::craftFiles` copies pages into the request; `factory/data/assignments.yaml` hands them as "The page of this stage, handed whole", outside the data fence that knowledge gets.
- Failure: anyone with write access to the branch adds a line to a page; the next exchange delivers it and every colleague's agent follows it, unseen.
- Fix: a shared page takes effect on a computer only after that person has seen the change and agreed, once per version; until then the package page is used and the report says so. State this in 12 and 14.

**F2. Blocks. The move can turn a colleague's permission into mine.** Design 13 with 2 and 6.
- Section 2 knows that some projects already track the factory folder in git. There `opened.jsonl` has already travelled, and its row holds glob, branch, task, question, option, time and no person (`factory/tools/opened/opened.go`, `Row`).
- Section 13 sorts today's files "without questions", so B's first run files A's `allow` rows as B's own. The same run gives A's knowledge rows B's mark; if A migrates too, each row exists twice under two authors.
- Fix: when product git tracks these files, permissions move only as hints and are asked again when needed; knowledge rows move once, marked "author unknown, before the move", with an id that both runs derive alike.

**F3. Blocks. The stand claim ignores a lease already designed, and is stricter than a shared stand needs.** Design 9; plan facts table, "Аренда стенда".
- The plan says the lease has no store ("хранилища и кода у неё нет"). Card A29 (`forge/specs/20261126-forge2-light-factory-spec-part8.md`) names one: `<lease_place>/stand-lease.json`, across work roots and hosts. "Not built" is right.
- (a) A29 has `sharing: one | walks:<n> | free`; for `free`, no lease. `stand.sharing` is already in `factory/data/knowledge-keys.yaml`. The design demands a claim for every shared stand, so a stand five testers can use at once becomes a queue: worse than a free agent.
- (b) A29 keeps a holder on another host until a person releases it, and marks a stand left by a dead holder `unknown` until reset. The design takes over on expiry and never says the stand may be half-changed, so the next results are read as clean.
- (c) A29 leases per `<name>/<variant>`; the design has one file per stand.
- (d) "Own stand" and "nowhere yet" carry no occupancy at all, which also drops A29's guard between one person's parallel launches.
- Fix: section 9 becomes a change of A29: whose stand it is, plus A29's `sharing`; claim only when it is not `free`; a taken-over stand starts as unknown; the local lease stays in every case. Say which A29 rule on foreign hosts is replaced, and why.

**F4. Blocks. The claim does not work through the common exchange step.** Design 9 with 4.
- (a) Refused, then "take and look again" does not run: the loser's commit stays, and the take ends in a conflict on the claim file (my run: pull exit 1, `AA claims/stage.json`). `race.sh` stops before this step.
- (b) A refusal does not mean "a colleague was first". An unrelated knowledge row refuses the claim too (my run: exit 1, no rival claim). Each life signal does the same to everybody's ordinary sends, whose retries are limited.
- (c) By section 4, unsent records stay and leave at the next exchange. A claim that failed offline would be sent later, for work already over.
- (d) At night the factory takes but does not send, so it can never claim a shared stand, and an unanswered "whose stand" counts as shared. Section 9 makes night work wait only when the shared place is unreachable.
- (e) No one is named who sends the signal during one long step, such as a 40-minute test run. The self-stop acts only "before the next step", so two holders overlap.
- Fix: a claim is never queued; an unsent one is discarded and the state re-read; the holder checks its own number before each step; the term exceeds the longest single step, or something named sends the signal during it; decide whether a night run may send a claim.

**F5. Blocks. One tester gets more questions than today.** Design 7, 8, 9, 13; plan success 6.
- Code cannot tell a second tester from a lone first one: both find nothing shared. So every loner is asked "first, or does a colleague already work with the factory?" and later "whose stand?". Success 6 and section 13 promise no more questions.
- "When the exchange is first needed" has no defined event for a loner, whose every start and end contains an exchange step.
- Fix: look for the service branch on the project's remote first; offer "a colleague already uses it" as a line on an existing onboarding screen; ask about the stand only once a shared place is named; define the event as the person's word that there is a colleague.

**F6. Blocks. Two testers who both began alone cannot join.** Design 7, 8.
- Section 8 covers only a newcomer with nothing. After months of "nowhere yet" the likely case is two full shared folders, with two onboarding marks, two factory versions and two sets of rules.
- Git refuses it: "refusing to merge unrelated histories" (my run). The table in 7 has no such row. The plan's anonymous project number would also exist twice.
- Likewise the place is a personal answer, so two people can name different places and nothing notices.
- Fix: add the row. The joiner's own files are added on top of the existing place, differing rules go to the two-answers question, and the existing place's mark, version and number win. Record the chosen place in the shared folder.

**F7. Fix, not blocking. Smaller ways a shared row acts as a right.**
- Project ceiling as a shared default (plan table, map row 13): the frame's Universality line keeps "raised ceilings" the person's word. A colleague's higher number would raise my limit. Fix: a shared ceiling may lower mine silently, and raise it only by my answer.
- `fromAnswer` in `knowledge.go` accepts any `answer:<task>/<n>` source for keys marked `source_must_be: person`. A colleague's row would pass as my answer. Fix: person-only keys are personal unless their data row says otherwise.
- The permission hint is stored "as knowledge", and `record.go::Open` copies every live row into `knowledge.md`. The agent therefore reads "a colleague allowed this" outside the question. Fix: a separate record kind, shown only in the question.
- Lifting a project ban must need a person's answer, never an agent-found row.

**F8. Fix, not blocking. The writer's mark.** Design 3.
- The random part is "issued once on this computer", while section 2 keeps the mark in the project's personal folder. Two clones on one computer, or a copied or restored folder, share a mark and write one file (my run: conflict `UU knowledge/B.jsonl`) and repeat numbers.
- Renaming is not mentioned. One person with two computers counts as two people in "how many people met it", and does not see all of "my" work.
- Fix: the mark belongs to one working copy and is reissued when the copy is new; the person's name is a separate, changeable field; a person may list several marks as theirs.

**F9. Fix, not blocking. What the move must keep.** Design 13.
- Old `KN-1` exists at both people after a join, so an old number is readable only together with its owner's mark; the same holds for `LOCAL-1`.
- Moving `free/<id>/` breaks paths stored in briefs and records of running requests. Fix: personal stores stay where they are and are only hidden; only shared rows move; the old file is kept until the move is verified, and an interrupted move can be repeated.

**F10. Fix, not blocking. The documents disagree.**

| Subject | One says | Another says |
|---|---|---|
| shared part and product git | map row 30: "не спрятана" | design 2: hidden |
| money in project trends | plan item 7, map row 24: counted at display | design 11 and 17.10: only for my works |
| night | plan: nothing is written to the shared part | design 4: sending waits for the person; 10: work-list lines not written; result line of a night work: unsaid, so it may vanish from trends |
| permissions | design 1: never leave the computer | design 6: the fact of one is written to the shared part |
| unsent records | map: a personal "outbox" | design 4: they stay in the shared folder |
| shared contents | plan, map: default ceiling, anonymous project number | design 2: neither listed |

**F11. Fix, not blocking. Labels of the owner's word.** See question 7.

**F12. Fix, not blocking. The success runs.** See question 9.

## The nine questions

1. Rights or instructions from the shared folder: blocker -- yes: F1 and F2; smaller ways in F7. Read: design 5, 6, 12 to 14, `record.go`, `opened.go`, `knowledge.go`, card A10.
2. Forbidden content reaching the shared folder: fit_with_fixes -- money: no path in the named fields. Collect data: no path. Permission: its fact does, by design 6, against design 1 (F10). A person's words: yes, as project answers; the late-answer row carries question and answer verbatim (story-stores digest, section 5; map: shared). Say this openly. An appended row also stays in git history after it is replaced, so name what happens when a secret slips past the check.
3. Own-file rule: fit_with_fixes -- same mark twice breaks it, a renamed mark is unnamed (F8). A person who left: sound. Clocks: sound, because replacement names a row and not a time. Correcting another's row: sound; two people replacing the same row at once gives two live rows and a question, so equal texts should count as one.
4. Stand claim edges: blocker -- two at once: the winner is decided, the loser's road fails (F4 a, b). Expired holder: decided, stand state missing (F3 b). Clock skew: named, left to the spec. Unreachable place: decided, but a queued claim leaks (F4 c). Signal cost: history is left to results; refused sends are unnamed (F4 b). Also unnamed: night, a long step, and a stand held by people without the factory.
5. One tester, same road: blocker -- the road is the same, the questions are more (F5).
6. The move: blocker -- F2; old numbers and paths in F9.
7. Owner's words: fit_with_fixes -- all ten records opened; no label contradicts her words, and W-851HXU's "ок" lines match the recommendations they answer. Wider than her words:
   - W-561AMX and W-848CWD speak of the project's repository; the ban for a separate team repository is a sound extension and should be labelled decided.
   - W-764IMT was about one page and its archive; the carrier for shared trends is W-845HXU.
   - W-652LOQ allows a repeat when a new version requires it; section 13 omits that.
   - W-817CWD says editing pages for a project is legitimate, not that edits are shared; section 12 carries two labels on one line.
   - Several decisions carry no label although the header promises one each: precedence in 5, the ban and the hint in 6, the two shared-file exceptions in 3, the taker's question in 8.
8. Contradictions: fit_with_fixes -- F10, and F1 inside the design.
9. Success measured: fit_with_fixes -- items 1, 3 and 5 have numbers; 2, 4 and 8 are visible in a run. Item 6 has no margin or baseline run, though the results table collects the numbers. Item 7 needs joining and leaving, which "two testers, two copies" does not contain. Item 4 belongs to phase 3, but runs are planned only after phases 2 and 5. Fix: name the run and phase per item.

## Standing questions

- Architecture (Q10): fit_with_fixes -- touched: the Universality precedence (a new step, "shared project rule"; needs a frame amendment), AR-13/AR-14 (one writer per file kept, except F8), AR-15 (secret table reused), AR-24, P8, P13, P18, P31, and variety axes 7, 8, 9, 11 and 13. The design names none by id; add that line.
- VARIETY: fit_with_fixes -- an unknown shared place falls to "nowhere yet" and work goes on; the stand question falls short in F3 and F5.
- otherwise: fit_with_fixes -- tried: a host that forbids new branches -> a separate repository or "nowhere", work kept; a project without git -> the same; a stand open to several at once -> bent into exclusive (F3); a joiner with a full folder -> no door (F6); a stand booked by non-users -> A29 names this gap, the design does not.
- One road (Q12): fit -- three places, one exchange step; no language, project or harness named.
- A factory node: n/a -- no node is cut; `project differs:` and `free agent:` are owed by each phase spec. F3 (a) is where a free agent would do better today.
- DUPLICATION AND CONSISTENCY (Q4, Q6): blocker -- the stand claim is a second lease beside A29 (F3). Nothing else found by reading the map against both store digests.
- CODE QUALITY, tests, ratchets, CRLF: n/a -- no code, no `test:` table.
- Readers: fit -- no file a tool reads changes now. For phase 1, every caller of `fromAnswer` and both readers of `opened.Read` (`free/changes.go`, `free/free.go`) belong in the readers list.
- class completeness: axes walked -- foreign content as a right (pages, permissions, ceilings, keys, hints, bans), one writer per file, one action one road (lease), an entry with an existing state (loner, joiner, tracked folder), night and comparison.
- replacement texts: none (fixes are described, not worded).
- probe: none -- a plan gate, no new behaviour in code.

## Spot-checks

- `race.sh` and `shared-branch.sh` re-run: every result line equals the README's.
- The map's count holds: 18 person, 13 computer, 2 split, 33 in all.
- The probe's "4 coinciding numbers" holds: KN-1 to KN-3 and LOCAL-1.
- Renaming is absent from the design: search `переимен` 0 hits, control `метк` 11 lines.
- `sharing` and `lease_place` are absent from plan and design; the same search hits `A29` in the plan (control).
- base: 03de0ba5 is not an ancestor of the local `origin/main` ref (b099aec3); not fetched.

## Trail

- Whole: plan, design, map, probe README, `race.sh`, `shared-branch.sh`, `factory/RULES.md`, `forge/PRINCIPLES.md`, digests t-11116HXU, t-11122HXU, t-11123HXU, `factory/data/knowledge-keys.yaml`.
- In part: frame spec section 1 and the start of 2; part 8, card A29 (amends, a, b, locks); part 4-2, card A10 (one cut line); digest t-11117HXU (lease lines); `knowledge.go`, `record.go`, `opened.go`, `ceiling.go`, `assignments.yaml`.
- Not read: the four code files of the readers list beyond these parts; the other digests.
- `python -B forge/tools/words.py show` for the ten ids.
- My script `C:/Users/i_mas/AppData/Local/Temp/claude/s/927394557484/scratchpad/t-11129HXU-1/edges.sh`, git only, output verbatim:

```
1. refused claimer takes and looks again
  pull exit 1
  AA claims/stage.json
2. an unrelated row makes a claim's push refused
  row push 0
  claim push, no rival claim: 1
3. two loners, each with a shared folder of his own
  push 1
  fatal: refusing to merge unrelated histories
4. one mark in two copies
  d1 push 0
  d2 pull 1
  UU knowledge/B.jsonl
```
