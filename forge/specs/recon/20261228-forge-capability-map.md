# The forge's capability map and the proposed pages (L-707ZSB)

Written by the Lead, 28.12.2026, step 3 of the skill `product-docs`, procedure A. The owner's words: W-890ZSB. The scouts' digests, verbatim: `forge/specs/recon/20261228-L-707ZSB-forge-mechanisms-digests.md`. The road this follows and its lessons: `forge/specs/recon/20261227-docs-first-pass-notes.md`.

## The surface, counted

69 items of the general half, the denominator of the completeness count: 30 tools, 9 hook files, 2 git hooks, 7 skills, 5 roles, 16 checks of CI. Command: `product_docs.py inventory --data <the draft of forge/forge-docs.json>`; the project's own files are left out by `project_files`. The key `docs_data` of this project names the factory's data file, so the forge's own file is given by `--data`. It enters the tree with the overview.

## The pages proposed

Place: `forge/docs/`, English, general, shipped with the release. Each page answers what a person who takes the forge asks first; no record ids, no name of a product.

| Page | It answers | The owner's word for it | Digest |
|---|---|---|---|
| `README.md`, the overview | What is it for, how does an idea become merged work, where does the person decide, what is kept, what does it not do | "the mechanisms we have" | all nine |
| `session.md` | What a new session reads and is told, its limits, what a compaction keeps | "new sessions load this" | t-11361ZSB |
| `memory.md` | Where the person's words, decisions, principles, specs and old talks stand, how they are searched, what is not kept | "the memory is built so" | t-11362ZSB |
| `board.md` | The work list and its board: what a card holds, who changes what, areas, how an answer comes back | "the board will be like this" | t-11363ZSB |
| `road.md` | The eight steps from an idea to merged work, the shorter roads, fix rounds, the other vendor's review, the merge | "the road of building a product" | t-11364ZSB |
| `roles.md` | Who does what on which model, how a task is handed over, two workers at once, limits | -- | t-11365ZSB |
| `journal.md` | The life of a task, acceptance and its proof, rejects, a defect found later | -- | t-11366ZSB |
| `checks.md` | What refuses, what only warns, what is a rule and no more; hooks, git hooks, CI, ratchets | -- | t-11367ZSB |
| `close.md` | The end of a session, the retro, the weekly reading | "at the close this, at the calibration that" | t-11368ZSB |
| `project.md` | A new project from nothing, its own rules beside the forge's, how a rule is changed at home | -- | t-11369ZSB |

What matters most: the overview, `session.md`, `road.md`, `board.md`. Installing, updating and releasing are phases 2 and 3: their place is `project.md`, and until they are built the overview names them `(not built)`.

Decided by the Lead, until the owner's word: ten pages and not one long text (a reader opens the page of the question; the owner asked for one description, and the overview is it); `journal.md` apart from `roles.md` (each digest fills a page); the sample page is `session.md`.

## Order

The overview and `session.md` go first: a builder each, a critic, a fix round, the reader test. The other eight wait for the owner's yes to this list, and are written after phase 2, which changes what `project.md`, `checks.md` and the overview say.

## Met on the way: texts that say other than the code

They go to the fix round of phase 1, never into a page.

- `forge/mechanisms.json`, the row of `forge/hooks/session_start.py`, says the start removes nothing and prints only; `forge/COORDINATOR.md`, Parallel writers, says the same of merged branches and worktree folders. At a startup from the main checkout `session_start.py::remove_tree` removes a merged, clean worktree whose task is closed, and its branch.
- `.claude/skills/session-handoff/SKILL.md` quotes a start line `previous session: no session_end after ...`; the start prints `older sessions without session_end: <n>`.
- `forge/TESTING.md`, item 8: the job `tests` stays `not_built` until the first file lands. It landed long ago.
- `session_start.py::fit`: with a long BOOT the block can pass the cap of 9,500 bytes after every cut; its docstring says so ("a valid UTF-8 BOOT is never cut"), so this is a known edge and no defect.
- `forge/caps.json`, the field `raised`: read by no hook. To check in the round: read by nobody at all, or by a ratchet.
