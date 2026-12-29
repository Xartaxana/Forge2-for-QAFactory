# Plan review: the texts of conversations in the private repository (t-11663ZSB)

Plan: forge/specs/20261230-talk-texts-share-spec.md, read at be5081333. `base be5081333 is origin/main: no` (it moved on during the review).

verdict: blocker
failure_class: spec
blocking findings: 5 (F1 to F5); not blocking: 5 (F6 to F10)

The frame holds: the counts' road, consent, the private check, a cloud session sending its own text. The five blockers are repaired by words in the plan; none needs another design.

## Findings

**F1 (blocks) The mask, as ordered, lets keys through, and the last scan is blind to the same ones.** Run with invented values (t1.py: the table's rows applied one after another, then scanned again):
- the row `aws-secret-name` stands before `aws-secret-value`. It turns the variable's name into `<key>`, the value row then finds no name, the value stays; the scan finds 0;
- the row `private-key-header` matches the header line alone: the body of the key stays; the scan finds 0;
- a value that is the beginning of a longer one, replaced first: the tail of the longer one stays;
- `MY_API_KEY=<24 characters>` with no quotes, and a password in a `postgres://` address: not seen (the table's row wants quotes, the plan's pattern wants https).
- The other way: `sk-` with no left border matches inside `task-notification-handler-names`.

Fix, in place of the first sentence and the list of "The mask":
> A match becomes `<key>`. Every source looks at the text as it came, never at one another source has changed; places that touch or overlap become one `<key>`; a block header inside a place stays, on its own line. The pass runs again on its result until nothing changes; after 10 passes the run is refused. The sources:
> - each environment variable of this process whose name holds KEY, TOKEN, SECRET, PASSWORD or CREDENTIAL and whose value has 16 characters or more: each place where that value stands. The program compares; it never prints a name or a value;
> - the rows of kind `token_regex` of the table, read by `secret_scan.load_table`; a row's `ref` spares nothing here; a table that cannot be read is a refusal. For the row `private-key-header` the place goes on to the key's END line, and with no such line to the end of that message;
> - four patterns of the tool: `sk-` with no letter or digit before it and 20 or more letters, digits, `_` or `-` after it; `AIza` with 35; an address of any scheme with `name:password@`, from the scheme to the `@`, the name may be empty; a value with no quotes needed after a name that holds API_KEY, APIKEY, SECRET, TOKEN, PASSWORD, PASSWD or CREDENTIAL and a `=` or `:`, when it has 16 or more letters, digits and `_ . / + = -` and holds a letter and a digit.
>
> Not seen, by the scan of step 6 neither, because it uses the same sources: a short password, a value of no known form, a value broken by a line end or an encoding, a value that stood only in another computer's environment. The scan proves that the mask ran, not that no secret is left.

Tried (fix.py): nine invented texts. All eight with a value lost it, no message was lost, a second run changed nothing, plain text stayed as it was. Over the real texts the two new patterns match 0 places.

**F2 (blocks) Step 5 brings a masked value back.** Computer B took A's text by step 7. A later learns a value (a new variable or pattern) and sends the text masked. The number of messages is the same, so step 7 leaves B's copy alone; B sends, "at the same number the sender's own" stands, and B does not know the value: it is in the branch again (order.py: masked False, after B's send True). Also `memory.convert` gives a body with no form line: such a foreign text is replaced by a lesser source (trial: 5 messages became 1; with the form line 5 stayed).

Fix, in place of step 5:
> 5. Two versions of one text, compared after the mask. A text has a source here when an entry of `state.json` whose key does not begin with `text:` names it, and on a cloud host when its transcript stands in the container. With a source here it stands when it has at least as many messages (block headers, `memory.BLOCK`) as the branch's one. With no source here it is sent only when the branch has no text of that name, or one with fewer messages. The first line of every text is `memory.FORM_LINE`: step 2 on a cloud host and `take` write it, since `memory.convert` does not; of two forms the newer stands. Never by length: a new pattern makes a text shorter.

Add an edge: `a copy taken earlier, the branch's one masked since, sent from a computer that does not know the value`.

**F3 (blocks) `find` with no network: the way back does not exist.** The plan: "the search of the registries alone, as `memory.py` does today". Here `forge_home` is true, so `memory.py find` with no archive refuses: run, `refused: memory folder ... is absent`, exit 2. (The registries-only road is for a project whose key is false.) With an empty folder named by `--memory` the same command ran with exit 0.

Fix, in place of the last sentence of `find`:
> Only a text that differs is written there. No network, no branch or no login: one line on stderr says that the branch was not read, then the same `memory.main` runs with that folder as it stands, made when absent: the registries, this container's own talk, and what an earlier fetch left.

**F4 (blocks) `take` rests on a page form the plan does not measure, and it differs.** Counted over the reading tool's answers on this computer (44 answers, 296 rows; transcripts of the last three days under 20 MB; shapes only):
- a row's header holds a kind and a minute, no id. "Drops a row met twice" would drop a second "yes" of the same minute;
- 89 rows are headed `tool output or message to Claude ..., start only` and 22 `Claude or its tool call ..., start only`: the kind is open. Kept as "the person's", a tool's output becomes her words;
- 38 of 44 answers stand in main transcripts, not in a subagent's; the tool also reads local sessions (`local_` ids);
- what joins pages: the last line, `more pages` or `no more pages`, with a first and a last id. All 6 `before_id` calls name the `first` id of an earlier page. A gap in the middle is not named by the plan.

Fix, in place of the text of `take` up to "The procedure":
> - `take <id>…`: an id of the form `session_…` only. The pages are the answers of `list_events` to calls with that id and no `after_id`, in the transcripts of this computer's sessions and their subagents. They are read as a chain: the page of the latest call with no `before_id`, then the page whose call's `before_id` is the `first` id of the page before it, down to a page whose last line says `no more pages`. A page outside the chain is not read, and no row is dropped for being like another. A missing link: nothing is written, exit 1, and the line names the `before_id` to go on from. A row begins with the page's own header at the margin; the indented lines under it are its text, so a page quoted in a message opens no row. Kept: `Claude`; `message to Claude`, unless it is host text alone; `Claude or its tool call, start only`, as Claude's, with the words `[start only]`. Left out: calls, tool output, a turn's end, and `tool output or message to Claude, start only`, whose kind the page does not tell; the last line counts these. The text is `<memory>/text/<id>.txt` in memory's own form, its form line first.

N2 first checks on one real page that a message of the person is headed `message to Claude`: I read the shape only, and do not state it.

**F5 (blocks) One session under two names.** A session is taken (`text/session_X.txt`), then goes on and sends (`text/<uuid>.txt`, `cloud/session_X`): both stay and are found twice, with two scores. The same follows for `cse_…`: its text goes, its `cloud/` file does not, `missing` names it, `take` makes the second. `missing` reads the branch "as last fetched", so it also names sessions sent since.

Fix, added to `missing` and `take`:
> `missing` and `take` fetch the branch first; with no network they say so and `take` writes nothing. `take` refuses an id that has `cloud/<id>` in the branch. When `cloud/<id>` names a uuid whose text stands in the branch, `send` removes `text/<id>.txt` from the branch, and step 7 removes it from `<memory>/text` once the uuid's text stands there.

And in edge 14:
> `cse_…`: the text goes, the `cloud/` file does not, and the line says `do not take this session`. The first cloud run prints which form the variable has there; if it is `cse_…`, the matching `session_…` id is found before N2.

Under "Not done", "Deleting a text from the branch" becomes "Deleting a text from the branch, except a taken one that its session has sent itself".

**F6 (not blocking) The new steps may never be read.** PAGES.md is read "with the page each heading names". The counts' step stands in `.claude/skills/session-handoff/SKILL.md`, section 5, which does not point to PAGES.md (its section 1 does, for commits). `forge/CLOUD.md` (What the host lacks) still orders `not searched: cloud host`. On a cloud host a private repository is first opened by `add_repo`. Fix, in place of "The moments it runs", its first sentence:
> `forge/project/PAGES.md` gets two entries. Under `session-handoff, 5. Background processes`: after the counts, `talk_share.py send`, on a cloud host too; its last line goes into the chat only. Under `What the host lacks`: open the private repository by `add_repo`, then `talk_share.py find` in place of `memory.py find`; the `Память:` line then holds what it found, and `not searched: cloud host` only when the branch was not read. Section 5 of the skill gets one neutral line: `The project's own steps at a close: forge/project/PAGES.md, where it exists.`

**F7 (not blocking) A decision is set aside in silence.** D-175SKE: the lines of archive.py and memory.py that say "not for git" "are reworded by the commit that lands the push", and L-730SKE puts the push into memory.py's refresh. The plan gives these files no line. W-926ZSB is a good reason, but the section for the Architect's check does not say it. Add there:
> D-175SKE also has the "not for git" lines of memory.py and archive.py reworded, and L-730SKE the push inside memory.py. Neither is done: both files ship, and W-926ZSB keeps this out of the release. The lines stay true for every other project.

**F8 (not blocking) The lock and the counts' own words.** Edge 20 names a lock no step takes. `NOT_OURS` names forge-spend. Add to step 4:
> The run holds a lock of its own, `talks.lock`, never `share.lock`, and does not write `last-run.json`. The refusal for a foreign file names this branch.

**F9 (not blocking) No test table.** 21 edges and no rows, so the count of forge/TESTING.md, item 5, cannot be made. Estimate, not verified: N1 needs 200 to 250 code lines, so at most as many test lines. Add to Nodes:
> The dispatch of N1 carries the test table; first come F1's cases, the two versions of a text, the public repository, `find` with no network. The test file stands in `project_files`; the mechanism row stands in `forge/project/mechanisms.json`, not in the shipped table.

**F10 (not blocking) Taking the consent back.** With `"talks": false` on the computer the branch still stands, so cloud sessions go on sending. Add to step 1:
> To stop: the key goes from each computer, then the branch is deleted; with the key alone gone, cloud sessions still send.

## The edges

1. credential: blocker, F1, F2. No finding on names printed: step 8 and edge 21 forbid it.
2. public place: fit. The clone and `talks-read` lie under the home folder; the private check comes before each push. Step 8 prints counts only.
3. text lost: blocker, F2. `remake` with an orphan and a lesser source keeps the longer text when the form line stands (run). A grown foreign text keeps its old last date today: reproduced, the change to `orphans` is needed.
4. two names: blocker, F5.
5. counts' road: fit_with_fixes, F8. `read_setting` passes over the extra key; `spend_counts` reads only `own/` and `shared/`.
6. cloud host: blocker, F3; F6, F10 beside it.
7. take: blocker, F4.
8. cost: fit. The table's rows over 7.0 million invented characters: 2.0 s a pass. The push is one commit on a shallow fetch, as for the counts; its size was not measured.
9. simpler shape: none found with all three goals. F2 and F4 each take a rule away (a contest between copies, dropping equal rows).

## Standing questions

- fit to the spec (Q1): blocker -- F3, F4; goals 1 and 2 are otherwise served.
- silent points (Q2): fit_with_fixes -- F5, F8, F10.
- seams (Q3): fit -- both shipped changes are local.
- class completeness (Q4): axes walked: order of sources, nesting, line breaks, quoting, scheme, two computers, two names, no network. Siblings, the places that say "not for git" or "cannot search": memory.py (docstring, refusal), archive.py docstring, forge/CLOUD.md, D-35, D-175SKE, session_start.py's search line, idea-goal and dispatch.py (`Память:`), docs/README.md and docs/memory.md. Only F6 and F7 need words; the rest stay true for a project without this tool.
- tests (Q5): fit_with_fixes -- F9.
- duplication and consistency (Q6): fit -- `chat_gateway.scrub`, `arm.masked` and `journal.secret_rows` were found (grep for mask, scrub, redact, load_table); none covers a whole text with the table, so no reuse is owed.
- code quality (Q7): not judged, no code.
- architecture, VARIETY (Q10): fit -- an unknown answer sends nothing, says one line, and the close goes on.
- judgment in code (Q11): fit -- the code judges data only.
- one road (Q12): fit -- a project's own tool; nothing shipped branches on it.
- Of the project's critic rules, those on factory nodes, `otherwise:`, Go, `ties` and doors do not apply: no factory file is touched.

## Checked and holds

63 texts (the plan's 66 files hold three more), 7.0 million characters; the table's rows match 0 places, the same rows matched planted lines. 40 different session ids in origin/main's commit messages. Every text there begins with the form line.

probe: none -- a plan gate, no new behaviour.
replacement texts: F1 to F10 re-read; not re-read: none. F1 was run on nine inputs (its `AIza` and `sk-` patterns only over the real texts), F3 with an empty folder; F2, F4, F5 were traced by reading, not run.

## Trail

Read whole: the given files. By part: session-handoff SKILL.md, forge/CLOUD.md, forge/TESTING.md item 5, project.json, _io.py, session_start.py::cloud_text, journal.py, arm.py, chat_gateway.py; the records named above.
Ran, with HOME in the scratch folder: t1.py, t2.py, fix.py, order.py, `memory.py --memory <empty> find`. Counts only, over the real folders: count.py, shape.py, shape2.py, chain.py. No text, name or value was printed; nothing was sent.
