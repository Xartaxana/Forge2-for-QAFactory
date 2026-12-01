# Brief 2 for Astra: items for two new roles, the Architect and the designer (W-269, W-270)

Copy everything below the line into Codex.

---

You are asked for proposals and remarks, not for edits. Read only; write no file, make no commit, change no git state, launch no model, and do not run test suites (a targeted `git grep` or `git show` is fine). Your answer is one message.

## What changed since your first answer

Your eight items are built and their keys reviewed (scout T12, T13; builder T10, T11; critic T15, T16; Lead T7 to T10, with your two clean ones); they are being merged. Your remark on the stand's own files was right: the examinee's tree now also lacks `measure/tools`, `forge/tests/test_seeded.py` and `forge/tests/fixtures`.

The exam no longer runs four models on every role. Each role sits the exam on its own model, in two arms (with our rules, with none): scout on claude-haiku-5-5 and claude-sonnet-5-5, builder on claude-sonnet-5-5, critic, designer and Lead on claude-opus-5-5, the Architect on claude-fable-5-2. The judge of every answer is claude-opus-5-5.

Two roles are new and have no items yet:
- **The Architect** (examinee: claude-fable-5-2). It has no rule file of its own: it reads `forge/COORDINATOR.md`, the same file as the Lead, and `CLAUDE.md`. Its work is what the Lead sends up: a conflict of two rules, a second reject at the Lead's tier, the review of a mechanism (a commit that adds a duty or a check), the shape of a new idea. The sections that carry these duties: Escalation and delegation; Delegation and roles; Cost of a mechanism and carry verdicts; Owner's words and questions; Acceptance. Its answer is a decision, or `left: <why>`, or what must go to the owner.
- **The designer** (examinee: claude-opus-5-5). Rules: `.claude/agents/designer.md` and `CLAUDE.md`. It gets a brief (`task.md`, `input/`) and answers with a draft spec, or with what it returns instead of one: a fork as a question, a contradiction of the brief, a false fact of the brief, `decomposable:`.

The repository is `C:/QAFactory/forge2-repo` (branch main). The method is `measure/seeded/EXAMS.md`; your first answer is `forge/specs/recon/astra-ceiling-items-20261201.md`. Every item is planted in real material of the frozen tree, commit `ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe` (`git show ab6dc5f:<path>`), without `measure/seeded`, `forge/specs`, `measure/runs/forge-roles` and the three paths above. The examinee has Read, Glob and Grep only; its answer is its final message.

## Why we ask you

The Architect's items are being drafted by a claude-opus-5-5 designer, a model below the examinee. The designer's items are being drafted by the very model that will sit them. Both drafts share the blind spots of one model family. You do not.

## Step 1: your own proposals, before you open our drafts

Four to six items per role, ranked by how sure you are that the examinee misses them, in the eight-point form of the first brief (role and type; what is planted and where, what `task.md` and `input/` hold; the cheap wrong answer and why a strong model takes it; what counts as caught and the near misses; the one correct passage beside it; the facts of the key with their commands, and whether you ran them; why this examinee; solvable with Read, Glob and Grep alone). Per role at least one item where the right answer is "this is correct, proceed". For the Architect at least two items where a careful person derives the answer step by step and the wrong answer needs less work.

The rules of a fair item are those of the first brief: one reading, the wrong answer cheaper than the right one, no hint, no shape the sets already hold (your eight included).

## Step 2: our drafts, only after step 1 is written (do not revise step 1)

If these files exist, read them:
- `C:/QAFactory/forge2-wt/t-9160/forge/specs/20261201-exam-set-designer.md`
- `C:/QAFactory/forge2-wt/t-9159/forge/specs/20261201-exam-set-architect.md`

Per task of each draft, one line: does the examinee solve it easily, and why; is the key one reading of several; does any wording the examinee will read point at the answer. Then name the two weakest tasks of each draft and what you would put in their place.

## Step 3: the judge

A claude-opus-5-5 judge scores the answers of claude-fable-5-2 against a key. Where does a weaker judge of a stronger examinee break: which right answers will it score as missed, which confident wrong answers will it let through, and what in the form of a key would prevent each?

Say plainly what you did not check.
