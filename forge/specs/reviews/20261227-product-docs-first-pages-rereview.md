# Re-review t-11149ERL: product docs, first pages

Reviewed head: f9534f6178, fix diff `d72044d0..f9534f6178 -- factory` (two files). Line numbers are those of this head.

## Verdict lines

- factory/README.md: blocker -- R1 (the third diagram places the answer after the person's reply; the new bullet on the same page and the code say the answer comes first). R2 does not block
- factory/docs/free-request.md: fit -- every fix applied and true
- overall: blocker -- one diagram fix; the other eleven findings are closed
- failure_class: spec -- the false arrow is the text the first verdict gave for F2; the builder applied it as written
- E1 findings applied: blocker -- F2 in part (R1); F1 and F3 to F12 applied
- E2 nothing outside the findings: fit -- every hunk maps to a finding (map below)
- E3 agreement: blocker -- R1; the other places named in the edge agree
- E4 Mermaid: blocker -- all four diagrams parse; one arrow is not true (R1)
- E5 generated block, verb test, Cyrillic: fit -- block equals the output of the program built at this head; test passes; 0 Cyrillic lines
- the three extra places (F3): fit -- all three true by `run.go::planLeft` and `run.go::deadEnd`, and by run
- tests: none in the fix diff; the existing verb test was rerun
- duplication and consistency: R1 is the only disagreement found between the two pages
- code quality, one road, factory node, VARIETY, architecture: not re-judged -- the fix diff holds page text only
- otherwise: a changed-files question alone, a list alone, both at once, a list closed, and a bad plan in each of the three modes were run; only the list cases do not fit the diagram (R1)
- class completeness: the claim of R1 was walked on both pages (bullets, tables, all four diagrams); it stands wrong only in README.md
- replacement texts: R1, R2 re-read, R1 also parsed; not re-read: none
- probe: none -- page text only, no new behaviour

## Findings F1 to F12

- F1 fixed: README.md:148
- F2 not fixed: `stop` and `retry` are now drawn apart, which was the finding, but the last step is still false: README.md:111-113 has the person answer the open questions and only then "You get the answer". See R1
- F3 fixed: README.md:30, free-request.md:98
- F4 fixed: README.md:26
- F5 fixed: README.md:86
- F6 fixed: README.md:23 and node R at README.md:43
- F7 fixed: README.md:143, free-request.md:120; the word "It" in the README is R2
- F8 fixed: README.md:82
- F9 fixed: README.md:53
- F10 fixed: README.md:85 and 30, free-request.md:98
- F11 fixed: free-request.md:59
- F12 fixed: free-request.md:169 ("the agents' log", as good as the given text), free-request.md:14, README.md:150

## The three extra changes on the free request page

- Row "The plan's form fails its gate again" (:111): true. A dead end with `retry` or `stop` comes only from form problems (`planLeft`); the other caller of `deadEnd` is the ceiling, which has its own row.
- Header "A plan whose form fails twice" (:149): true. By run, a plan bad twice ended `dead_end` in `live`, `stopped` in `comparison` and in `night`.
- Diagram label "the plan's form fails twice" (:71): true, same carrier.

## What the fix made false or contradictory

### R1. README.md:111-114, blocks: the answer comes with the open questions, not after them

The diagram reads: work finished -> you answer the open questions -> "nothing more to do" -> "You get the answer". README.md:86 says "you get the answer and, as one list, the questions the steps left open", and free-request.md:118 says "You get the whole answer first".

Code: the print for the list (`assignments.yaml`, `part_ask_list`, step 1) says "Give the person the whole answer now", and step 3 shows the questions. By run, that print came with the list; closing the list ended the request as `done`. A changed-files question alone is different: it comes before the answer. One node cannot hold both.

This also settles open point (c): `stop` at the list needs its own arrow.

Correct, in place of README.md:111 to 114 (the line with `ST` stays):

```
    RUN -->|"files changed outside the allowed places"| CH["You choose keep or undo"]
    CH --> RUN
    RUN -->|"work finished, questions left open"| OQ["You get the answer and the list of open questions"]
    OQ -->|"you answer all or some"| RUN
    OQ -->|"stop"| FIN
    RUN -->|"work finished, nothing to ask"| END["You get the answer"]
```

Traced on each kind:

- Changed files only: `keep` goes back to the run, which ends with the answer. `undo` with the file still changed asks again.
- List only: an answer hands out one more step; `stop` ends the request.
- Both at once: one print holds both, and both arrows hold.
- Neither: straight to the answer.

### R2. README.md:143, does not block: "It" (open point a)

Yes, it reads wrongly. After "without it, the request records that nothing was checked", the word "It" points to the request or to git.

Correct for the README: "That look needs git; without it, the request records that nothing was checked. The look does not see files that git ignores or files outside the repository."

On free-request.md:120 the sentence stays as it is. The two sentences before it are about "The check", so "It" can only mean the check.

## Open point (b): "For the rest you choose `keep` or `undo`"

No change needed. `changes.go::settled` leaves out a file already answered `keep` in this request, so it is not asked again; the choice for it was made. The sentence does not say the choice is asked each time. Only `undo` is said to bring git back, and that is right.

## Hunk map

- README.md: 23 F6; 26 F4; 30 F3 and F10; 43 F6; 53 F9; 82 F8; 85 F10; 86 F5; 107-114 F2; 143 F7; 148 F1; 150 F12.
- free-request.md: 14 F12; 59 F11; 71 F3; 98 F3 and F10; 111 F3; 120 F7; 149 F3; 169 F12.

## Not checked

- How the diagrams look when drawn: the Mermaid parser was run, not a renderer.
- F1's refusals of a request and of a knowledge row, and the masking in `factory collect`: the code was only searched, not run again; the first review holds the evidence.
- The CI run of the branch.

## Trail

- Read whole: the first review, both pages, the fix diff; `tools/free/run.go`, `changes.go`, `ask.go`, `next.go`, `state.go` (first lines of `run.go` and `ask.go` in part).
- Read in part: `free.go` (`resume`, `closeList`, `endRequest`), `tools/changes/changes.go::list`, `caller.go::SessionTicket`, `adapter.go::register`, `brief.go::slots`; the rows `free_execute`, `part_ask_list`, `part_ask_led`, `changes_question` of `assignments.yaml`.
- `git diff --quiet 0e5ad1ebe9 d72044d0 -- factory` -> no difference: the base is what the first review read.
- `go test ./cmd/factory -run Verb -count=1` -> `ok factory/cmd/factory 0.139s`
- usage lines of the block against the program built at this head -> no difference
- Cyrillic lines in both pages -> 0 and 0; a control line with one Cyrillic letter -> 1
- Mermaid 11 parser: README 1, 2, 3 and free-request 1 parse; the R1 text parses in the whole diagram; a broken control line gives `Parse error on line 3`.
- `run.sh` in `/tmp/claude-0/s/114005936746/scratchpad/t-11149ERL-1/` (a copy of the first review's scratch project, with its installed program):
  - changed file only: the question, no "whole answer now"; `undo` without undoing -> asked again; `keep` -> `state: done`
  - list and changed file: "whole answer now", then both questions; `keep` and an answer -> one more brief; then `state: done`
  - list closed with `stop` -> `state: done`
  - bad plan twice: `live` -> `dead_end`; `comparison` -> `stopped`; `night` -> `stopped`
- `git status --porcelain` before writing: the live session journal, and two untracked paths of the reader test that are not mine.
