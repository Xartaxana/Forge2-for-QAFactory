other-vendor review | model: gpt-6.2-sol | reviewed: 2e80133870b629a681e0bf52542cd3d7ca345a39 | sessions: 1 | parts not read: none
spec: forge/specs/20261228-forge-standalone-phase3-spec.md

## Part whole

# Phase 3 plan review

**Verdict:** blocker, 8 findings. `failure_class: spec`  
**Handoff:** `forge/specs/reviews/20261228-forge-standalone-phase3-spec-review.md`. Review delivered here under the read-only dispatch.

## Nodes

- N1: blocker — the manifest cannot distinguish an intentional deletion from a path never installed after the release drops that path (4).
- N2: blocker — the merge guard can miscount identical edits and cannot attribute omissions from `--ours` output (1).
- N3a: blocker — the plan code misses decisions on unchanged files (2).
- N3b: blocker — startup is computed twice and recovery misses index writes (3, 5).
- N4: blocker — existing project configuration can leave Forge CI absent or existing Git hooks displaced (6).
- N5: blocker — the exemption can pass project cuts and raises (7).
- N6: blocker — proof reuses the first commit’s CI matrix after retiring a job (8).

## Invariants

- U1: blocker — same-place identical edits can be refused, and start output is only listed by path (1, 3).
- U2: blocker — the accepted merge can omit a release rewording without attributing it (1).
- U3: blocker — changed clash text can reuse an approved code (2, 3).
- U4: blocker — pre-write refusal and interrupted writing promise different outcomes (5).
- U5: blocker — worktree-only restore leaves index changes (5).
- U6: blocker — F15 forgets intentional absence before a path returns (4).
- U7: blocker — version and digest changes alone authorize exemptions (7).
- U8: fit — the incoming copy owns planning and startup, with an explicit outside-project check.

## Blocking findings

1. **§4, L3/L6/L10.** If both sides replace `A` with `B`, the count requires two `B`s while L3 and Git produce one. M1 records a move keeping both the project wording and the moved old wording, and an adjacent release rewording lost under `--ours`. That pass produces no markers to attribute either result.  
   **Replace steps 4–5 and the guard:** “Parse one diff3 result. Resolve only its marked hunks to the project side after approval. Show the complete resulting diff and the omitted release text per hunk, including duplicates at move destinations. Count identical edits to one base occurrence once. If a repeated line makes attribution ambiguous, stop and show the affected text.”

2. **§2 steps 8–9.** With `--keep-mine`, a page can have a clash yet require no write. Change and commit the project wording, then reuse the old approval. The page still has no writing row, so the code can stay the same.  
   **Replace the code inputs:** “Bind the code to the canonical target, starting HEAD, incoming manifest, options, and every displayed outcome, including unchanged clashes and their input bytes, generated files, deletions and mode changes. Revalidate under an exclusive installer lock before writing.”

3. **§2 and §5 Start.** `start_project.judge` gets part keys via `parts_of(root)` and the files currently on disk. A fresh install with `other-vendor` has neither its projected manifest nor its adapter there yet. The later `main` sees both and emits different project data from what preflight could compute. A symlink under a start-only path also needs the same placement check.  
   **Replace Start:** “Have `start_project` prepare its outputs once against the projected tree, including exact store bytes through their existing creators. Include those outputs, folders and modes in plan and placement checks. Apply that prepared result through the same writer. Write the manifest last.”

4. **§3 F8/F15 and §6.** A project deletes a delivered file. Update 1 keeps it absent. Update 2 removes it from the release and F15 erases the row. Update 3 reintroduces it via F11.  
   **Add:** “When F8 first observes a committed deletion, record intentional absence separately from delivered file rows. Retain it when the release drops the path. On reintroduction, show it as still deleted and require an explicit restoration. Remove unused kept text with its delivered row.”

5. **§2 writer/closing and §8.** Kill after manifest replacement or during `mark_exec`, then rerun the same version. Step 3 can exit before checking dirty paths. The advertised restore leaves chmod or intent-to-add changes in the index.  
   **Replace U4 and recovery:** “Dry runs and pre-write refusals leave the project untouched. Check scoped worktree and index cleanliness before every same-version exit. A failed or interrupted write reports an incomplete installation. Restore both index and worktree for affected tracked paths from the starting commit and remove only the listed new files and temporaries. For unborn HEAD, clear only the install’s index entries and new paths. Keep unrelated changes outside recovery.”

6. **§5 first meeting and Start.** With `project.json` and a custom `ci.yml` already present, skipping Start also skips `forge-ci.yml`. Separately, a project using default `.git/hooks` can lose active hooks when session start sets `core.hooksPath` (`session_start.set_hooks_path`). The JSON join covers host settings only.  
   **Add:** “Plan the Forge workflow independently of data-file creation. Preserve the existing CI workflow and give the Forge workflow a managed row at the chosen path. Report existing host and Git hooks and keep their routing active. Where both Git hook sets require integration, print the required configuration and leave routing untouched.”

