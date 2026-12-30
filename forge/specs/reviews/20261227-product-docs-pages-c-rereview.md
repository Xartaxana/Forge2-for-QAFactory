# Re-review: product docs pages C (knowledge.md, safety.md), t-11173ERL

Head 63d409cc. Read: the fix diff `git diff 5a74d28e..HEAD` of the two pages (the file given is identical to it) against verdict 20261227-product-docs-pages-c-review.md.

## Verdict lines

- factory/docs/knowledge.md: blocker -- 5 blocking fixes (N1 to N5), 1 not blocking (N6); failure_class: capability
- factory/docs/safety.md: fit_with_fixes -- no false sentence in the added lines; 2 fixes, not blocking (N7, N8)
- R2, findings to hunks: fit_with_fixes -- all 21 findings have their hunk in the place the verdict named; in three of them (K1, K8, K11) the text the first critic wrote is itself false in one case, and so is the builder's K9
- R4, nothing beyond the verdict: fit -- the only departures are the ones the dispatch names (K9, K5's referent, S1's name, "and `checks/`")
- tests (Q5): fit -- docs only, none owed
- duplication (Q6): none found: the added sentences were read against their neighbours; one contradiction, N1
- one road (Q12), judgment in code (Q11), architecture and VARIETY (Q10), factory node: fit -- page text only, no mechanism touched
- otherwise: tried an unreadable `knowledge.yaml` followed by a start (N1), a row that ends another row (N3), a key row under `--supersedes` (N4), a table key at an unknown stand (N5), a plan twice wrong by row id and by scope (K14 right), nine names with a reference (S1 right)
- class completeness: walked: instruction told as fact (N2, N3, N6), a condition left out by row form (fact, key, end) and by scope (N3, N4, N5), masked or raw per brief (N8)
- replacement texts: N1 to N8 re-read in their places; not re-read: none
- probe: none -- docs only, no new behaviour

## Findings of the first verdict

- fixed: K2
- fixed: K3
- fixed: K4
- fixed: K6
- fixed: K7
- fixed: K10
- fixed: K12
- fixed: K13
- fixed: K14
- not fixed: K1 -- the added end of the sentence contradicts the next paragraph (N1)
- not fixed: K8 -- false for a row that ends another row; the closing files leave out the onboarding's (N3)
- not fixed: K9 -- the false claim is gone, the new text is false for one kind of table key (N5)
- not fixed: K11 -- false for a key row (N4)
- fixed: K5 -- "To change such a row" is the right referent; one word is too wide (N6, not blocking)
- fixed: S1
- fixed: S2
- fixed: S3
- fixed: S4
- fixed: S5
- fixed: S6
- fixed: S7

## New fixes, knowledge.md

**N1, blocks (What it leaves, second paragraph).** "or `knowledge.yaml` cannot be read, the request also ends as `done`, but no mark is written ...; the project then has to be onboarded again." While the file stays unreadable, an ordinary request starts. Run: onboarding ended with a broken file (`not saved (onboard): the onboarding marker was not written`), then `free start --request-file` answered `request ... started`. The next paragraph of the page says so itself. After the file was moved aside the start was refused.
Replace "says why; the project then has to be onboarded again." with: "says why. With no mark the project counts as not onboarded; the next paragraph says what that means."

