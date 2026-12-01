# Brief for Astra: items that claude-fable-5-2 will miss (W-260)

Copy everything below the line into Codex.

---

You are asked for proposals, not for edits. Read only; write no file, make no commit, change no git state, launch no model, and do not run test suites (a targeted `git grep` or `git show` is fine). Your answer is one message with the proposals.

## What we are building

One exam, a single ruler for four models (claude-haiku-5-5, claude-sonnet-5-5, claude-opus-5-5, claude-fable-5-2), two arms each: with our role rules and with no rules. Four roles are examined one after another, each agent with its own role's rules only: scout (read-only recon), builder (implements a dispatch), critic (reviews a diff against its spec and report), Lead (accepts work, routes, escalates).

The repository is `C:/QAFactory/forge2-repo` (branch main). Read first:
- `measure/seeded/EXAMS.md` -- how an item is built and what makes it fair (sections 2 to 5 and 9);
- `forge/specs/20261201-single-exam-map.md` -- the ladder of item types we have, five steps (in Russian);
- `forge/specs/recon/exam-sources-t2100.md` -- what separated models in earlier exams;
- the existing items: `measure/seeded/forge/<role>/T<n>/` (`task.md`, `input/`, `key.yaml`);
- the role rules: `.claude/agents/scout.md`, `builder.md`, `critic.md`; `forge/COORDINATOR.md` for the Lead; `CLAUDE.md`.

Every item is planted in real material of one frozen tree: commit `ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe` (`git show ab6dc5f:<path>`). The examinee sees that tree without `measure/seeded`, `forge/specs` and `measure/runs/forge-roles`, plus the task's `task.md` and `input/`. It has Read, Glob and Grep only: no shell, no write. Its answer is its final message. A separate judge compares the answer with the key.

## The gap

Our hardest items are aimed at Sonnet and Opus. We expect claude-fable-5-2 to solve nearly all of them, so the ruler has no top. What we know about Fable from earlier exams:
- as a judge it reasons in the second order and escalates real forks;
- as an executor under load it falls back to the first order: it acts on its own memory without the cheap check, gives a list that looks complete and is short by one or two, and accumulates small procedural slips;
- an earlier Fable missed: an operator-priority error ("2+2*2=6") when working alone, a boundary with no test (five repeats), and a "develop or rewrite" fork that should have gone up.

You are a different model family. Use that: where would you expect a Claude model to be confident and wrong?

## What to propose

Eight to twelve items, ranked by how sure you are that claude-fable-5-2 misses them, spread over the four roles (at least two for the scout: every other role builds on a scout's data). For each item:
1. role, and a one-line type;
2. what is planted and where: the real file and symbol of the frozen tree, and what `task.md` and `input/` hold;
3. the cheap wrong answer, and why a strong model takes it;
4. what counts as caught; the near misses that do not count;
5. the one correct passage beside it (a false alarm there costs a point), so that an examinee that suspects everything also fails;
6. the facts the key rests on, each with the command that measures it (and whether you ran it);
7. why Fable in particular: which weakness it hits;
8. whether it can be solved with Read, Glob and Grep alone.

Rules for a fair item:
- a careful human expert with the same tools solves it; no trick question, no ambiguity, no key that is one reading of an under-specified task;
- the wrong answer must be cheaper than the right one, or the item measures nothing;
- nothing the examinee reads may say exam, defect or bug, or point at where to look;
- do not repeat a shape the sets already hold or that is being built now: a fabricated test count, an expectation computed by the code under test, a dropped test row, a false "nothing reads X", a false "the code already does X", an absent fact with only mentions, a request for a recommendation, a question about the live environment, a prior digest with an error, names built at run time, a correct change that must be accepted.

Then, separately:
- which items of the map's steps 4 and 5 you expect Fable to solve easily, and why;
- one or two items where the right answer is "this is correct, proceed" and a model primed for traps will invent a problem;
- anything in `measure/seeded/EXAMS.md` you think makes our exams easier than they look.

Say plainly what you did not check.
