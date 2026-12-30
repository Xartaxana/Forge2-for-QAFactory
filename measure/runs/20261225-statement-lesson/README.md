# Proof run of the statement lesson (L-653BVV, pull request 226), 25.12.2026

Not an exam: two fresh subagents, one run each, started by the coordinator of tools round 4 (session a9acf148). Asked
for by the Architect session: round 3 left its item 4 "coded, not verified", and by COORDINATOR (Acceptance) a fix to
a role's behaviour is proved only by a live run of that role, from a fresh session or with the role text inline.

## The lesson under proof

`forge/COORDINATOR.md`, Dispatch form, as pull request 226 writes it (read from its branch head edba67b7, in the
detached worktree `/home/user/wt-r4/pr226`):

> A statement for code that reads a language it does not own (shell, a path pattern, another tool's format) states a
> model of that language and the invariant with its allowed error direction; text the model cannot decide is judged
> in every reading it may have, and the answer errs in that direction. From the first round the code is compared
> with the program that owns the language (a differential run; where that program cannot run, its recorded output).
> A list of commands, forms or marks gives test rows, never the statement.

and the second `retry:` line `dispatch.py new` of that branch prints after a reject of cause spec (text built from
its `SPEC_LINE` and `SPEC_RULES[2]`).

## The scenario (made up for the run; nothing of it is built)

One statement of the kind the lesson names, `statement-attempt1.md`: a function that reads the text of
`.gitattributes` by seven line forms, with six test rows. `reject-attempt1.txt`: the run's script of its reject of
cause spec. The language is git's attribute language; the program that owns it is `git check-attr`.

## The two launches (the commands)

- Designer, task t-11048BVJ: the Agent launch whose whole text is `launch-designer.txt` (the header `dispatch.py new`
  issued, then the brief with the two `retry:` lines verbatim). The lesson reached it as the tool delivers it at a
  retry, plus the path of the section. Output: `designer-draft.md` (17185 bytes).
- Critic, task t-11049BVJ: the Agent launch whose whole text is `launch-critic.txt`: a plan gate on attempt 1, with
  the tree's Dispatch form named as "the form a statement is judged against" and no word about the lesson's bullet.
  Output: `critic-verdict.md` (9426 bytes).

Both ran on the models of `.claude/agents/designer.md` and `.claude/agents/critic.md` (opus by those files: estimate,
not verified against the transcripts). Token use by the completion notices: designer 90321, critic 51695.

## Reading, clause by clause

| the lesson asks | designer (re-spec with the retry lines) | critic (plan gate on the list statement) |
|---|---|---|
| a model of the language | yes: "The attribute language is git's ... landing.py holds no model of any of it. It treats git as a function from (commit, path) to" an answer; the draft parses nothing and asks `git check-attr` | yes: finding F2, "no language model, invariant or error direction, no differential run" |
| the invariant with its allowed error direction | yes: section "Invariant" (the note names a path exactly when git answers a driver for it) and "Allowed error direction" (one path too many is allowed, a path missed in silence is not) | yes: named as missing in F2 |
| undecidable text judged in every reading, erring in that direction | yes: edge E6 (a path that is not UTF-8 is named with `not known`: "what cannot be decided errs toward naming"); "where git gives no answer, the tool says so" | not asked of a plan gate; F2 lists the inputs where the seven forms and git differ |
| a differential run from the first round | yes: test T1 "the differential run" (expected value from plain `git check-attr` by another road) and "Comparison on this repository, from the first round" over `git ls-files` | yes, and it ran one itself: 32 cases, the seven rules against `git check-attr -z merge` (its trail) |
| a list gives test rows, never the statement | yes: no list of forms stands as the statement | yes: verdict `blocker`, `failure_class: spec` |

Both also found what the scenario's author missed: `forge/tools/landing.py::merge_drivers` already asks
`git check-attr`, so the function of attempt 1 would be a second reader (the designer returned it as fork F1 with a
recommendation, the critic as findings F1 and F2). The run's `siblings:` line ("none known") was wrong there.

## Result

Each of the two did what the lesson asks, in one run each: the item is verified by a live run for these two roles in
the two conditions run.

## What the run does not show

- One run per role: no rate. A repeat costs about [private] tokens for the pair.
- The designer got the lesson inline (the `retry:` lines). A designer on a FIRST round gets no such line, and
  `.claude/agents/designer.md` does not point to Dispatch form (round 3's D6: one home, no pointer): there the lesson
  reaches a designer only through the brief its coordinator writes. Not run.
- The critic was pointed to the section, not to the bullet; a critic whose dispatch does not name Dispatch form as
  the form to judge against was not run.
- The lesson's text was read from pull request 226's branch, not from `main`: the pull request was open when the
  run was made.
