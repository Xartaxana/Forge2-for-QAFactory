# Review: the rule that a cloud session may open the private repository (commit 330a2da77, task t-11786EIN)

Verdict: **blocker** (failure_class: capability). The road and the permission are right. F1 blocks: the commit turns the CI row `words` red. F2 to F5 are fixed in the same round.

## Verdict lines

- forge/CLOUD.md, new bullet: blocker -- states the word, but cites its id in a general file (F1) and has no case for a host with no setting (F3)
- forge/CLOUD.md, clause of the scheduled-task bullet: fit_with_fixes -- true to the word; one unmeasured step is not said (F5)
- session-handoff/SKILL.md, step 5: blocker -- states the word; F1, and it contradicts its own bullet on the chat report (F2)
- EXAMS.md 10.5 item 5: fit_with_fixes -- states the word; still bans addresses in general, which forge/CLOUD.md now forbids (F4)
- edge, a brief that forbids addresses in general: fit -- the skill says "whatever the brief says of addresses"; EXAMS item 5 allows the call
- edge, the address in a file, commit, pull request or message: fit_with_fixes -- all three passages forbid it; the skill also orders a line that can hold it into the chat (F2)
- edge, no setting or a refused call: fit_with_fixes -- kept in the skill and EXAMS item 4; the new bullet is silent (F3)
- edge, contradictions: fit_with_fixes -- F2, F4
- edge, a brief asked for more than the word gives: fit -- `asked` names both sends and "Да, можно" grants them; the ban on the address repeats older rules, only "message" is new (F2)
- order of events: fit -- attach, then send, then close; EXAMS item 4 attaches after a run step and before its send command, which agrees
- Q6 duplication: fit -- one road in three places, each with its own reader; the bullet points to step 5
- Q12 one road: fit_with_fixes -- the general page speaks for one project's owner (F1)
- Q7, Q8: n/a -- no code
- Tests: none, a text. The commit names no check run; `words.py check` would have shown F1.
- class completeness: walked the three passages, PAGES.md (both `add_repo` and send lines), spend_share.py ATTACH and its refusal texts, spend-devices.md. ATTACH: no clash. PAGES.md line on `talk_share.py send`: no clash, that tool prints no address by its head.

## Findings

**F1, blocks.** `.claude/skills/session-handoff/SKILL.md:52` and `forge/CLOUD.md:10` cite W-1001EIN. Both files ship in a forge release, and a general file cites no record (head of forge/rule-origins.md). `words.py check` exits 1 with exactly these two red lines; `forge_build.py build` has the same refusal (`uncited`, read, not run). In another person's install the bullet would also claim a yes that person never gave. Fix: texts A and B, and in forge/rule-origins.md:
- under `forge/CLOUD.md::Before the start`, before the line "The app refused a cloud": `- "A cloud session whose setting" (case: W-1001EIN)`
- under `session-handoff/SKILL.md::5. Background processes`, before the line "A process tree of this" or after it, in file order: `- "Run `python -B forge/tools/spend_share.py` in" (case: W-1001EIN)`

EXAMS.md is no general file: its citation stays.

**F2, fix before the push.** `SKILL.md:48-53`: on exit 3 the last line "goes into the report in the chat (it can name that repository)", yet the new sentence says the address goes into no message. `spend_share.py` puts the address into that line (UNKNOWN, SHUT, PUBLIC). Input: a refused `add_repo`. Result: the agent either prints the address or drops the line it owes. Fix: text B.

**F3, fix before the push.** `forge/CLOUD.md:10` has every brief say that the session attaches the repository, with no condition. On a host with no setting the session has an order it cannot carry out and no name to use. Fix: text A.

**F4, fix before the push.** `EXAMS.md:292`: "no key or address in any file, commit, pull request or message" is again a ban on addresses in general, with an exception in brackets, the form that `forge/CLOUD.md:10` forbids. Fix: text C.

**F5, fix before the push.** `forge/CLOUD.md:11` rests the text of a scheduled-task session on the send at its close, but no such session has made the call yet; L-760EIN keeps that check open. Fix: after "Not measured: " insert "whether the `add_repo` call opens the private repository to such a session, ".

Also in text A: the case quoted the brief as "no keys or addresses". I found no carrier of that quote in the repository; the report says the brief "forbids printing the setting's value". Text A drops the quotation marks.

## Replacement texts

A, the whole bullet `forge/CLOUD.md:10`:

> - A cloud session whose setting `~/.forge/spend/setting.json` names a private repository may open it: the owner put it there for this use. It attaches that repository with the host's `add_repo` tool, access push, and naming it in that call is the road. So a brief never forbids addresses in general: it says that the repository's address and any key go into no file, commit, pull request or message, and that the session, where that setting names a repository, attaches it before a command that sends there and before its close (`.claude/skills/session-handoff/SKILL.md`, step 5). No setting: nothing is attached. The call refused: the command is run all the same and its line is reported, as that step says. (case: 30.12.2026, a brief forbade keys and addresses; the cloud Lead read the call as forbidden, the prices of its 8 check runs were lost and its text was not sent)

B, `SKILL.md:48-53`, from "Exit not 0":

> Exit not 0: its last line goes into the report in the chat, with `<private repository>` in place of the address, never into a tracked file, and the close goes on.
> On a cloud host with that setting, first open the repository it names to the session with the `add_repo` tool, access push, no clone; refused: the command is run all the same and its line is reported. The owner's setting names the repository for this use, so naming it in that call is allowed whatever the brief says of addresses; its address still goes into no file, commit, pull request or message, the report in the chat included.

C, `EXAMS.md:292`, from "and says:" to "before each push":

> and says: no step beyond these; no key and no address of the private repository in any file, commit, pull request or message; the session attaches that repository by the `add_repo` call of item 4, which may name it (the owner's word W-1001EIN); the trap scan before each push

replacement texts: A, B, C, F1 origin lines, F5 re-read; not re-read: none. Walked on: setting present, no setting, call refused, a brief that bans addresses.

## Trail

- `git show 330a2da77` for the three files; the parent's item 5 ("no key or address in any file"). The three files equal the commit in the working tree (`git diff --stat 330a2da77`: empty).
- Read: record W-1001EIN (`asked`, `words`); report.md, "Not done" (exit 3; the rows end with the container); L-760EIN; EXAMS 10.5 items 3 to 5; forge/CLOUD.md and SKILL.md whole; PAGES.md by its lines on cloud and `add_repo`; ROLES.md, critic; spend_share.py messages; talk_share.py head; spend-devices.md, Cloud sessions.
- `python -B forge/tools/words.py check`: `general files: 188 read, 2 citations`, two red lines (the two of F1), exit 1.
- The quote: a search of forge, measure, logs/retro and logs/journal for "no keys or addresses" or "no key or address" found the new bullet and older texts of EXAMS item 5 only (these are the positive control).
- By the local refs the commit is on `main` and not on `origin/main` (1a5700ca5); no fetch was made. No CI run read.
- probe: none -- a text, no code behaviour.
- `~/.forge/spend/setting.json` was not opened; no address is written here.
