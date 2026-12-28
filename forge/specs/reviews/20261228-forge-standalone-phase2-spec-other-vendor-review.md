other-vendor review | model: gpt-6.2-sol | reviewed: cac7bc05035e1174ef8d22c9e2b82c268d12418b | sessions: 1 | parts not read: none
spec: forge/specs/20261228-forge-standalone-phase2-spec.md

## Part whole

Report `forge/specs/reviews/20261228-forge-standalone-phase2-spec-review.md`  
Verdict `blocker` · `failure_class: spec` · 10 blocking findings. Review delivered here because the workspace tools are read-only.

- N1: `fit_with_fixes` — preserve consumers when moving the model.
- N2: `blocker` — commit identity, output paths, publication, and manifest semantics.
- N3: `blocker` — the first proof commit breaks an existing CI test.
- N4: `blocker` — moved tests and partial-manifest handling need explicit instructions.
- N5: `blocker` — the proposed release tests still require the exam.
- N6: `blocker` — base resolution and the proof disagree with the actual workflow.

### Blocking findings

1. **N2, §§3 and 8 — one commit.** If HEAD changes between `settings` and `listed`, selection can use one commit’s boundary and another commit’s tree. **Paste:** “Resolve HEAD to a commit OID once. Use that OID for settings, tree, source and all revision-relative reads. Reuse the strict batch reader behind `secret_scan.py::blobs` through a shared helper. Stop on a short or missing reply, naming the selected path and the fetch door.”

2. **N2, §§3 and 8 — output namespace.** `add.to = forge/board` passes the path syntax check but collides with an implicit directory. An addition can also occupy `forge/manifest.json`. On POSIX, the inherited `os.rename` can replace a concurrently created empty destination. **Paste:** “Reserve `forge/manifest.json`. Validate the combined output namespace, including implicit directories and all part combinations, for file/directory conflicts, Windows aliases and reserved components before staging. Publish through a shared no-replace operation. If the host cannot provide it, refuse with a supported-host door.”

3. **N2, §4 — phase 3 comparison.** A deliberate LF→CRLF edit can pass the proposed folding rule. A chmod-only edit passes the byte rule. A tracked deletion becomes indistinguishable from an omitted part if the reader consults only the incoming manifest. **Paste:** “Use the prior installed manifest for ownership. Compare Git-normalized bytes only where the checkout attributes authorize conversion, and compare the indexed executable bit separately. An absent prior installed path is a local deletion. An omitted part has no installed entry. Represent a release rename as old-path removal plus new-path addition. Preserve local changes at the old path and surface a conflict if the new path is occupied.”

4. **N2, §§3–5 and 8 — release instructions.** An alpha build may omit the description, yet a README linking to it fails `relink`. Skipping link checks on reduced builds can ship broken links. Replacing the tracked tree also loses executable bits on Windows when the publisher builds without `--against`. **Paste:** “The first page links only to paths present in that output. Render the description link only when present and validate the resulting page for every selection. Publication requires a fresh release checkout with tags fetched and `--against` checked before replacement. After `git add -A`, set executable bits for every manifest `exec: true` path and verify the index.”

5. **N3 and N4, §10 — CI stays green across landings.** `test_home.py::test_ci_real_list_local_false_set` asserts the exact set. N3 adds two entries and N4 adds one without owning the test. The runner schema also requires `windows-latest`. **Paste:** “Add `test_home.py` to N3 and N4 owns. Update its expected set in the commit introducing each row. Use `ubuntu-latest` and `windows-latest`, with `python -B forge/tools/forge_build.py` as the command prefix. Require each node’s PR `all-green`.”

6. **N4, §10 — gateway and calibration tests.** The moved gateway test still inserts `measure/tools`. The calibration tests include a `CODE_ROOTS` reference and a shared signature fixture that needs valid `code` data for the proposed reader. **Paste:** “Rebase moved test imports to `forge/tools`. Replace the `CODE_ROOTS` assertion with a fixture supplying `code`, including a sibling prefix such as `forge/toolshed` and the no-ratchet case. Give the signature fixture a ratchet row so it still exercises the git log. Compare calibration before and after against one fixed revision and time window.”

7. **N5, §10 — adapter test split.** Moving `test_codex_arm.py` wholesale leaves `import arm`, `measure/seeded/arms.yaml`, and the excluded `codex_stand.py` fixture in the release test’s dependency chain. **Paste:** “Keep exam integration rows and their data under `measure/`. Move standalone adapter rows and the shared stand-in into the optional part, update `test_home.py` to use the moved fixture, and include the fixture in `seeded.ALWAYS`. Run the retained exam rows here and collect and run adapter rows in the release without `measure/`.”

