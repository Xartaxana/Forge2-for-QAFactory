# Plan review: one token spend page for all computers (t-11568ZSB)

Reviewed: forge/specs/20261229-spend-all-devices-draft.md r0 ("draft") and its plan, commit c9ed7b860. No code was read as a diff: there is none.

## Verdicts

- N1 counts and merging: blocker -- F1 (a full pass at almost every run), F2 (a test its own rule makes red), F3 (this month's spend hidden)
- N2 the page: fit_with_fixes -- F4 (a false sentence about privacy), F3's half in the template
- N3 the private repository: blocker -- F5 to F11; counts reach a public place by two git settings; five more orders of events stop or damage the sending
- N4 the button: fit_with_fixes -- F12
- N5 close and start: fit_with_fixes -- F13
- N6 the cloud: fit -- a measuring step, no code
- failure_class: spec
- class completeness: axis 1 walked (transcripts, atomic write, lock, git, folder rule: one road each; the one second road is F9, `child.py`). Neighbours walked: git settings of the person (rewrite, push rewrite, ignore, object format, signing, netrc, proxy, local header), clone states (dirty, MERGE_HEAD, index.lock, cut HEAD, no `.git`), device names (case, reserved), archive.py at the close, memory.py refresh, the board's writes, the journal's cloud rows

Standing questions, reading "the diff" as "the plan":

- Fit to the plan (Q1): fit_with_fixes -- S1, S2 and S3 have a test each; S3's contradicts its rule (F2); F5 breaks "refuses a public one"
- Silent points (Q2): fit_with_fixes -- F7, F8, F10, F11
- Seams (Q3): fit -- owns are disjoint among concurrent nodes; N3 gains `child.py`, N4 follows it
- Class (Q4): fit_with_fixes -- above
- Tests (Q5): fit_with_fixes -- F10, F13, F14
- Duplication and consistency (Q6): fit_with_fixes -- F9: `forge/tools/child.py:7` already ends a child at a cap; none other found: `git grep` for `expanduser`, `taskkill|killpg`, `git_rc`
- Code quality (Q7): fit -- no function is prescribed over the limits
- Ratchets (Q9): none is raised
- VARIETY (Q10): fit -- an unknown form, host or day is shown as not counted; an unknown visibility refuses, which is the safe side for a person's data
- Judgment (Q11): fit -- every check is on data
- One road (Q12): fit -- Claude Code and Codex, Windows and Linux go one way; ssh alone is left out by the ruling F5, with the road by the person's rewrite
- probe: none -- a plan gate, no new behaviour

## Findings

Severity: "blocks" = before the node is dispatched. The rest are folded in the same round.

**F1, N1 item 6, blocks. The rates tag changes with the checkout.** `band.rates_tag` holds the path and mtime of the module and the mtime of the table. Run on the main checkout and three linked worktrees: four different tags, one sha256 of the bytes of table and module. A close in a worktree, then a press on the board, then a second project with the same module: each makes every conversation stale and reads all 4239 files, minutes each time. F3 (a) is lost. Also: a module that fails once leaves a null bucket in the cache for good.

**F2, N1 tests, blocks.** The marker test puts one marker word in an agent's name and asks that no file of `own/` holds it. A single word matches `[\w:.-]{1,64}` and is written by the rule: the test is red on right code. The model's name comes from the transcript too, has no rule, and goes out in two columns.

**F3, N1 item 14 and N2, blocks.** `last` becomes tomorrow when a computer to the east has a row of that day. `spend.html::range` starts "month" from `last`: on the 31st, one such row makes the month begin on the 1st of the next one, and the whole month disappears from the page; the 30 and 90 day periods lose their first day.

**F4, N2 docs, fix before merge.** "the counts in `.forge/spend` of the home folder (numbers, ... no words)" is false: `state.json` there holds the titles (section 2). The bullet "conversations your host has deleted" of "What is not counted" becomes false as well.

**F5, N3 items 5 and 7, blocks. Counts sent to a public place.** The test of item 5 leaves the person's git config out, the push uses it. Run: setting = a private address; global config `url.<public>.insteadOf` = that address, then the same with `pushInsteadOf`. Both times the test said private, the push exited 0 and the counts stood in the public repository. Edge 17 looks only at the test's side. Also: item 5 comes before the count and two locks, up to 20 minutes and a full pass before the push; `-C root` on a project whose config holds an authorization header (a CI checkout writes one) and a login in `.netrc` both answered 0 for a private repository, so the person is told it is public.

**F6, N3 item 10, blocks. A branch of the person is written on.** Run on a repository with a branch `spend` holding `src/app.py`: our commit landed on top of it, and `src` became a folder in `shared/`, so a "device". `spend` is an ordinary name for a feature branch.

**F7, N3 item 7, blocks. A new repository in the setting.** The clone is shallow. Run: the first send to the new empty repository was refused, `shallow update not allowed`, in every round; section 2 promises that all files are sent again. With `.git` removed first it passed. "The clone starts from nothing" does not say this.

**F8, N3 items 3 and 7, blocks. Device names that differ by case.** Run on Windows: `Laptop` had sent, then `laptop` sent. `git add -- laptop` took nothing, `commit` exited 1, `push` exited 0, and none of the second computer's counts was in the branch. A reserved name (`aux`) from Linux stops `reset` on Windows for all.

**F9, N3 items 1 and 2, blocks. The time-out does not end a run on Windows.** `subprocess.run` waits after the kill until every grandchild closes the pipes. Run through `journal.git_rc`, time-out 5 s, a server that never answers: still running after 70 s; with `lowSpeedTime=30`: 30 s. A login helper that hangs 40 s: back after 41 s, the low-speed limit does not help. A helper that waits for a window holds `share.lock` for ever. `child.feed` has the bounded form (6 s in the same trial).

**F10, N3 tests, blocks: the builder must ask.** A bare repository on a path always answers without a login, so with the real test of item 5 the S2 test, the race and the clone table all end in "public". Only the address rule is said to be replaced.

**F11, N3 items 3, 7, 9, blocks.** (a) After a push that landed but whose answer was lost, the next round has nothing to commit; `commit` exits 1, which item 9 reads as a fault. (b) A global ignore of `*.json` left the commit empty; `init.defaultObjectFormat=sha256` and `push.gpgSign=true` had each push refused. (c) A local fault that stays has no line in the table. (d) git's words have several lines, the refusal promises one. (e) `last-run.json::tried` has a writer and no reader.

**F12, N4 item 1, fix before merge.** The run of 1800 s has F9's fault: `running` stays true and every press starts nothing until the child ends.

**F13, N5 tests, fix before merge.** 20 test lines for 15 code lines break forge/TESTING.md item 5 on a branch of its own.

**F14, N1 and N3, fix before merge.** forge/TESTING.md item 2: a table is refused for a function not listed there. `sound`, `choose` and the verdict on the public test's answer are pure and need their lines; no node names the file. N3's tests hold about 14 rounds; a round on a path repository took 1.45 s here, so about 20 s against 10 s for a new file (estimate from that one figure).

**F15, N3 docs, fix before merge.** forge/docs/README.md says that code stops a push to another address than `origin` without the owner's line. The counts go elsewhere, past that hook by design.

**F16, small, fix before merge.** N1 item 7 keeps old counts but not the old reply ids: a fork read later counts those replies twice. N3: `at_session_start` "imports neither `spend` nor `band`", but `memory.py`, which writes `last-run.json`, imports `band`.

Volume on one branch: code 620 (55 of them template and labels), tests 500, both the draft's estimates; branch w/t-11567ZSB adds neither. It holds. Weakest rows, to cut first: "a commit works with no user name", "a held `run.lock`".

## Replacement texts

**R1 (F1), replaces N1 item 6:**
> 6. The rates tag is the sha256 of the bytes of the rates table and of the price module's file, never a path or a time, so two checkouts with one table have one tag. It makes a conversation stale only when this run has a price module and the tag differs, or when a row of its file has a null bucket and this run has a price module. A run without one never throws away buckets another project's module named. `band.rates_tag` stays as it is for the band.

**R2 (F2), replaces the first sentence of the paragraph "An agent's name comes from a transcript" of section 2:**
> The names of agents and models come from a transcript. An agent that does not match `[\w:.-]{1,64}` is written `subagent`; a model that does not match `[\w:.@/\[\]-]{1,100}` is written `unknown`, before its bucket is asked. A name of that form is sent as it is.

**R3 (F2), replaces the S3 test of N1:**
> - test: a transcript with one marker word in the title, prompt, reply, tool input and file name read, and with an agent's and a model's name of two words, one of them the marker: no file of `own/` holds the word (S3)

**R4 (F3), replaces N1 item 14:**
> 14. Titles come from the state. `last` of the page's data is today, as now.

**R5 (F3), added to N2 Build as item 6:**
> 6. In `range()` the period "all" ends at the later of `D.last` and the last of `D.days`; every other period ends at `D.last`. A row dated tomorrow, from a computer to the east, shows in "all" at once and in the others the next day.

**R6 (F4), replaces in N2's docs "it writes the page and the counts in ... no words) and asks the network for nothing":**
> it writes the page, and in `.forge/spend` of the home folder two things: the counts (numbers, model, agent and folder names, session ids), which are all that can ever be sent, and a state file with titles and paths, which never leaves the computer; it asks the network for nothing; the bullet on conversations your host has deleted says "that were never read before"

**R7 (F9), replaces N3 items 1 and 2; N3's owns gain forge/tools/child.py:**
> 1. `git_rc(root, args, timeout=30, ok=(0,), env=None)`: `env` is laid over the cleaned environment. At the time-out it ends the child and waits for its output at most 5 s more, by the code of `child.feed`, which both then share: on Windows `subprocess.run` would wait until every grandchild ends. `child.run_child` gets a last parameter `err=subprocess.DEVNULL` (N4 passes `subprocess.STDOUT`). Other callers change in nothing else.
> 2. Every git call here goes through `git_rc` with `GIT_TERMINAL_PROMPT=0`, `GIT_ASKPASS=""`, `GCM_INTERACTIVE=never`, `LC_ALL=C`. A network call gets `-c http.lowSpeedLimit=1000 -c http.lowSpeedTime=30 -c push.gpgSign=false` and a time-out of 120 s. A local call gets `GIT_CONFIG_GLOBAL=<os.devnull>` and `GIT_CONFIG_NOSYSTEM=1`: no ignore list, object format or signing of the person reaches the clone.

**R8 (F5), replaces N3 item 5:**
> 5. **Is it public**, as the first step of every round, under `share.lock`. (a) `git init` where `.git` is absent, then `config remote.spend.url <url>`; `remote get-url spend` and `remote get-url --push spend`, with the person's config, tell where git would really go. Each must be the setting's address, or an ssh address (`ssh://`, or `host:path` with no `://`) that ends in `/` or `:` and the setting's `<path>`; else refuse. (b) `git -c credential.helper= ls-remote <url> HEAD`, run in the home folder and never in a project, with `GIT_CONFIG_GLOBAL=<os.devnull>` and `HOME=<home>` added, so neither a stored header nor a `.netrc` login answers. Exit 0 (an empty answer too): public, refuse. An error that holds `could not read Username`: private or absent, go on. Anything else: cannot tell, refuse. (b) is the function `visible(url)`, the one the tests replace; what it makes of git's exit and words is the pure function `answer(code, words)`. N3's edge 2 then reads "refused before anything is fetched or a device's folder is written", and the test of a public repository asks for "no device folder in `shared/`".

**R9 (F5, F11), rows added to "What a person sees":**
> | git would go elsewhere | `your git settings send <url> to another address: nothing was sent. Look at url.*.insteadOf and pushInsteadOf in git config --global --list` | exit 3; the other address is not printed |
> | the branch is not ours | `the branch forge-spend of <url> holds other files: nothing was sent. Name another repository in <path>` | exit 3 |
> | a fault of the clone that stays | `git failed in <home>/shared (<git's words>)` | exit 3 |
>
> git's words are its lines joined by `; `.

**R10 (F6, F7, F8, F11), replaces N3 items 7, 9 and 10; `forge-spend` stands for the branch `spend` everywhere in section 5:**
> 7. A round, after item 5: `ls-remote <url> refs/heads/forge-spend` with the person's login. A line: `fetch --depth 1 <url> refs/heads/forge-spend`; every top entry of `ls-tree FETCH_HEAD` must be a folder that holds `device.json`, else refuse before anything is changed; then `reset -q --hard FETCH_HEAD`. No line: the first send; when the clone has a commit, its `.git` is removed and made anew, since a shallow clone cannot be pushed into an empty repository. Copy into `shared/<device>/` each file of `own/` whose bytes differ, write `device.json`, `add -A -f -- <device>`; when `diff --cached --quiet` exits 0 there is nothing to commit and that is no fault; else `commit -q -m counts`; `push <url> HEAD:refs/heads/forge-spend`. Never force, never merge, never delete a file of `shared/`.
> 9. The clone is disposable. A fault of a local git call, a stale `index.lock` included: remove `shared/.git` alone (`shutil.rmtree`, `onexc` clears the read-only bit), `git init`, start the round again once; then report.
> 10. A branch of its own, `forge-spend`: the repository can serve other private things (L-730SKE).

**R11 (F8), replaces the "device's name" line of N1's contract; in `setting.json` the key `device` keeps its form:**
> - A device's name is its folder's, always in lower case: on Windows two names that differ by case are one folder. This computer's is the setting's `device`, else `platform.node()`, with every character outside `[\w-]` made `-`, at most 40, lower-cased, else `computer`. A name Windows reserves (`con`, `prn`, `aux`, `nul`, `com1` to `com9`, `lpt1` to `lpt9`) gets `-pc` at its end.

**R12 (F10, F14), replaces the head line of N3's tests, and the clone table:**
> ### Tests (a bare repository in tmp_path; the tests replace the address rule and, but for the row of a public repository, `visible`, which would call every path public; no network; one world for the file, 10 s in all)
> - test, one clone in a row: dirty, with index.lock, with a cut HEAD, with no `.git`, then a second empty repository in the setting: each send lands, and a repository above the home stays untouched
> - test: a branch `forge-spend` with a file of the person's is refused and keeps its commit; a `pushInsteadOf` in the global config is refused; `Laptop` and `laptop` send into one folder

**R13 (F11), replaces the `last-run.json` row's last cell:** `{"sent": <UTC or null>, "why": ""}`

**R14 (F12), replaces in N4 item 1 "It starts one daemon thread that runs ... 1800 s":**
> It starts one daemon thread that calls `child.run_child` (its cap ends the wait on Windows too) with `[sys.executable, "-B", <forge>/tools/spend_share.py, "--root", ROOT, "--page"]`, `PYTHONIOENCODING=utf-8`, an empty text, the cap 1800 s and `err=subprocess.STDOUT`,

In N4 item 2 "stderr line" reads "line of the output".

**R15 (F13), replaces N5's tests:**
> Tests: `test_archive_note` takes the tool and its label as two more columns, with one row for `spend_share`; `test_archive_started_only_without_root` replaces both. At most 12 lines.

**R16 (F14), added to the owns of N1 and N3:** `forge/TESTING.md (lines "Layer-3 functions": spend_counts.sound, spend_counts.choose; in N3 spend_share.answer)`

**R17 (F15), added to N3's docs for README.md:**
> under "Where you decide", after the sentence on the pushed commit: "The token counts are apart from this: they go only to the private repository you name yourself ([token counts of several computers](spend-devices.md))."

**R18 (F16):** N1 item 7 ends "the old counts and reply ids stay and the new signature is noted". N3's last sentence on the start line ends "and does not import `spend`".

replacement texts: R1 to R18 re-read; not re-read: none. R7, R8 and R10 were run as one road (`e.py`, `f.py`) on: first send, second device, race, lost answer, new repository, a foreign branch, ignore list, sha256, signing, both rewrites, names by case, index.lock, no `.git`. Not run: the page, R1 to R6, R11 beyond the lower case, R14 to R18. Two of my first forms failed there and were corrected: ending the tree alone (the pipes stayed open past 20 s) and an ssh rule that refused a good address.

## What can be cut without losing a success measure

1. N3 item 9's own step for `index.lock`, `LANGUAGE=C` and the row of `-c` options on local calls (R7, R10 already do so); `tried` (R13).
2. N1 item 14's tomorrow rule (R4).
3. `form` in `device.json`: no rule reads it.
4. N4's key `spend.stopped`: `spend.failed` with the tool's last line says as much.
5. The key `t.devices.by`: the heading stands alone.

Not to be cut: `unread` (the only trace of a newer form), the tie by the later `at` (it gives a renamed computer its new name), the kept reply ids (forks).

## Spot-checks

- Facts: 4239 transcripts now against 4237 in the facts; 378 main ones, equal. Names: in 400 sampled files 6 models and 8 agents, none outside the patterns of R2; 378 session names, none outside the draft's.
- Section 5 as written, over loopback http with a login: the first send, a second device, the race (push refused `fetch first`, next round good), two first sends at once, dirty and MERGE_HEAD, a repository above untouched, a device dropped from the branch gone from the other clone: all as the draft says.
- `git_rc` drops GIT_*, takes no `env`: read. `os.devnull` as GIT_CONFIG_GLOBAL works on Windows: run. `could not read Username ... terminal prompts disabled`: run.
- Negative, "no other tree-ending helper": grep `taskkill|killpg|start_new_session` over forge/tools and forge/hooks; positive control: it finds child.py and archive.py.
- Base: the merge base of c9ed7b860 with origin/main is origin/main d9901b863: yes.
- Not tried: Linux (F9 off Windows is read in the standard library only), a real login manager, any address on the internet. A git host whose "internal" projects open to every signed-in user passes the test of item 5: one clause in spend-devices.md.

## Trail

- Read whole: everything under given (journal.py by its git and lock functions), ROLES.md "critic", siblings.md, band.py, child.py, docs/spend.md, TESTING.md. In part: archive.py, test_spend.py, test_start_tools.py, spend.html, docs/README.md, docs/board.md, docs/close.md, board files, session-handoff.
- The verdict of the other vendor on this draft was not opened.
- Runs, all in scratchpad/t-11568ZSB-1 (`road.py` with a.py to f.py, `hang.py`) and `t-11568ZSB-tags.py`. Lines that carry the findings:

```text
tags: 2df3c5bc34f8, 0003fc9e1884, 7cf24b992bd7, 432274caa2aa; content 17e555dff0ad four times
rewrite by insteadOf | pushInsteadOf: test 128 "could not read Username"; push 0; public mirror holds laptop/2026-12/s.json
netrc: 0, HOME emptied: 128; local header: 0
repository changed: [remote rejected] HEAD -> spend (shallow update not allowed)
our round on a person's branch: README.md, laptop/..., src/app.py
B named laptop: commit 1, push 0; tree: Laptop/2026-12/s1.json, Laptop/device.json
hang: time-out 5, no limit: STILL RUNNING after 70 s; lowSpeedTime=30: 30 s; login helper 40 s: 41 s; run_child: 6 s
```