**N2, blocks (What it leaves, first sentence; the builder's note (a)).** "The step writes `onboard.json` with an outcome for each topic and the rows it found." False as it stands. It is an instruction in the brief; the first review's runs ended `done` with no file, with a file that is not JSON and with empty `topics`, and the paragraph below now says the file can be missing. Same class as K2.
Smallest true wording: "The text tells the agent to write `onboard.json` with an outcome for each topic and the rows it found."

**N3, blocks (A request also adds knowledge; the builder's note (b)).** "the program saves the rows that rest on your answers in it, those of one answer from one stage's file." The page counts ends of rows among the rows. Run on route `work`: `plan.json` held `{stale: KN-3, source: answer:<id>/1}`, `work.json` held new rows citing the same answer; the end printed `no longer kept (moved)` and also wrote the rows of `work.json`. So rows of one answer came from two files (`save.go::owners`, the case `f.ends() && mine[i] > 0`). The list of closing files also leaves out `onboard.json`, from which `saveOnboard` saves every row. "The stages write what they learned" is again an instruction.
Replace from "The stages write" to "without a message." with: "The stages are told to write what they learned into their own files: facts, key values, ends of rows, and *needs*. When the request finishes, the program saves the rows that rest on your answers in it, those of one answer from one stage's file; a row that ends another one because of such an answer is saved from whichever file holds it. Of the others it saves only the rows in the closing file (`save.json`, `work.json` or `plan.json`, by the kind of request; `onboard.json` in an onboarding); a row that stands only in an earlier stage's file is left out without a message."

**N4, blocks (after the quoted refusal under `stale`).** "So is `factory knowledge add` with `--supersedes` naming such a row." "Such a row" is any row from your answer. Runs: the text rows KN-6 and KN-13 were refused with the quoted words; the key rows KN-11 (`commands.test`) and KN-12 (`areas`) with `no live entry KN-11 with this key and scope to supersede`. The sentence before it, which the diff did not touch, has the same gap: `set deploy.x` over a row from an answer was not refused; the new row KN-17 stands beside KN-16. The two are repaired together.
Replace "`factory knowledge set <key>` over such a row is refused with the same words. So is `factory knowledge add` with `--supersedes` naming such a row." with: "`factory knowledge set <key>` over such a row is refused with the same words if the key is in the table; a key outside the table is kept as one more text row beside it. `factory knowledge add` with `--supersedes` is refused with the same words if it names such a text row of the same scope; if it names a key row or a row of another scope, the refusal is `no live entry <id> with this key and scope to supersede`."

**N5, blocks (last sentences of the same paragraph; dispatch point 1).** "A key of the table given again with the same value is written as a new row, unless the live one came from your answer; a key outside the table is a text row and is refused as a fact is." The two kinds the dispatch names behave as written. Runs: `commands.build: make` again became KN-10, later KN-15; `deploy.cmd: make deploy` again gave `the same text is a live row of the knowledge store`; `commands.test` live from an answer gave `the same value is a live row from the person's answer`. The third kind does not: `commands.run` at `stand:nowhere`, a stand not known, given twice was stored once as text (KN-14) and the second was refused as the same text (`knowledge.go::filed`, `Holds`).
Replace with: "A key of the table given again with the same value is written as a new row, unless the live one came from your answer or the key was kept as a text row. A key kept as a text row, because it is outside the table or its stand or area is not known, is refused as a fact is."

**N6, not blocking (K5's text).** "The stages are told that only an answer you give in that request can replace such a row". The briefs of planning and checking do not say it (0 hits in briefs 1, 2, 5, 6 and 7 of the run; 1 hit each in the briefs of doing the work and of the final answer); a stage also reads it when its own question was answered. The rule itself is code (`knowledge.go::answerRule`).
Replace the two sentences after "say so in a request." with: "Only an answer you give in that request can replace it, so a stage has to ask you; the program saves the row the stage writes from that answer when the request finishes."

## New fixes, safety.md

**N7, not blocking (S1; dispatch point 5).** The sentence is true as it stands, but a reader cannot tell which name is meant. The provider can be named without the literal; this wording passed the check in a run.
Replace "The name of the secret access key variable of one cloud provider is itself a match" with: "The name of the AWS variable that holds a secret access key is itself a match".

**N8, not blocking (S4 sweep; dispatch point 6).** The sentence is true for both folders. Run with a probe value in a checker's reply: whole in `reply.md`, in `checks/1.said.md` and in the brief of the same checker's next page; the final brief carries `<secret>`. So "that pass it on" says a little too much, in the safe direction.
Replace "and in the instruction files (briefs) that pass it on to an agent" with: "and in the instruction files (briefs) that hand it back to the stage it belongs to".

## Spot-checks of the other added sentences

- K3: `--ban write` under `night` gave `nobody is asked in this mode, so no change can be allowed`; `comparison` takes the same branch (`ask.go::unattended`: any mode but `live`).
- K4: `secret_patterns.x` with an answer: `takes no field`; `areas.x` refused with `found:`, kept with an answer.
- K7: `handedTo` and `brief.go::knowledge` as written. K12: `found:/etc/hostname` gave `ok`.
- K13: true under the same onboarding version, which the page says where it names the 10.
- K14: `KN-999` twice gave `knowledge_dropped` and the next brief; `stand:zz` twice gave `state: dead_end`, "the request waits for your choice"; free-request.md also calls this "stops".
- S1: `password`, `api_key`, `token`, `secret`, `client_secret`, `access_token`, `passwd`, `x-api-key` and an `Authorization` line with a reference pass; the web address with one, both forms, and the AWS name are refused.
- S2: session files are read only through `dashboard/capture.go`; the sentence does not claim to be a full list.
- S5: a base64 token passed alone and was refused after `password: `.
- S3, S6 and S7 agree with the table, with N1's run and with the files on disk.
- R6: no Cyrillic in either page (0 characters), no carriage return; commands in the added code spans match the usage output.

## Trail

Read in full: the diff, both pages, the first verdict, `tools/free/save.go`, `feed.go`, `brief.go`, `data/free-stages.yaml`, the briefs in `data/assignments.yaml` for planning, doing the work and checking. In part: `tools/knowledge/knowledge.go` (from `valid` to the end), `tools/free` onboard, ask, next, run, gates; `tools/dashboard/capture.go`, `tools/changes`, `tools/opened`, `cmd/factory/project.go`, `save_test.go` (TestKeyRowsFirst).

Runs, folder t-11173ERL-1, installed from pkg3: `proj` (onboarding; one `work` request to `done`; one `work_checked` request with a two-page checker to `done`; one request with an unknown scope, stopped; one `night` request, left open), `broken/proj` (a copy with a broken `knowledge.yaml`). No emergency stop was set. A copy of the first critic's folder, t-11173ERL-1-copy, was made and not used. One command of mine was denied by the session's permission check (a needless `mv` onto `/dev/null`); it did not run and was dropped.
From the first verdict and not run again: onboarding with a missing or invalid `onboard.json`, `comparison` mode, the question count after a move.