8. **N6, §§7 and 10 — first-commit exemption.** A failed `HEAD^` lookup also occurs in shallow clones. A blanket replacement in `fill` reaches `crap_ratchet.tests_command` and CI feed commands. An unrescued invalid explicit base currently exits 2. **Paste:** “Keep `fill` substitution-only. In the run path, skip a base-dependent row only when base resolution found no base from an omitted, empty or zero input, the effective head resolves, and its commit object has no parent header. Check other required tokens independently. Preserve explicit invalid-base exit 2, matrix and check behavior, and exit 3 for unresolved required tokens. Cover root, shallow nonroot, missing HEAD, fallback and bad explicit base.”

9. **N6, §§6 and 10 — exercise the actual CI entry points.** The suite’s `tests` row feeds coverage to `crap`; excluding it breaks the witness. The Windows proof would also hit shell-specific feed syntax. **Paste:** “Add `forge_build.py` and its test to N6 owns. On Linux run `matrix`, `check` and each matrix entry via `--only`, including `suite` intact, on a first push and a second commit. Keep the Windows proof to start and eight checks. The Lead verifies `all-green` on an actual first push and PR.”

10. **N6, §7 — manifest-controlled settings.** A forged part mapping to an existing key such as `forge_home`, or a part with zero files, can pass the stated checks. **Paste:** “Validate the complete manifest before writes. Require unique part IDs and file paths, a nonempty file set per optional part, and authorized capability mappings with values judged by `project.KEYS` and tied to files of that part. Reject collisions and reserved settings. A sound manifest with a missing part file leaves that part’s keys null and names the file.”

### Other findings and class notes

- **N1, §10.** Paste: “After moving the model, verify joined CI and mechanism rows and update their carrier prose, including `ci:tlc`’s reference to the general CI list. Move the two TESTING entries to PAGES and check the boundary at home and in the stripped tree.”
- **Q4 / class completeness.** Factory packaging and `install_smoke` share the package call. Start writes project targets, including the workflow, through its existing target writer. The two batch readers have different missing-object behavior. **Q6/Q12.** Paste: “Share `shown` between `arm` and the adapter, reuse strict JSON hooks, and return newly discovered dependencies to the Lead for a seam decision.”  
- **Q10 / VARIETY.** F1–F3(a) remain viable with the fixes. Q4 stays open for the owner’s key. Paste in §7: “`--local` runs locally enabled rows. Use the CI runner for `local: false` rows.” Factory-specific questions are inapplicable because the diff touches no `factory/` file.
- **Test budget.** N2/N3/N6 estimate 260 test lines against 413 estimated code lines across all nodes. Other test edits and existing branch deltas are uncounted. Cut duplicate `chosen` and refusal rows first. `replacement texts: all re-read; not re-read: none`.

### Trail

Read the spec, brief, phase 1 frame, N14, both recon records, the role rules, and the named source seams. Searched `input/ph2-readers.txt` and checked positive hits against CI callers, moved imports, fixtures and the exam list. Section 11’s full reader closure, pinned-value counts and base freshness remain unverified. Recon records report Linux green after the two fixes and Q3’s simulated first push and PR. They record no standalone workflow run. Q2 is pending. No commands were rerun. `probe: none -- read-only plan review`.  
environment check is outside this role's tools -- a tier with Bash is needed

## Marks of the Lead (28.12.2026)

Each finding read against the spec with our critic's thirteen fixes in it, and against the code it names. "Part" means that only the named half is real. The real ones are in the spec.

1. real: another session may commit in this checkout during a build. The commit id is resolved once.
2. real, part: `add.to` may name a folder or the manifest. The no-replace rename is taste: an empty folder made in that moment loses nothing.
3. real, part: which manifest the table is read against was not said, nor what a rename is. Line ends and the file mode are taste: neither is a change of the text, and Windows does not keep the mode.
4. real, part: a lost executable bit was not compared after the commit, and a reduced build could be published. The link to the description is false: section 4 brings it with the node that brings the page.
5. real, part: the runner's name and the command prefix. The set in `test_home.py` is our critic's finding too.
6. real: the import path of the moved gateway test, the check on `CODE_ROOTS`, the fixture without a `ratchet` row, the moment of the two calibration runs.
7. false after our critic's fix, which splits the test file and moves the stand-in. The stand-in is visible to an examined role today and stays so.
8. real: the exemption belongs in the run path and not in `fill`; a base that is no commit is exit 2 today, the spec said 3. The shallow clone is our critic's finding too.
9. real: `prove` is changed in N6 and its files were not in the node's owns; `ci.py check` and the matrix join it.
10. real, part: a part's key is judged by the build, and a part with no files is refused. A forged manifest is taste: it comes in one folder with the code it describes.

Of the notes: the word of `ci:tlc` and the line on `--local` are real; sharing `shown` is taste (three lines, and the tools stand on two sides of the release's boundary).

Architecture unchanged: the same six nodes, order, files and commands. By forge/COORDINATOR.md, Critic gate, the Lead checks the fixes and no repeat pass runs.
