# Brief: exams on a cloud host, five fixes (row F31; W-992EIN, W-989EIN)

Память: `memory.py find --ru "экзамен*облак" --en "cloud exam"`, 30.12.2026: W-784CWD, W-375 (superseded by W-841CWD), L-586NRG, L-139; none rules these five points.

## Task
Draft the spec of the five fixes ruled in row F31 of forge/specs/20261230-retro-sweep-decisions.md (read it in `git show main:`; the file of origin/main is older). Points 1 and 2 land before any exam on a cloud host. The evidence: measure/runs/forge-roles/positive-cloud-20261230/result.md on the branch of pull request 431 (copy: the path in `given`).

## Facts, measured by the Lead (origin/main eb1a91ee7 and later)
- `seeded.py` launches through `arm.py`: an arm's spec carries no `env` (only an `endpoints` row gives one), so `arm.run_cmd(..., env=None)` hands the process `HIO.genv()`: the parent's environment less the `GIT_` names. The judge, the version command and the family probe go the same way.
- `arm.py::SECRETISH` = GH_TOKEN, GITHUB_TOKEN, CLOUDSDK_AUTH_ACCESS_TOKEN; `arm_env(environ)` drops these and GIT_AIM by exact name and returns (env, dropped names); the factory roads call it (`harness_env`, the card run). `child_env` compares `unset` names without case.
- `copies_root` is read raw in `check_copies` and in `Exam.__init__`; the `repo` of `export` and of each arm's `source` in `git(src["repo"], ...)`. `arm.resolve(template)` resolves `{env:NAME|default}` (the default through expanduser), None when it cannot; `sessions_dir` uses it.
- The commits of `export`, `new` and `bare` stand in this repository, an ancestor of origin/main; only the row `old` names another repository.
- EXAMS.md section 10.5 stands under measure/seeded/, outside every byte ceiling of forge/budgets.json; plain and short all the same.
- `designer/T8` is the only task of set `positive` in the folder `designer`; the committed form of a one-task row is `canary`.
- Readers (`dispatch.py context --all --owns` of the five files): the list in the Lead's file ctx31.txt (`given`); changed names, hits outside specs, logs and runs: SECRETISH 2 files, arm_env 5, harness_env 4, run_cmd 5, check_source 3 (`git grep -i -c -F`).

## Edges the draft must decide
- The owner's computer runs as today: no value of `launch` moves the `launch` digest or any other fingerprint field unless that is the point; say which earlier rows stay reusable, by the code that compares them.
- A host where the harness itself signs in by a variable: only the names of SECRETISH go; a name that the sign-in needs is never dropped. The sign-in without them is measured on the cloud host, before the exam: the draft names the one command that measures it and what a failure looks like; no exam is run for it.
- A variable name in another case; a name unset; an `endpoints` row whose `env` and `unset` are given as well.
- The judge and the family probe: same drop or not, with the reason (they have no Read tool).
- A template that does not resolve, resolves to a relative path or into a repository: refused before the first launch, in words that name the way out.
- `repo` from a linked worktree and from a shallow clone; the row `old` on a host that lacks its repository: a step that does not name it must run.
- Other readers of `arms.yaml` that take `copies_root` or `repo` raw.

## Not wanted
No exam and no `claude` launch. No new command, registry or gate. No change of the sets `main` and `positive`. No raise of a ceiling. The wording of the roots is ruled by the Architect: hand it back as a fork with your recommendation, and write the draft on the recommended one.

## Done means
One draft, forge/specs/20261230-cloud-exam-fixes-spec.md: code pieces and tests, the exact new text of section 10.5 items 3 to 5, the set row `cloud-check`, owns, DoD commands, estimate of lines.
