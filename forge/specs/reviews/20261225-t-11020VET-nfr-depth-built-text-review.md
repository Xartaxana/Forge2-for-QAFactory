verdict: blocker -- 1 blocking, 4 fix in this round; failure_class: spec (the builder applied the spec's texts exactly; the defects are in those texts)

# t-11020VET: built text of node N1 at 7f6dbe12 (diff gate, text only)

## Verdict lines
- `onboarding.md`, topic, question, recording: fit_with_fixes -- findings 3, 5
- six type pages: blocker -- findings 1, 2; the two changed bullets are identical in all six but for the type word (one sha256 after replacing it)
- `assignments.yaml`, `golden.json`: fit -- 4 lines each; every brief says "only from the person's answer"
- `knowledge-keys.yaml`: fit -- `since`, `default`, `absent_means` present; `absent_means` equals the question's default
- `forge/FACTORY.md`: fit_with_fixes -- finding 4
- fit to rulings R1 to R6: blocker -- R5 and R6 meet wrongly in finding 1; the rest as ruled
- one road: fit -- no language, runner, harness or project name; a type or depth outside the lists is kept under its own name
- factory node: fit -- `project differs:` and `free agent:` answered in spec section 1; plain text and data, no harness named
- otherwise: blocker -- cases tried: a type named by the person beside a shown "not checked" rule (finding 1); "do not know" (finding 3); "x" for all, "security d and x", "localization x" alone, "smoke audit", a type of their own, a depth for one area, a request asking for a type put aside: one reading each
- VARIETY: fit -- nothing blocks a stage; the clash is one question and the work goes on
- DUPLICATION AND CONSISTENCY: blocker -- finding 1. No second reader or writer: `depth.<type>` stands only in the four briefs, their golden text and the onboarding page (grep over `factory`)
- CODE QUALITY: none found: no code in the node (word diff read)
- tests: fit -- no code, no new row owed. `TestKeyTable` and `TestWriteEqualsRead` cross the `depth` row, the tests over `golden.json` pin three briefs; the `free_onboard` sentence is pinned by none, and no pin is asked
- architecture: fit -- AR-1, AR-2, AR-3 as spec section 1 says; producer (question, briefs) and reader (six pages) are in commit 01123a25, whose message names no AR id
- ratchets, exclusions: none raised; the scanner's `default:` rows on `assignments.yaml:27` rest on words this node did not change
- class completeness: walked: who puts aside, a later answer, request, requirement, scope, no answer, how a row reaches its reader, Russian against English
- probe: none -- no code behaviour in the node; the named tree also held an uncommitted journal

## Findings

1. **BLOCKS. A shown project rule can beat the person's own answer.** `factory/craft/accessibility.md:18` and the same bullet of the other five pages (`compatibility.md:18`, `localization.md:18`, `performance.md:17`, `privacy.md:19`, `security.md:18`).
   Input: the project's document says "localization is not checked", the question shows it, the person answers "localization b". The onboarding page writes a fact row for the statement (its text says it was shown) and a key row `depth.localization`: a manual check. Both stay live. The type page then says: "Where their recorded answer, **or** the project's written statement that its row says was shown to them at onboarding, puts localization aside ..., it is checked only when the request asks for it." The statement alone meets that condition, so localization is not checked. The question promised "It stands unless you name <type> in your answer".
   Ready text, all six pages, replacing the sentence that begins "Where their recorded answer" (it also holds finding 2):
   `Where their recorded answer puts <type> aside ("not checked in this project"), or, when they gave no answer for <type>, the project's written statement whose row says it was shown to them at onboarding does, it is checked only when the request asks for it. That row may not be among the rows handed to you: look in the whole list of project knowledge before you call a statement your own find.`
   Sibling, same round: spec section 4, E6 bullet 1 (node N2). Replace "or by the project's written statement shown to them at onboarding" with `or, when they gave no answer for the type, by the project's written statement shown to them at onboarding`.

2. **Fix. The shown statement usually does not reach the stage that must obey it.** Same bullet, six pages. The statement is a `found:` row. `knowledge.go::handedTo` (line 1144) hands a project row unasked only when it cites the person's answer; a found row comes only if the planner names it. An executor without it opens the document, finds "we do not test localization", takes it for "a statement of that kind you find yourself", and does the quick look R6 rules out. The brief already points to the whole list (`part_pointer`), but the page does not send the reader there.
   Ready text: the last sentence of finding 1's text.

3. **Fix. "Do not know": "no row" against the need-row rule.** `factory/craft/onboarding.md`, "Recording the depths", says "no row". The same brief carries `part_need`: "A question you ask that later requests will miss too gets its row at once." One stage writes `(not known yet) depth of ...`, another writes nothing. With that row later requests carry an open gap, though the default has settled it.
   Ready text, replacing `"Do not know", no answer, or words that name neither a depth nor a type to put aside: no row.`:
   `"Do not know", no answer, or words that name neither a depth nor a type to put aside: no row, and no need row for this question at any time, since what applies without an answer is already settled.`

4. **Fix. The Russian bullet is narrower than the pages.** `forge/FACTORY.md:261`: «так решает только ответ человека или письменное правило самого проекта, показанное в вопросе». The pages also let the person's words in a request put a type aside for that request ("Beyond their own words nothing else puts it aside"; R6). The bullet also repeats finding 1's "or".
   Ready text: «так решает только слово человека (ответ на вопрос, а для одного запроса — слова в нём) или, если о типе он не ответил, письменное правило самого проекта, показанное в вопросе;»

5. **Fix. Three type names are trade words to the person.** `factory/craft/onboarding.md`, first line of the question. A product owner can read "compatibility" as compatibility with anything and cannot tell "privacy" from "security"; the question must be answerable from its words alone.
   Ready text, replacing the list in that line only: `performance (speed), security, accessibility (use by people with disabilities), privacy (personal data), localization (languages and regional formats), compatibility (browsers, devices, versions), and any other you name?`

## The builder's RULES.md pass
- Text to a person: holds -- one numbered question, lettered options, own word kept, how to answer last; price lines on a and x only, worded from the closed list. Finding 5 adds plain words.
- Contracts: holds -- a permitted brief emits the key; no phrase list.
- Factory code, start load: true and said aloud (10,417 -> 14,776 bytes); the duty to remove as much is not met, as the spec states.
- Universality: holds.
- One way: holds for readers and writers.
- Continuity: the pass is incomplete. Producer and reader share a commit, but the statement's fact row has no sure way to its reader (finding 2).

## Spot-checks
- Negative claim: `non-functional kinds of checks` has 0 hits in `factory` at 7f6dbe12; control, same command on cbf63994: 1 hit, `onboarding.md`.
- Negative claim: no onboarding topic list in the dashboard data: `grep -nE 'onboard|topic' factory/data/dashboard.yaml` gives 0; control `team_rules` in that file: 2 lines. The file is `factory/data/dashboard.yaml`, not `factory/dashboard.yaml`.
- Non-ASCII lines: 0 in the nine page and data files; control `forge/FACTORY.md`: 291.
- CR bytes: 0 before and after in the 11 files.
- **The dispatch's DoD count does not reproduce:** `git diff --stat cbf63994 7f6dbe12 -- factory forge/FACTORY.md` names 14 files, not 11. Merge 43bb4eb9 brought the craft-page wording commits 1632b8ed and fe1ae58a. Builder commit 01123a25 names 11. The merged hunks are not this node and were not judged.

## Not checked
- The builder's full report (only the dispatch's summary was given), so whether it names the AR ids is unknown.
- The byte-equality with the Lead's copy; the CI run; behaviour on a stand.
- W-795CWD itself: R6 is judged as the spec words it.

## Trail
- Read whole: `questions-to-person.md`, `onboarding.md`, the decisions file, review t-11018VET, the diff of the pages, key table and `FACTORY.md`.
- Read in part: the spec (sections 1 to 10, all but a few lines), `RULES.md`, the frame spec section 1 (long lines cut), the six pages ("How deep to go"), `assignments.yaml` (`free_onboard`, `free_execute`, `free_final`, `part_answer`, `part_need`, `part_pointer`), `knowledge.go::handedTo`, `keys.go`, `free/brief.go::knowledge`, `free/onboard.go`, review t-11017VET (grep).
- Run at a `factory/` equal to 7f6dbe12:
  - `go -C factory test ./tools/knowledge -run '^(TestKeyTable|TestWriteEqualsRead|TestAnswerOutranksFound|TestNarrowedRowReadsAsText)$' -v`: 4 PASS
  - `go -C factory test ./tools/rows ./tools/free ./tools/pages_check`: ok, 3 packages (two cached)
  - `universality.py --base cbf63994`: exit 0, only `default:` rows and one binary file listed
