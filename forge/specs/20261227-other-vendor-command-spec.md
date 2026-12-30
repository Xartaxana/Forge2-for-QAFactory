# Spec: the command of the other-vendor review (L-681YTF)

Written by the Lead (session bdf741ed) from the Architect's statement of 26.12.2026 (decision: section 8 of
`forge/archive/20261226-cross-vendor-critic-rule-draft.md`; the road: `.claude/skills/other-vendor/SKILL.md`, How one use
goes, steps 1 to 3, and its State line). One new tool, its test, its mechanism row. It replaces the hand work of steps
1 to 3 and the run record `measure/runs/20261226-cross-vendor-critic/run_codex_critic.py` as the road.

## What it does, in order

`python -B forge/tools/other_vendor.py --commit <rev> --spec <path> --task <file> --slug <slug> --scratch <folder>
--exe <word> [--exe <word> ...] --home <folder> [--input <file> ...] [--part <name>] [--unread <text>] [--model <id>]
[--out <folder>] [--root <checkout>]`

1. Reads its arguments and refuses a bad one (the list below) with exit 2, before anything is written anywhere.
2. Builds the given: creates `<scratch>`, unpacks `git archive --format=tar <sha>` of the root into it, writes the
   bytes of `--task` as `<scratch>/task.md`, copies each `--input` file to `<scratch>/input/<its base name>` (no
   `--input`: no `input/` folder), then in `<scratch>`: `git init`, `git config core.autocrlf false`,
   `git add -A -f`, one commit (the user name and e-mail given by `-c`, `commit.gpgsign=false`).
3. Checks the tree as the adapter will: `git status --porcelain --ignored` in `<scratch>` prints nothing, else exit 3
   (its first lines printed; the scratch folder is left and named; no session is spent).
4. Runs one session: `python -B measure/tools/codex_arm.py session --exe <each word> --home <home> --model <model>
   --effort medium --role-file <scratch>/.claude/agents/critic.md`, cwd `<scratch>`, no stdin, a wait of at most 2000 s
   (the adapter ends its own child at 1800 s). The adapter is called as it stands: its version pin
   (`codex_arm.py::PROVEN_VERSION`), its home check and its `read-only` sandbox word are its own and are not repeated
   or loosened here; no flag of this tool reaches the vendor's program except through `--exe`.
5. Writes the verdict and prints one JSON line (the price).

`<model>` is `--model`, else the `model` key of `<root>/.codex/agents/critic.toml`. `<root>` is `--root`, else the
checkout that holds the tool. `<sha>` is the full id `git rev-parse --verify <rev>^{commit}` prints in the root.

## The verdict file

`<root>/forge/specs/reviews/<YYYYMMDD>-<slug>-other-vendor-review.md`, the date in UTC, of the first session of the
step. One file a step; a later part is found by its slug (`*-<slug>-other-vendor-review.md`) whatever its date.

```
other-vendor review | model: <model> | reviewed: <sha> | sessions: <n> | parts not read: <none or the --unread text>
spec: <the --spec path>

## Part <name>

<the session's answer, its trailing newlines cut, one newline added>
```

- A first session writes the file with `sessions: 1`. `--part` defaults to `whole`; `--unread` to `none`.
- A later part (the file exists) needs `--part`: the same commit and model as the first line, a part name not yet in
  the file; it adds one to `sessions`, replaces `parts not read` when `--unread` is given, and appends its
  `## Part <name>` block at the end of the file. Everything else in the file stays byte for byte.
