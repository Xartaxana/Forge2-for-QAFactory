other-vendor review | model: gpt-6.2-sol | reviewed: a3cdb7bd8e1800e9053fe3d4d1f341c36017ee0e | sessions: 1 | parts not read: the sentences of the product pages (read against the program on 27.12 and 30.12.2026)
spec: forge/specs/20261227-product-docs-tool-spec.md

## Part whole

**Verdict: blocker.** The exported code can count a deleted page as documentation, omit pages from a builder’s dispatch hint, and write a release README with a broken link. Every finding below follows from the text read and is a static trace. No command, test, or probe was run.

## Findings

1. **Blocks merge · `changes` can give credit for a deleted page.** In `product_docs.py::changes`, take a landing that changes mapped code and deletes its mapped page, followed by a later commit that recreates the page. The deletion puts the path in `head[3]` and the later recreation makes `there(root, page)` true. The deletion landing can therefore count as good without a `docs:` line. Tool spec §6.4 and skill C.3 describe edits belonging to the landing. Determine whether the page survives in that landing’s Git tree and add a deletion-then-recreation case beside the existing deletion test.

2. **Blocks merge · A valid `docs: none` can be read as a page name.** With a known page `docs/none.md`, a landing that touches mapped code and says `docs: none -- internal rename` reaches `named_miss` before the exemption check. The token `none` matches the page’s stem, so an untouched page makes the landing a miss. In `product_docs.py::named_miss` and tool spec §6.4, give the reserved `none` form precedence on its own line. Continue checking page names on separate `docs:` lines.

3. **Blocks merge · A directory ownership entry can lose an owed page.** With root `src/`, mapping `src/ui/` → `docs/ui.md`, and owns `src/ui`, `product_owns` identifies product code. `dispatch.py::hit` then compares the bare directory name with the slash-terminated entry and misses in both branches. The fact line says `no page mapped for: src/ui`, although a file inside it owes the page in `changes`. Fix the shared directory matcher and add a K2 case where the owned directory equals the mapped prefix. The exported fixture covers an ancestor directory and a file inside the mapped prefix. Its combined result does not isolate equality.

4. **Blocks merge · A checked release link can become invalid when written.** With `release.overview` set to `guide pages/README.md` and `guide pages/a.md` in the package, `[a](a.md)` passes the package-name lookup. `product_docs.py::relink` emits `[a](package/guide pages/a.md)`, which does not preserve the Markdown link. Release spec §3 requires the output link to resolve. Validate the emitted destination as well as the input. If the output form cannot be represented by the supported model, refuse before opening the README. Check the same case with parentheses or `#` in the overview’s parent directory.

5. **Fix before merge · A documented package-relative systems path fails.** Release spec §5 describes `release.systems` as a path inside the package. With `systems` set to `dist/bin` and `dist/bin/linux-amd64/factory` present, `readme` compares `dist/bin` with the first component `dist`. `{systems}` has no value and the build refuses. Match the configured path by components and take the next component as the system name. Keep the existing `bin` case and add a nested path case.

6. **Fix before merge · An inventory document can say `yes` where no file stands.** If a live record points to `forge/specs/topic.md` and that path is a directory or a dangling link, `record_texts` prints `yes` because `there` only calls `lstat`. Tool spec §6.3 and skill D.2 use this answer to identify missing documents. Check for a usable file, with absence and failed access reported according to the spec. The neighbouring commands already expose the distinction. `from_role` attempts the read and refuses these inputs, while an explicit `pages.files` entry pointing at a directory can disappear from both `blocks` and `complete` because the glob reader filters it out after `stat` succeeds. Cover literal file entries, wildcard matches, and record documents in the same fix.

7. **Fix before merge · The skill sends a reader back to inputs that cannot repair the output.** In C.6, give `blocks` one stale block on a sound page and a second block whose source cannot be judged. The stale block still advertises `blocks --write`, but `ready_blocks` disables writes for the whole run. Print the write door only when the stale copy is eligible and tell the reader to resolve the `cannot judge` lines first. In C.7, correcting an overview link in the working tree and rerunning on the same downloaded package reads the old overview again. Point the reader to the publishing steps, which require rebuilding the package after an overview correction. Notes and `release.start` can be corrected before rerunning against the same package.

