# Plan gate: node N3 of the product documentation tool, spec r2 (t-11183JZI, critic, 27.12.2026)

Reviewed: `forge/specs/20261227-product-docs-tool-spec.md` at bcb0b7b4, before any code. "Run" means scratch prototypes over the built tool: 6.4 whole, the escape, the rewriting step of 6.2, `files_of` of section 4.

## Verdict

- spec, node N3: blocker -- B1 and B2, a sentence each; the design stands
- failure_class: spec
- 6.1 escape: fit -- 6000 random cells and 66 chosen ones read back through pandoc unchanged, but for the named limits (F10)
- 6.2 `--write`: fit_with_fixes -- F5; no byte outside the marks changed in the run
- 6.3 live texts: fit_with_fixes -- F9; the row's numbers reproduce
- 6.4 `changes`: blocker -- B1; the dealing of commits is right; F1 to F4, F6, F7
- 6A.2 edges: blocker -- B2: the folder row fails under the algorithm of section 4
- Q1 fit to the ruling: fit_with_fixes -- F1
- Q2 silent points: fit_with_fixes -- F5, F8, F9
- Q3 seams: fit -- additive; N4's data file (w/t-11181JZI) read by the prototype: its map and its columns; `unpaged` by eye
- Q4 class completeness: blocker -- B2 is the open sibling of vendor F1
- Q5 test table: fit_with_fixes -- branch over main: 0 test and 0 code lines now, the plan 85 against 205 (the spec's estimate); no row to cut; F3
- Q6 duplication: fit_with_fixes -- F4
- Q7 quality: fit -- complexity today is `changes` 20, `blocks` 17, as 6A.3 says; the cut is sound
- Q9 ratchet raises: none
- Q10 architecture, VARIETY: blocker -- B2: an unknown reads as empty. No factory invariant is touched
- Q11 role's judgment in code: fit -- code counts and joins; the numbers gate nothing
- Q12 one road: fit -- product facts stay in data; write and compare share `wanted` and `split`
- factory node: fit -- nothing in `factory/` changes
- otherwise: fit_with_fixes -- tried: a merge of three parents (F7), a deleted page (F2), a map row with no page (F9), an id that is no text (F9), a driver outside the tree (F6), a glob with a star in the middle (B2)
- class completeness: B1 -- the other five git starts take no stdin. B2 -- walked: `**`, last-level star, middle star, literal path, absent folder; only the middle star is open. F2 -- cases b and c share the cause
- probe: none -- a plan gate, no code under review
- replacement texts: B1, B2, F1 to F9 re-read; B2 also run on seven patterns; not re-read: none

## Findings that block

**B1. 6.4, the empty tree: `git hash-object -t tree --stdin` "to no input" has no road that gives it no input.** The tool's git runner is `journal.git_text`, which passes no stdin, so git reads the caller's. Run with an open stdin: `timed out`; with text piped in: `fatal: refusing to create malformed object`. So from a person's terminal `changes` waits 30 s and exits 2, while pytest, whose stdin is empty, stays green.
Fix, in place of "is what `git hash-object -t tree --stdin` answers to no input": "is what `git hash-object -t tree /dev/null` answers (no stdin: `journal.git_text` hands on the caller's)". Run: 4b825dc6 here, 6ef19b41 in a SHA-256 repository. Git's own `pre-commit.sample` uses this form; Windows is an estimate, not verified.

**B2. Section 4, `files_of`: "else its first level" leaves the quiet empty list open.** Run as an ordinary user, `docs/shut` closed to it: `docs/**/*.md` refuses, `docs/*/*.md` returns `docs/open/b.md` and says nothing. That breaks 6A.2 ("a folder of a glob cannot be listed: exit 2") and section 7 ("never an empty list"). The sentence is also silent on a pattern with no wildcard (`README.md`, shipped): "the folder before the first of `*?[`" can be read as the file itself, and `os.walk` on a file is a refusal.
Fix: "Before it, for each pattern, `os.walk` from the folder that holds the first path part with one of `*?[` (with none of them: the folder that holds the file): all depths when the pattern holds `**`, else as many levels below that folder as `/` stands in the rest of the pattern; ...". Run on seven patterns: `docs/*/*.md` refuses naming `docs/shut`; `docs/*.md`, `docs/open/*.md` and an absent folder answer as today.

## Findings to fix before the merge

**F1. 6.4, "who follows it is good by c or d" is not always so.** Toy landing `M f8`: a code commit with `docs: q.md -- told`, then a commit that edits `q.md`; the same edit had reached the ref first by cherry-pick. The diff lacks the page, so case b says `names docs/q.md, not edited`. The ruling asks for the page "edited in the range" and names the DIFF only for counting; the spec chose the diff for both and did not say so. I would keep the diff: the other reading makes a page edited and then reverted a quiet good. Fix: add to the loud list "a page edit the ref already held, so the landing's diff lacks it", and write "who follows it is good by c or d, but for the loud cases below".

**F2. 6.4, cases b and c: a deleted page counts as edited, quietly.** Toy `M f7` changes mapped `src/b/b.go` and deletes its page `docs/q.md`: good. Fix, after the case table: "In b and c a page counts as edited only when it also stands on disk (`there`)."

**F3. 6A.4 test 2: the driver may never run.** In the toy, a driver that was reached changed the answer of one landing only, `M f3`, where both sides had changed one file; landings changed on one side answered the same with it and without. Such a test stays green with the settings missing. Fix, add: "The first and the third landing's branches are cut from one commit and change different lines of one mapped file, so the third is a real three-way merge; the driver is put into the repository's config after the merges are made."

**F4. 6.4, the five settings: reuse them.** They are the first ten elements of `landing.py::MERGE_TREE`; a typed copy drifts when a review pins a sixth; two reviews made the five. The import costs 24 ms after `dispatch` and brings `board` and `worklist`, once per `changes`. Do not slice the tuple. Fix: in `landing.py`, `PINNED = (<the five>)` and `MERGE_TREE = PINNED + ("merge-tree", ...)`, no behaviour changed; `landings` imports `landing` late and passes `*landing.PINNED`. `owns` of 6A.1 gains `forge/tools/landing.py` (that constant only), the DoD its test file, and the "Sibling reader" line of section 11 changes.

**F5. 6.2: two statements on an exit-2 run differ.** Step 1: "everything prints as without `--write`"; the last-line rule: with `--write` it ends in `<w> written`, absent only when a write failed. And `differs` ends in `door: product_docs.py blocks --write` even in a `--write` run that has just refused that page. Fix: "Last line of a `--write` run in which `ready_blocks` gave no code 2: ...; with a code 2 it is the line of 5.3"; and in 5.3: "the door is left out when the page has a mark problem: its door is the `line-<n>` finding".

**F6. 6.4, "the merge settings must not run in it" claims more than the command does.** `--attr-source` replaces the tree's attributes only. Run: a driver named in `.git/info/attributes` or in a user-wide attributes file still ran, its line stood in the log's output, and the clean merge `M f3` became a miss. `landing.py` states this limit; the spec does not. Fix: add `-c core.attributesFile=<os.devnull>` (run: closes the user-wide file) and the sentence "A driver named in `.git/info/attributes` still runs: a loud miss, or a foreign line among a commit's names."

**F7. 6.4, the merge of three parents: measured now.** Toy: mapped code edited in the octopus itself beside a commit with `docs: none` is good, as the spec allows. Git prints `diff: warning: Skipping remerge-diff for octopus merges.` on stdout, inside the record. Fix: replace "(estimate, not verified; ...)" by "(measured on 2.43; its warning line lands among that commit's names and matches no root; ...)".

**F8. Places a weaker builder would guess.**
- 6.4 step 3, `history(root, span, *form)`: the `-c` settings stand before `log` and the second span is two arguments; the signature holds neither, and the `--` that ends the call today is gone from the text. Fix: `history(root, before, form, span)`, `before` and `span` lists, `"--"` last.
- 6.4: with no landing there is no "oldest landing". Fix: "no landing: the second log is not run".
- 5.1, `sound` "compiles every pattern of the kind", against 5.3, `named` "which no block reads". Fix: "every pattern of the source; `named` stays with `check_named`".
- 6.4 and 6A.5, "six" git starts: `ratchets.root_of` starts one more when no `--root` is given. Fix: "six, and one more for the root when `--root` is not given"; in the `cost` row, "which starts git at most seven times".

**F9. Values with no answer.**
- 6.4 step 4: a map row with `"pages": []`. `owed` gives an empty list for its path, the same as for an unmapped one, while step 5 counts the landing and case e prints `no page edited: ` with nothing after it. Fix: "a map row with no page is exit 2: code that owes none stands in `code.unpaged`".
- 6.3: a live record whose id is a number breaks the `(<id>, <id>)` join, a traceback with exit 1. Fix: "an id that is no text is shown by `cell`".

**F10. 6.1, limits.** `$x$` and `:smile:` do change, as the spec says; `\$x\$` reads back right, so `$` may join the set. Optional.

## Seam and class notes: the named edges

- Case tables: 6.2 every row decided, F5 on the last line only. 6.3 decided but for F9. 6.4 a to e decided; the order holds on twelve toy landings, F2 aside. 6A.2 all but B2.
- A road by which `--write` changes a byte outside the marks: none found. 5700 random pages with CRLF, LF, missing final newline, `\x0b`, `\x85`, `\u2028` (pages with a mark problem are not opened, so not in the count): outside lines identical, a second compare finds no difference. A write in an exit-2 run: only the declared one (a later page cannot be written).
- Good quietly though owing a page: F2, new; the octopus, one page of two rows, swapped parents, named in the spec.
- A miss that kept the builder's rule: F1; and F6 under a local driver.
- Two statements that contradict: B2, F5, F8 (third point). Guesses: B1, F3, F8, F9.

## Spot-checks

- Second log here: 231 landings, 3164 commits, both logs 4.1 s. Commits dealt to each landing equal `git rev-list M ^M^1` for all 231; 0 differ. The 47 to 50 s run was not repeated: it starts the store driver in a shared checkout.
- Toy: conflict answered in mapped code, an edit made in the merge itself, file against folder: each a miss naming the merge. Code changed and reverted: not counted. `--since` inside a branch, no landings, whole history, a committed driver: right.
- Records at bcb0b7b4: 100 live, 69 with none that fits, 31 that fit. The spec's 99 is of b94ef4f4 and is said to move.

## Trail

- Read: the spec at bcb0b7b4 whole but parts of section 13; `product_docs.py`, its test, `product-docs.json` (and N4's), `landing.py` 1-140, `ratchets.py` 1-330, `dispatch.py::hit`, `journal.py::git_rc`, `ci.py::commit_of`, `crap_ratchet.py` 36-68, `TESTING.md` items 3-6, the other vendor's review with its marks.
- Run, in `/tmp/claude-0/s/594797086082/scratchpad/t-11183JZI-1`: `proto.py` and `real.py` (6.4 on this repository), `toy.sh` and `toy.py`, `ho.py` (stdin), `esc.py` and `n4.py` (pandoc 3.1.3), `wr.py`, `fo.py` and `fo2.py` (uid 65534).

```
231 landings 3164 commits 4.12984824180603
dealt wrong: 0
toy: good 7 of 12; with .git/info/attributes: good 6 of 12
fuzz bad 0 of 6000
pages rewritten 5700 all converge, outside bytes kept
['docs/*/*.md'] ['docs/open/b.md']                     (section 4 as written)
['docs/*/*.md'] REFUSE docs/shut: PermissionError: Permission denied   (B2's text)
landing after dispatch: 24.1 ms
31 passed in 0.33s                                     (test_product_docs.py, the base)
```
