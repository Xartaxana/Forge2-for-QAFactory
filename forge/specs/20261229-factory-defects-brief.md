# Brief: the factory's known defects and over-saying texts, settled one by one (29.12.2026)

Work-list records: L-690ERL, L-691ERL, L-696ERL, L-699DJU, L-701YTF. The owner's word of 29.12.2026: what is not done is taken now, in parallel with the running measured pass. Tree: branch `w/factory-texts`, cut from `origin/main` at 6822facf5.

## Goal
Every item of the five records ends with one verdict that holds on today's code, and every item that is worth it has a change a builder can write without a question. After the round the five records close.

## The items and where they were met
- `forge/specs/recon/20261227-factory-defects-met-by-docs.md`: items 1 to 32 (32 numbered lines).
- `forge/specs/recon/20261227-factory-capability-map.md`, section Observations: eight lines, here O1 to O8 in their order, and three more of the critic t-11153ERL, here O9 (START.md), O10 (qa-collect: git skips), O11 (qa-collect: words "as they are").
- `forge/specs/recon/20261227-board-sweep-bug-cards.md`: what a scout read on 27.12.2026. The story flow and the free request fixes have landed since; each item is read again on this tree.
- D-150DJU's three: D1 the comments of `factory/tools/free` that call a handed brief a launch, and the record kind `stage_session` read only to be skipped; D2 the key `command.status` of `factory/data/hosts/claude-code.yaml` read by no code; D3 the verb check of `factory/cmd/factory/verbs_test.go` that reads a quoted refusal beginning with the program's name as a command.
- T1 the sentence of `factory/craft/questions-to-person.md`; T2 `gate_return` of `factory/data/assignments.yaml`: `forge/specs/recon/20261227-docs-sweep-list.md`, row 63 and side finding 8.
- R1 L-701YTF: `forge/specs/20261227-free-request-fixes-architect-decisions.md`, the section after the plan critic's verdict; parts b and c are accepted as they are, part a is the item.

## Verdicts (ruled by the Lead)
- `gone`: does not hold on this tree; the place that shows it.
- `code`: a change of code or data. Only when one of these holds: a secret or private data gets out; the person's words, rows or files are lost with no word said; the program states something false to the person or the agent; it crashes. And the change is small (about 15 nonblank lines or fewer without tests); a larger one is a fork.
- `text`: the code is right enough and the sentence says more than it does: the sentence is made true, in the fewest words. A field, key or record kind that no code reads is removed with its text, unless a reader outside this repository could hold it (say who).
- `drop`: the harm is smaller than the cost of any change: the reason in one line, and the page of `factory/docs` that already tells the person, when one does.
No new command, option, file, dependency or gate. No second road for the same action. The factory stays light: when two changes serve, the one with less code.

## Rulings on known forks
- Item 7 (L-690ERL): a person's reply is treated as the request already is: a reply in which the secret check fires is refused before anything is written, with the same kind of words the request gets (what to do with the secret instead), and nothing of the value printed. The words are not masked and stored: they are kept verbatim or not at all. The install's `.gitignore` is a separate question: draft it only if leaving out `free/` and `requests/journal.jsonl` breaks no project that commits its requests on purpose; else a fork.
- T1 and T2 are changed now. They reach an agent, so they are proved by the live runs that follow the sixth pass; the spec says so.
- The running pass uses its own built package: nothing here changes it.

## Two parts, one writer per file
- Part A: `factory/tools/free/**`, `factory/tools/install/**`, `factory/tools/stop/**`, `factory/tools/record*`, `factory/tools/host_adapter/**`, `factory/cmd/factory/**`, `factory/data/assignments.yaml`, `factory/data/gate-rules.yaml`, `factory/data/hosts/**`, `factory/craft/**`. Items 1, 2, 3, 4, 5, 7, 20, 24, 25, 26, 30, 32; O1, O2, O5, O6, O7; D1, D2, D3; T1, T2; R1.
- Part B: `factory/tools/collect/**`, `factory/tools/knowledge/**`, `factory/tools/journal/**`, `factory/tools/dashboard/**`, the secret check, `factory/data/craft-pages.yaml`, `factory/data/knowledge-keys.yaml`, `factory/START.md`. Items 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 21, 22, 23, 27, 28, 29, 31; O3, O4, O8, O9, O10, O11.
- An item whose right change lies in the other part's files: the verdict stays with its part, the change is written as a line for the other part under `for the other part`.
- Pages of `factory/docs` that state the behaviour changed are named per item with the sentence to change; the parts are built one after another, so both may name one page.

## Rulings on the two drafts (the Lead, 29.12.2026)
Specs: `forge/specs/20261229-factory-defects-a-spec.md`, `forge/specs/20261229-factory-defects-b-spec.md`.
- F1 of part A: (a), the install's `.gitignore` stays as it is.
- Q1 of part B: (a), the bare name stays refused. Q2: `since` stays, `default` goes.
- The finding of part B on `collect words` (the AWS variable's name masked, the value after a blank kept) concerns a file that leaves the project: one run on an invented value decides it; when it holds, it is node B9, by the widening the draft names.
- T2's sentence and the return of a part's check (`part_check_return`): the same class, settled in this round; the plan critic says whether that return is also the only one and gives the words.
- "under the work root" of `ask.go::banPart` becomes "under the work folder" where the row says so: part of N6.
- Two builders, one after the other: part A, then part B on part A's accepted branch.
