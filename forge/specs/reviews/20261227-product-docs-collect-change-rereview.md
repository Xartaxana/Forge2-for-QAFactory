# Re-review t-11154ERL: product docs, the collect change

Reviewed: 421e8e2a over 38037db5 on `w/t-11152ERL`, the fix of F1 to F4 only.

## Verdict lines

- overall: fit -- the four prescribed texts stand exactly, are true of the code and read well in place; 0 blocking
- factory/README.md: fit -- F1, F2, F3
- factory/docs/free-request.md: fit -- F4
- F1: fixed
- F2: fixed
- F3: fixed
- F4: fixed
- anything else changed: no -- applying the four replacements to both pages of 38037db5 gives the pages of 421e8e2a exactly; two files, four lines
- E1 character for character: fit -- the same comparison
- E2 true, and reads as English in place: fit -- see Spot-checks; no doubled word or lost separator, the table row keeps its 3 pipes
- E3 the two pages agree: fit -- same two triggers (absent, empty), same line `*`, same limit (files git already tracks). README adds that other text is kept; free-request.md does not say it, which is no contradiction
- E4 Cyrillic: fit -- 0 characters in both pages (control character found); CR: 0
- tests, code quality, architecture, VARIETY, one road, factory node, otherwise: not judged -- the diff is page text only
- class completeness: none -- START.md and craft-pages.yaml are filed in L-691ERL
- replacement texts: none
- probe: none -- page text only, no new behaviour

## Findings

None.

## Spot-checks

- F1: `pack.go::records` takes findings, words, paths, doubt and return, all under `collect/`; `pack` creates one file in `collect/pack/`; `words` rows carry the person's text. The qa-collect text has the same order: ask, unless the call already answers; record; pack.
- F2, F4: `collect.go::ignore` writes `*` when the file is absent or has 0 bytes and leaves anything else; `create` calls it before each record. `projectNumber` makes 26 letters and digits, so "random code" holds. Run in a scratch project with `collect words`:
  - absent: `*` written; only the tracked file listed
  - empty: the same
  - `# mine`: kept; the records listed as `??`
  - `*` with a tracked words file: `AM .light-factory/collect/words/20261227T021117Z-1-request.txt`
- F3: `emailRe` needs a dotted domain; stored result: `Mail [masked] or ann@localhost.` "each mail address the program recognises" holds.

## Trail

- Read: the first verdict and the fix diff, whole; collect.go (300-440), pack.go (60-260), craft-pages.yaml (qa-collect, long lines cut at 900 characters). RULES.md: not opened. README.md and free-request.md: the changed lines and their neighbours in the diff.
- `git diff 38037db5 421e8e2a` against the given diff file, `cmp`: same.
- Script taking the four texts from the first verdict: each old text found once, each new text found once; `README exact True free exact True`; `cyr 0 control 1 CR 0`; `pipes 3`.
- Program: the first review's build of 38037db5, not rebuilt; the fix changes no code (`git diff --stat` over factory/tools and factory/data: empty). Run in a copy of its project, `/tmp/claude-0/s/114005936746/scratchpad/t-11154ERL-1/p`.
- Reviewed tree after the runs: `git status --porcelain` printed nothing.
