# Plan review: phase 4, a result that is a text (t-11453ZSB, spec at 40f1eb2e5)

phase 4 spec: blocker -- the frame, the forks and the code size hold; five places in the texts and one in the code pass what must not pass, or lose the critic's rules
failure_class: spec
class completeness: axis 1 walked (role files, COORDINATOR, launch text, return print, skill, AGENTS.md); neighbours: every line of section 2 read as its role; every label one role writes traced to the role that reads it (F3)

I built N1 as written in a clone, built a release from it, started a project (`--chat-language ru`) and played builder, critic and acceptor on a rye page with two disagreeing sources, one claim wider than its source, one invented claim. The ready texts below ran there too.

## Findings

**F1, blocks. An invented fact passes by a label; a claim wider than its source passes the acceptor.** (Section 2, builder line 5, critic line 5, acceptance line 4; small choice "marked as the author's own may stay".) My page said "rye starter raises dough faster than wheat (author's conclusion)": nothing supports it, and every line lets it by. The acceptor sends back only a claim with no source; the wide one ("rye keeps four days", from one baker's kitchen) is nowhere his to return, and the critic is not told whether it blocks. Fix: T4, T8, T9, T14.

**F2, blocks. "A source nobody can open is none" contradicts the builder's line 3 and ruling 6 of the brief.** A person's word, an observation, a paper book are allowed to the builder and thrown out by the acceptor. It also decides what "counts as enough", which the page's own head leaves to the project. The builder's "whose only source is gone, is cut" does the same. Fix: T5, T15.

**F3, blocks. Labels are written and nobody reads them.** The acceptor is told only of `not opened:`. `no source:`, `disagree:`, `not judged:` and the critic's `read: <id>` have no reader; the critic is told that the acceptor settles a disagreement, the acceptor is not. Where the page names the winner (mine did) the critic's line still makes a finding of a correct text. Fix: T10, T11, T16, T18.

**F4, blocks. The two ids say accepted though nobody read that text.** Ran, three ways:
- the file on disk edited after the commit (hash `77aa3617`): accept written with `38b539e3`. The acceptor who read "the text in the task's tree" read another text;
- a task over a page that stood before, with no work done: accept written, exit 0. So "it fails until the text is committed" is true of a new file only, and the builder's DoD is green before he starts;
- a critic read id A, the fix made id B: no line compares them, and no line says who reads a text after its fixes.
Fix: T1, T12, T18, T20, T21. With T1's command the first case is refused (`the run exited 1`), nothing written; the clean text is accepted. That a text was read stays the acceptor's word: say so (T20, T23).

**F5, blocks. A folder with a space: the critic gets no rules, silently.** Section 6 reads a critic's `given` by `candidate`, which cuts at the first space. Given `моя база/рожь.md` of a named kind: the header printed, no `text result:` line, exit 0. An absolute path under `C:/Users/Ivan Petrov/` is cut in the same way (by the code, not run). `judge` tries the whole text first; so must this. Fix: C1.

**F6, before merge. "No page: go by the DoD" sends to a git command.** The DoD of a text task holds no demand; `--edges` does, and a critic has other `edges:` than the builder. Fix: T3, T7, C2.

**F7, before merge. A person's yes: "ask now" has no end.** No line says that the accept waits; COORDINATOR (Owner away) forbids a blocking question. Fix: T19.

**F8, before merge. The language is left out, and a held rule pulls the wrong way.** `CLAUDE.md`, shipped to every project: "Every release text is English with no Cyrillic". The skill covers "a piece to publish". A weaker model writes a Russian project's piece in English. Fix: T2, T6. That the rule does not mean a project's own texts is my reading; the Lead confirms it.

**F9, before merge. "Your own reading is the check" drops a held condition.** COORDINATOR, Acceptance: a skip is allowed "only to an acceptor above the executor's tier". And "else `capability`" wipes out `recon` and `tooling`. Fix: T13, T17.

**F10, before merge. A text the session wrote itself has no builder, so no return prints `acceptance`,** though line 6 of that section speaks of this case. Fix: T3b (ran: the accept on the critic's task works).

**F11, before merge. The pointer names no path.** `REQUIREMENTS` says "the skill text-result". The section 4 row on ceilings leans on the host listing skills; the repository has `.codex/` and no `.agents/`, so for Codex that is an estimate, not verified. Fix: C3.

**F12, before merge. Section 6 leaves three choices to the builder:**
- "the kind's own page aside" must mean equal to the page. Read by `related`, a builder who owns the folder `notes` gets nothing, against section 4;
- two kinds: a line each, the section once;
- `prepared` stands at complexity 18, limit 20. My four lines inside it gave 22 and a red `crap`; a new `noqa` in `journal.py` reddens `suppress`. Fix: C1.

**F13, before merge. The skill is a new duty with no detector named** (COORDINATOR, Cost of a mechanism); section 6 speaks only of the tools' rows. Its sibling `product-docs` has a row. Fix: a row in `forge/mechanisms.json`, detector `calibration check 6`, skip "printed by `new` and at a return".

**F14, small.** `_path` refuses `.`: a base whose pages stand at the root cannot be named whole. Say it (T22).

## Ready texts

Section 2, by the start of the line replaced. All under 200 bytes.

sending
- T1, for `--test`, two lines:
  - `` - `--test "none -- a text"`, `--dod "git diff --quiet HEAD -- <text> && git rev-parse HEAD:<text> main:<page>"`: red while the text is not committed. ``
  - `- In it a path with a space goes in double quotes, and a page that main does not have is left out.`
- T2: `` - `--edges`: for whom, in which language, what to cover, how long. The worker cannot guess these. ``
- T3: `` - A critic is given the text in the task's tree, the page, the sources, and the builder's list of claims and `edges:`. ``
- T3b, new: `` - A text you wrote yourself has no builder: send it to a critic, accept it on that task and read `acceptance` here, for no return prints it. ``

builder
- T4, for "A claim with no source, or": `` - A claim with no source goes, or the text says that it is your conclusion and from what; list it under `no source:`. A bare fact is no conclusion: it goes. ``
- T5, new: `- A source that is gone: write so beside it, with the day it was read, and list it there too. The page or the acceptor says whether it still counts.`
- T6, new: `` - Write in the language `edges:` names, else that of the texts beside it: the English of release texts in `CLAUDE.md` is not about the project's own. ``
- T6b, for "Put the source": `` - Put the source where the page says, else beside the claim. Hand back a list `claim -> source -> its words`: whoever checks you may be unable to open it. ``

critic
- T7: `` - You need the text, the page named above, the sources and the list of claims; ask for what is missing, or you judge by taste. No page: go by the builder's `edges:`, say so. ``
- T8: `- Open the source of each claim: does it say this, and as much as this? A claim wider than its source blocks: readers never notice it.`
- T9: `- A claim with no source blocks, unless the text calls it the author's conclusion and names from what. A bare fact called a conclusion blocks too.`
- T10: `- Sources that disagree while the text names one and the page gives no winner: a finding. The page or the acceptor settles it, not you.`
- T11, for both "A source you could not open" and "A language you read poorly": `` - What you cannot check (a source that does not open, a language you read poorly, a picture): `not judged: <what> -- <why>`, never `confirmed`. Judge the rest. ``

acceptance
- T12: `` - Read the whole text as committed, `git show HEAD:<text>` in the task's tree: the accept takes that, not the file on disk and not the hand-back. ``
- T13: `` - The cause is `spec` when the task or the page misled the worker, or the page changed meanwhile; the worker's own miss is `capability`. ``
- T14: `- Send back a claim wider than its source, and one with neither a source nor the words that it is a conclusion and from what.`
- T14b, for "Open every source": `` - Open every source, or those of each number, name, date, quote and of the conclusion. After a critic: those under `not judged:` and a few of your choice. ``
- T15, new: `` - A person's word, an observation, a book you cannot open are sources: the page says if they are enough. It is silent: take them, note `taken as cited: <what>`. ``
- T16, new: `` - Settle each line under `no source:`, `disagree:` and `not judged:` by the page, else yourself; the note says how. What you cannot judge, ask the person. ``
- T17, for "Else your own": `` - Else, when you rank above the writer, your own reading is the check: write `critic: none -- <why>`, so that the choice can be judged later. ``
- T18, for "A critic reads first" and "Also when the page", two lines:
  - `- A critic reads first when the page asks for one, when you wrote or reworded the text, when it leaves the project, or when money, health or law rests on it.`
  - `` - Its `read:` line names the id it read. Another id now: read `git diff <that id> HEAD:<text>`; a change its fixes did not ask for goes to a critic again. ``
- T19: `- Where the page asks for a person's yes, show this text and accept only after the yes, its name and day in the note. Till then the task stays open, other work goes on.`
- T20: `` - Accept with `--run "git diff --quiet HEAD -- <text> && git rev-parse HEAD:<text> main:<page>"`: the ids say which text was accepted, your note that it was read. ``
- T21, new: `` - A text that stood before passes that command untouched: where work was asked, `git diff main HEAD -- <text>` must show it. ``
- T21b, for "The note:": `` - The note: `read whole; sources <opened> of <all>; critic: <file, or none -- why>`. It holds 300 characters: what is longer goes in a file it names. ``
- T21c, for the last two lines: `` - The accept holds for that id alone. `git rev-parse main:<text>` gives another: accept today's text by a new task, reading `git diff <old id> main:<text>`. ``

`road.md`
- T22, after the example: ``A `path` is a folder or one file, never the whole repository.``
- T23, two sentences: `A claim leads to its source, or says that it is the author's conclusion and from what; else the text goes back.` and `The accept line keeps git's ids of the text and the page, so you can tell whether today's text is the accepted one; that it was read is the session's word.`

Code
- C1, section 6, instead of the lines in `prepared`:

```
def result_paths(a, rels, bases):
    """The paths a text's rules are looked up by: a builder's owns; a critic's given, read whole first as judge() reads it."""
    if a.role != "critic":
        return rels if a.role == "builder" else []
    raws = [entry(g)[0] for g in a.given]
    return [r for r in (rel_owns(bases, g if os.path.exists(os.path.join(a.root, g)) else candidate(g)[1]) for g in raws) if r]
```

  In `result_lines` the condition is `related(p, k["path"]) and NEW.sub("", p) != k["page"]`, and the section is printed once after all kinds. Test 1 gets a critic's row with a folder that holds a space.
- C2, the tail for a page not read: `` -- absent, not read: go by `edges:` and say so ``
- C3: ``- not judged by `new`: a result that is a text takes --test "none -- a text" and the --dod of .claude/skills/text-result/SKILL.md, sending``

replacement texts: T1-T23, C1-C3 re-read in place, corrected twice; not re-read: none. Run with C1: a relative and an absolute text, a text with prose after it, a folder and an absolute path with a space, a whole folder: each its line; the page alone, the page with a source, a scout: no line.

## What would go first

- builder, "Say in words what a picture shows": an editorial norm, the project's page (edge 3). Nothing of the forge's is lost.
- builder, "A number in a table is a claim": the critic takes every number anyway.
- critic, "A finding names the sentence": `critic.md` says it ("Back every finding").
- builder, last line: keep `- Commit last: the text is taken from the commit.`; a second self-check is lost.
- acceptance, "A person may edit freely", and three lines on one id: T21c.
- code: the absent or empty page, about 3 lines, for the worker meets it on opening; then the field `kind`, which is only printed. I would keep both.

With the fixes and these cuts the skill is 6,637 bytes against 5,544: the holes cost more than the cuts give.

## Plan-gate questions

- Q1, Q2 edges: not fit -- F4, F5, F12.
- Q3 seams: fit -- additive; after phase 3's N5; the key `lines` stands on `w/ph3`, not in main, as the spec says.
- Q4 class: F3 walked over all labels.
- Q5 tests: fit -- plan 30 test lines against about 36 code lines, the branch adds none yet; my build added 43 raw lines in `forge/tools`.
- Q6 duplication: fit -- `section`, `related`, `read_text` reused; none found: a second reader of kinds (grep `text-result|"results"` in the tools, control `text_lines`, 15 lines).
- Q7 code quality: F12.
- Q9 ratchets: no raise planned; `crap` and `suppress` as in F12.
- Q10 VARIETY: fit -- a task no kind names goes as today; a missing page is said, nothing blocks.
- Q11 judgment in code: fit -- none.
- Q12 one road: fit -- one key, one page; nothing in `factory/`.
- otherwise: fit -- a role not named gets no line (a scout: ran).
- Forks: F1 to F5 consistent with the evidence. The small choice "author's own may stay" is wrong as worded (F1).
- Readers: fit -- with the row in `GOOD` only the pinned `25 keys` was red.
- Edge 8, words of this repository only: none but F8's rule; `main` is asked for at the start.

## Spot-checks

- Section 7: `rev-parse` before the commit 128, after it 0; squash merge gives the accepted id: both reproduced. A Cyrillic path in double quotes: 0; in single quotes: 128 under cmd.
- "No secret row matches a git id": the witness was stored unwithheld.
- "Under 200 bytes": holds, the longest line aside from `description` is shorter.
- `refs.py check` with all texts in: green.

probe: none -- a plan gate

## Trail

Read: spec, brief, `builder.md`, `COORDINATOR.md`, `siblings.md`, `ROLES.md`, `road.md`, `roles.md`, `start_project.py` whole; `dispatch.py`, `journal.py`, `project.py`, `TESTING.md` in part; `w/ph3` by grep.
Ran, in the scratch folder: `forge_build.py build`, `start_project.py`, `dispatch.py new`, `journal.py` with accepts in the scratch project's own journal; `pytest` of the project, dispatch, journal, start and home tests: 606 passed, 1 failed (the pinned count), 15 errors in `test_home.py` that stand on 40f1eb2e5 too; with the fixes, four files: 472 passed; `ci.py --local --base-fallback main`: no failed row, `crap` not judged there for want of `coverage`.
Not done: no live model played the roles; I did. Codex's listing of skills. The other vendor's verdict was not opened.