7. **§7.** A project can change a general ceiling and the manifest’s version and row digest together. `delivered` then substitutes the raised ceiling into the baseline. A released rule already edited out of `CLAUDE.md` can also occur in project `ROLES.md`: removing that copy in the update can spend the release’s text-only exemption. Falling back to both old halves can leave a genuine update red when the release takes over a twin key.  
   **Replace the exemption:** “Require independently supplied release artifacts for exemptions. Compare actual HEAD with the expected release-only update of the actual base, using the installer planner. Attribute cuts to occurrences and table changes to their source rows. Judge project edits before and after the release transition under the ordinary checks. Where provenance or a twin collision is unresolved, report it and grant no exemption.”

8. **§10/N6.** `forge_build.ci_rows` captures entries once. If the second commit retires a standalone entry, proof still asks the updated runner to run it.  
   **Replace:** “Build and validate each scratch release through the shared manifest writer. Read each commit’s matrix at that commit, then run its entries. Compare the second commit against the first.”

## Seams and class completeness

Q1/Q2 and Q10/VARIETY: blocker at the outcomes above. Q4/Q12: one-road siblings walked through build, start, install, manifest readers, split-table consumers and CI. Q6: reuse the start preparation and installer planner for proof and attribution. Factory-only duties are inapplicable.

Across three updates, F7 retains the edited tool’s original digest and `from`; F4 adopts the release when the project takes it by hand. A resolved line uses the first incoming text as the next base, survives an unchanged second release, and must stop when the third rewords it again. The existing-project join preserves both document prefixes and ignore/attribute tails in the specified cases. M2 covers the measured Windows attribute case. M3 covers representative host-hook additions and a same-position clash. Finding 6 covers the separate CI and Git-hook paths.

Q5/sizing: §12 estimates 460 test lines against 735 code lines including 50 moved. Per-branch additions remain unverified. Cut the random-merge row first, then redundant F1–F15 branch rows. Use one diff3 pass and one prepared start result. Land N2 with N3a, as its vulture note requires, and serialize shared mechanism edits.

## Spot-checks and trail

Read the brief, plan, phase 2 manifest contract, phase 3 spec, measured recon, W-875ZSB, role rules and sibling map. Source checks included `start_project.judge`, `forge_build.ci_rows`, `project.rows`, `size_ratchet.raised`, `rule_cuts.removed`, `ci.check` and `refs.base_findings`. The case-insensitive Python reader search found the expected manifest reader and split-table callers. §11 still lacks a verified base, complete reader counts and a short-stem check.

M1 records conflict exit 1 and `--ours` exit 0 with no markers for the cited clashes. M2 records `a.txt` as `unspecified` and `forge/x.md` as `unset`. M4 and the full suite were unrun in the supplied evidence. No commands were rerun here. `environment check is outside this role's tools -- a tier with Bash is needed`

`probe: none -- plan gate`  
`replacement texts: 1–8 re-read; not re-read: none`

## Marks of the Lead, 28.12.2026

Severity is the Lead's: none of the eight blocks after the changes below. "Spec" is `forge/specs/20261228-forge-standalone-phase3-spec.md`.

1. real in part -- `--ours` output names no clash: one marked pass now serves both (measured, 600 pages, no difference). False: the count asks for `max(x, z)`, one `B`, where both sides wrote it; the double after a move and the neighbour's lost wording are both named by the guard already.
2. real -- a kept page has no writing row, so its clash could change under one code; the clashes are in the code now. The lock is dropped: each path is read again before its write.
3. false -- the plan names the start's files; their text follows from the release and the options, and the code covers both. The placement check covers `targets_of`.
4. real, taken as a sentence -- a path that leaves the release and returns later is a new file, named in the plan; a memory of such deletions is not worth its rows.
5. real -- a run cut after the manifest was taken for a finished one; the same version now goes through the clean check and finishes the start and the bits. The index: `mark_exec` is the last act, so a cut write leaves nothing there.
6. real for the git hooks -- `set_hooks_path` silences a project's own `.git/hooks`; it leaves them now and says so. False for the workflow: a data file without a manifest is a copy made by hand, whose start wrote the workflow; without a start it is refused.
7. known -- a version and digests forged together stand in the diff (section 1). One text in two places: the line dropped was the release's own. A twin collision asks for the ordinary line, as the spec says; it does not end with 2.
8. real, small -- the entries are read at each commit.

From the closing notes: the random-merge test stays, since it is the one test that is not a list of cases thought of beforehand.
