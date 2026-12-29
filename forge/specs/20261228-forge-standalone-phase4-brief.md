# Brief to the designer: phase 4 of L-705ZSB, a result that is not code

By the Lead, 28.12.2026, session 3ddd721b. The goal document is `forge/specs/20261227-forge-standalone-plan.md` (in Russian:
"What the second project showed", "What changes", point 4 of "Phases"). The owner's words: W-873ZSB (results that are not code
enter 1.0.0), W-881ZSB, W-885ZSB (principles hold for a project of texts too), W-916SKE (a rule is worded by its reason, not by
citing her words). The draft goes to `forge/specs/20261228-forge-standalone-phase4-spec.md`, at most 16,000 bytes.

## What the person gets

A project whose result is a text (a page of a knowledge base, an answer, a review, a piece to publish) is led by the same
road as code: a task, a worker, a critic, an acceptance that can be checked later. Accepting a text means: this exact text
was read, by this page of the project it was judged, and each claim in it leads to its source. The project names its own
kinds of result and the page each is judged by; the forge names none.

The measure stands in phase 5, on one real task of the second project. This phase is shown on a scratch project: one page of
notes goes from the task to the acceptance, and a page with a claim that has no source is sent back.

## Measured, 28.12.2026, on a project started from the release built at e814e781b

One text task was carried through by hand: a page `notes/rye.md`, a page of judging `notes/RULES.md`, one source file.

- `dispatch.py new --role builder` with `--test "none -- a text"` and a DoD in words: issued, exit 0. The launch text tells
  the worker nothing of a text: no word on the page it is judged by or on sources; its `duties:` speak of runs and test rows.
- `dispatch.py new --role critic` over the text: issued, exit 0, equally silent.
- `ci.py --local` on the commit of the page: exit 0, ten rows green.
- `journal.py --event accept` with no `--run`: refused, `--run is required`. With `--run "git show w/<task>:notes/rye.md"`:
  written; the witness holds the command, exit 0, the text's tail and the head commit. So a text has a witness today, and
  nobody is told of it.
- So nothing in the tools stops a text task. What is missing is what the roles are told, and where a project names its kinds.
- Room in the rule files: `rules_worker` 49,994 of 50,000 bytes, `rules_coordinator` 63,185 of 63,187. A raise waits for the
  owner's word, and so does a cut of a rule.
- `forge/project/ROLES.md` holds the project's own lines for each role; `dispatch.py new` prints the section of the role that
  is sent, up to 6,000 bytes. `forge/project/project.json` holds the key `code` (paths of the product's code) and `docs_data`.
- The second project already has rules of its own for a text: a check of its base in ten points and a person's yes before an
  edit. It has no record that a result was accepted.

Память: `вид результата; приёмка текста; критик текста; источник` / `text result; kind of result; witness; source trail` --
found: nothing on this; L-415PKP's result kinds are the factory's launch texts.

## Rulings of the Lead (a ruling proved wrong is a finding)

1. **Words where they are met, not in the start files.** What the roles must know of a text comes at the moment a text task is
   sent or accepted. The two full rule files get at most a pointer, inside their ceilings and with no rule cut.
2. **The project names, the forge asks.** Kinds, their folders and the page each is judged by are data of the project. A
   project that names none works as today, and a task over a path no kind names is as today too.
3. **Minimum code.** The tools already carry a text. Code is worth writing only where it prints the right words at the right
   moment by the project's own data; whether that is needed at all, or a section of `ROLES.md` does it, is the draft's first
   fork, with its price in lines.
4. **Judgment stays with the role.** Code never says that a text is good, that a source supports a claim, or that a language
   is right. It may say that a page to judge by is named and exists.
5. **A person's yes** before a text goes outside or replaces a page the project guards is the project's own rule; the forge
   gives it a place, not a gate.
6. Every kind of source is allowed: a file, a page of the web, a book, a person's words with their date, an observation. What
   counts as enough is the project's.

## What the draft answers

- What the worker is told, what the critic is told, what the acceptor does and writes down: the ready texts, word for word,
  and where each stands. A text is small enough to be read whole by the acceptor: say when the critic is owed all the same.
- What stands in for a red-before test, for `similar:` and for the test budget when the result is a text.
- A mixed task: code and its page, a table of data, a picture. A text changed after its acceptance.
- A claim with no source; two sources that disagree; a source that is gone; a text in a language the critic reads poorly.
- What `forge/docs/road.md` and `roles.md` say of it afterwards, and what a new project's `ROLES.md` shows at the start.
- The nodes with their files, line counts and tests; the scratch run that proves the phase.