8. **Fix before merge · The publishing log can omit a merge whose resolution changed the package.** Release spec §6 and the implemented publishing instructions claim the path-limited `git log` lists a merge’s own package edit. Consider a conflict in a package file resolved by taking the second parent’s version, with the other selected package paths also equal to that parent. The merge changes the package relative to the release branch’s first parent, but is tree-same to its second parent on the selected paths. The advertised log can omit the merge and its `docs:` line. Use a history query that includes merge resolutions in this case, or narrow the claim and give the publisher a separate check for them. The spec’s historical comparison of two log invocations does not cover this shape.

## Seam and class notes

- **One road (Q12) · fix before merge.** The export shares `docs_data` and `code_of` across dispatch and the documentation tool. The dispatch specification still names a fixed map path, which the later standalone spec expressly replaces. Update the older spec’s contract and examples to point to the key. Use the existing `hit` matcher for finding 3.
- **Class completeness · blocker.** Traced folder equality, ancestor and descendant matching, literal paths versus globs, dangling links and directories, explicit page names versus `none`, and release-link input versus output spelling.
- **Otherwise / variety · blocker.** The exported tests exercise a renamed project and map, a null map, and malformed map data. The ordinary cases in findings 2–5 still lose information or refuse a documented input.
- **Factory node · scoped to the forge-tool review.** Release spec §1 states its project, free-agent, and harness answers for the package-page edits. The dispatch excluded reviewing those page sentences. Harness behavior remains unverified.
- **Tests (Q5) · fix before merge.** The exported tests cover a deleted page at the checkout tip, a directory owning mapped descendants, refusal before a block write, and ordinary release link rewriting. Those inputs would not expose findings 1, 3, 5, or the misleading repair door in finding 7. The release-data joint test is in `test_home.py`. Killing power remains unverified.
- **Duplication and consistency (Q6) · fix before merge.** Share the page-versus-exemption interpretation in finding 2 and the file-kind checks in finding 6. **Code quality (Q7), CRLF (Q8), ratchets (Q9), and architecture evidence (Q10) · unverified** beyond the specific source paths traced here.
- **Probe: none.** This dispatch was read-only. `environment check is outside this role's tools -- a tier with Bash is needed`.
- **Replacement texts: none.**

## Reading trail

Read the three dispatch specs, `product_docs.py`, `product-docs.json`, the product-docs skill, `factory/RULES.md`, the exported dispatch’s docs and path-matching functions, and all of `input/piece-diff.txt`. The supplied piece ends in a `dispatch.py` hunk, so it does not establish a role-file change. Read the exported project role rules directly.

Also read the relevant sections of the later standalone dispatch spec, `ratchets.py`, the dispatch and product-docs tests and their `test_home.py` joint test, the release publishing instructions, `forge/BOOT.md`, `forge/COORDINATOR.md`, and `forge/siblings.md`. The review is delivered here because the session has no write tool.

## Marks of the Lead (30.12.2026, each finding reread at its source)

1. real as a text (corrected after our critic, `20261230-other-vendor-fixes-review.md`, F7): the tool's spec lists its accepted quiet goods and this one was not there; it is now. No code is owed for a weekly count. My first mark, taste: one landing would have to delete a page and a later one bring it back, both inside one reading of a week; the reading is a count for a person, and the landing that deleted the page stands in `git log` of it.
2. taste: only a page named `none` meets it; no project named one, and the answer is a line `miss` that a person reads.
3. false: `dispatch.py::hit` of a directory `src/ui` against the entry `src/ui/` compares `"src/ui/".startswith("src/ui" + "/")`, which is true; the page is named.
4. real: the overview's own folder joins the path after the link form was checked. `relink` now refuses a path that cannot be written as a link, with the door; a test row (red before).
5. real: the page of the data file calls `systems` a path, the code took one folder name. The path is compared by its parts; a test row (red before).
6. (With F1 of our critic: a target that cannot be asked is a refusal, not `no`.) Real for the records of `inventory`: a folder at the document's path was answered `yes`. It is `no` now; a test row (red before). An entry of `pages.files` that names a folder: taste, `blocks` then says that a placed block is missing.
7. real in its second half: the skill now says that a line of the overview needs a new package first (the publishing steps said it). First half: taste, the skill says in A, How a page is written, that nothing is written while one block cannot be judged, and the line `cannot judge` stands above.
8. real (corrected after our critic, F5): a side branch cut before a released change, merged with its side of the file, undoes the change, and the log of step 5 shows neither the merge nor its line; shown in a scratch repository. The publishing steps now name the second command.

The contract of the older dispatch spec (a fixed path of the map): a spec of a built node, its later spec replaces it by name; no edit.
Of eight findings: 6 real (three code places, three texts), 1 false, 1 taste.