- A failed session (the adapter's exit is not 0, its line is not JSON or has no `result`, or the wait ran out) writes
  no part; when the file exists it adds one to `sessions` (a failed session is spent); it prints
  `other-vendor: session failed: exit <n>: <why>` on stderr and exits 4. A session that failed before the file
  existed is counted by the Lead by hand, in the skip line or in the first line.
- The Lead's marks go under the parts by hand; the tool never reads or writes them.

## The price

One JSON line on stdout, the same object written as `<out>/price.json` when `--out` is given: `exit` (the adapter's),
`wall_s`, `model_asked`, `verdict` (the file's root-relative path, or null), and from the adapter's `harness` object
`serving`, `responses`, `calls`, `effort`, `usage`, `limits`; `models_recorded` (the sorted keys of `modelUsage`);
`denials` (the length of `permission_denials`); on a failure `error` (the adapter's `error.why`, or the reason).
With `--out`, the adapter's call log (`harness.log`, when that file exists) is copied to `<out>/calls.jsonl`.

## Refusals of step 1 (exit 2, one line on stderr naming the argument; nothing is created)

- `--commit` is no commit of the root.
- `--spec` does not exist at that commit (`git cat-file -e <sha>:<path>`), or the task text does not hold the spec
  path as written (the session would not know its spec).
- `--task` is not a readable UTF-8 file, or is blank.
- The commit holds no `.claude/agents/critic.md`, or holds a top-level `task.md` or `input` (the tool would write over
  the reviewed work).
- `--slug` does not match `[a-z0-9]+(-[a-z0-9]+)*` or is longer than 60 characters.
- `--scratch` exists and is not an empty folder, or lies inside the root's work tree.
- `--out` exists and is not an empty folder, or lies inside `<scratch>` (the adapter refuses an unclean tree only
  after the session is spent).
- `--home` is not a folder. No `--exe`.
- An `--input` is not a file, or two have one base name.
- No `--model` and no readable `model` in `.codex/agents/critic.toml`.
- `--part` or `--unread` holds a newline or `|`, or `--part` is longer than 80 characters.
- The verdict file of the slug exists and: no `--part`; its first line is not of the form above; its commit or model
  differ; the part name is in it already. Two files match the slug.
- An empty value of any flag but `--exe` (an empty `--part` or `--unread` would break a heading or the first line).

Settled after the builder's first round (t-11134VTL), the Lead's word on its four silent edges:

- A verdict file matches a slug only as eight digits, `-`, the slug, `-other-vendor-review.md`: slug `b` never finds the
  file of slug `a-b`.
- A flag given twice: the last value wins (`--exe` and `--input` collect). An `--exe` word that starts with `-` is
  written `--exe=-x`.
- A failed session still prints the price line, `verdict` null and no harness keys; when the wait ran out `exit` is
  null and stderr says `exit none`.
- `--root`, `--scratch` and `--home` are made absolute before use: the adapter runs with the scratch folder as its cwd.
  An `--exe` word is passed as written, so a program path is given absolute.
- `git archive` runs with `core.autocrlf=false` and `core.eol=lf`: the person's config never rewrites the reviewed bytes.

Added on a live case (the Architect's session, 27.12.2026 00:39Z: the adapter ended a full review with exit 17, a proof
of the exam that failed, and gave no result; the answer stood in the vendor's session file and was recovered by hand):

- A failed session is not dropped silently. The tool lists `<home>/sessions/*/*/*/rollout-*.jsonl` before the launch
  and after it; the files that are new are named, oldest first, on stderr after the failure line
  (`other-vendor: the session's file, if it ran: <path>`, one line a file) and in the price line as `session_files`
  (a list, empty when none appeared). The tool reads none of them and copies none: the vendor's record format is the
  adapter's, and its prompt texts never enter git. The Lead recovers the answer by hand and saves it as a part marked
  `unproved: exit <n>` in its heading line; the adapter's proofs are not loosened here.
- A neighbour's session in the same home may be among the new files (the exam shares the home); the line says
  "if it ran" for that reason.

Added by the code review t-11137VTL (`forge/archive/reviews/20261227-other-vendor-command-code-review.md`, `blocker`,
failure class spec: this text was silent on a write that fails after the session and on two runs of one slug):

- Exit 5: the session ran and its part could not be written (the file changed, was held, or was created by another
  run). The part stands in `<scratch>/other-vendor-answer.md`, named on stderr; the price line has `verdict` null and
  `error`, and `session_files` with the one file the adapter named; it is printed before the answer is kept, so it
  survives a full disk. The Lead adds the part and counts the session by hand.
- The first part is created exclusively (never over a file another run wrote since the check); a later part and the
  count of a failed session replace the file whole, through a temporary file beside it, or not at all.
- Also refused with exit 2: `--root` that is not the top folder of a checkout; `--scratch` or `--out` inside `--home`
  (the adapter refuses every later session on a foreign file there); a blank `--part` or `--unread`; a `--model` that
  is blank or holds a newline or `|`; a top-level `task.md` or `input` in any letter case; a commit whose top level
  cannot be listed.
- In Children, "the one sha" reads "the one sha and the names of the commit's top level".
- The adapter's stderr is passed through to the caller's: a crash with no JSON line keeps its reason.
- A failed write of `--out` after the part is written is one stderr line, the exit stays 0.
- The git cap of the build is 900 s (measured by the critic on this repository of 10,372 files: `git add -A -f` 118 s,
  the whole build about 235 s); the tree's commit runs with `--no-verify`.

## Children

Every child (git in the root, git in the scratch folder, the adapter) gets an environment with every `GIT_*` variable
removed: an inherited `GIT_DIR` of a hook would make `git init` and `git add` in the scratch folder write into the
checkout. Git output is read as bytes and compared or decoded as UTF-8 with replacement; no output is parsed beyond
"empty or not" and the one sha. Paths are passed as arguments, never through a shell.

## Exits

0 a part was written; 2 a refused argument, nothing written; 3 the built tree is not clean or could not be built
(the scratch folder left and named); 4 the session failed; 5 the session ran and its part could not be written
(Settled, Exit 5).

## Not here

No diff building (the Lead attaches a diff's output by `--input`), no dispatch text, no journal line, no marks, no
skip line, no look into the home (`paused.json` is the adapter's), no removal of the scratch folder, no machine path
in the code (the program and the home are arguments).

Added by the re-review t-11143VTL (`forge/archive/reviews/20261227-other-vendor-command-fix-review.md`, `fit_with_fixes`):

- The first part too is written whole or not at all: the file is created empty, exclusively, and filled through the
  temporary file. A write cut short leaves an empty file, which the next run of the slug refuses by its first line.
