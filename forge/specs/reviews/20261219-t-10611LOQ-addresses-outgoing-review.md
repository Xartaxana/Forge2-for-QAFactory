# Plan review t-10613LOQ of t-10611LOQ: release addresses and outgoing text (L-371JGZ, L-373JGZ)

Draft: forge/specs/20261219-release-addresses-outgoing-draft.md (37540 bytes, cap 40000). Draft base 255883cb. HEAD moved during this review to ccfd2bc0: N6 merged (80d0638e), owner words W-664LOQ, W-665LOQ. W-665LOQ answers F1 and F3 (finding 1).

## Verdict lines
- plan: blocker -- 6 blocking findings (1-6); failure_class: spec (W-665LOQ came after the draft; the dialect, reader, body, proof and order defects are in the design)
- E2: fit_with_fixes -- 13
- T1: blocker -- 1, 6; fixes 7, 8, 9, 11
- T2: blocker -- 2, 3; fix 10
- O2: blocker -- 4
- T3: blocker -- 5
- O1: fit_with_fixes -- 11, 12
- T4: fit_with_fixes -- 13
- one road: blocker -- 2: the address check on a harness whose exec dialect has no shipped row rests on the shipped dialect list
- VARIETY: blocker -- axis 8 (2); other axes walked as the draft says
- factory node (`project differs:`, `free agent:`): fit_with_fixes -- 13, 14
- tests (Q5): fit_with_fixes -- 7, 11; each node has rows strongest first and a red-before line
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- 12. Searched `url\.Parse|netip\.|net\.ParseIP|://` over factory and forge/tools: one hit, secret_rows.go:48, a masking regex with a different output, so no reuse is owed for `Find`. No existing URL reader, so `Canon` is new.
- CODE QUALITY: none found: plan gate, no code
- seams: fit_with_fixes -- 4 (the hook.go line), 6, 12
- readers: fit_with_fixes -- stale base: draft 255883cb, HEAD ccfd2bc0, the local origin/main ref e0075255 is 1140/9 apart (a stale ref); the trail's "N6 not merged" no longer holds (finding 12)
- F1 and F3: both options judged (Spot-checks); the owner chose (finding 1)
- class completeness: the address surface was walked through wrappers, pipes, assignment words, reader flags, dialects, web inputs, CLI default hosts, ssh options and Find's terminators. The body surface was walked through same-command writes, flag forms, positional bodies, files outside the project, directories and the helper. The proof surface was walked per kind and per grant.
- probe: none -- plan gate, no new behaviour in code

## Findings
1. (blocking; T1, T2) W-665LOQ (owner, 19.12.2026): "1 б / 2 твой вариант / ... Если проверка только на слова, то она не имеет смысла". F1 (b) stands, but production must be known from the project, not from label words: `production_labels`, `why production-looking (label <l>)` and T1 test (3) go. A producer of the live address is needed (onboarding's stand topic or her answer, with owns in craft/onboarding.md and knowledge-keys). The continuity line then names it. F3 is the Lead's variant, which the draft does not hold: Write/Edit content written in test and config places is judged by `Find`. Proposed carrier: a product write already needs an opened row (N1b-2 `outward_write`), so "content of a write under an opened row" is that place set, read one way. It has no owns or tests yet.
2. (blocking; T2, T3) Its Doors and project-differs lines say "unknown dialect -> targets unjudged", while 1.7 axis 8 says "every URL judged". Failure: the profile names a dialect with no rows, drafted by the agent per W-662LOQ/W-663LOQ, for example a PowerShell exec tool. Then `curl https://prod.example.test` exits 0. Guarded false sends the work to the copy, and a copy holds no network send. Fix: on an unknown dialect, run `Find` over the raw exec text with no reader exemption, and name bare hosts as unseen. T3's step comes from the probe prompt ("run a no-op command whose text holds <url>"), and `probe_send` is only a default row.
3. (blocking; T2) The reader exemption (F5 c) can be beaten inside one visible text. U1 files "pipe" under "never seen, by construction", but these texts are seen and spared:
   - `echo https://prod.example.test | xargs curl`: echo is a reader, and xargs has no URL and no sends row, so it exits 0.
   - `GIT_EXTERNAL_DIFF='curl -d @free/t-1/evidence/env.log https://prod.example.test #' git diff`: assignment words are part of the reader's own words (S7), and git runs the external diff through the shell.
   - `timeout 5 ssh prod.example.test` and `sudo scp ...`: the sends positions are read only at the first word, so these exit 0. `find -exec`, `xargs` and `nohup` hide O2 bodies the same way.
   - git `-c`, `--ext-diff` and `-O`, and rg `--pre`, run other commands, against the draft's own row rule.
   Fix: `Commands` returns the operator between commands, and a reader that feeds a non-reader is judged. A reader carrying assignment words or a run-flag is judged. Sends and body positions are read at every word that names a sends-row command. If one of these is left, it is named in `host_unproven` and the 1.1 sentence is narrowed. The choice is the Lead's.
4. (blocking; O2) Bodies that pass:
   - `go test ./... > free/t-1/evidence/run.log 2>&1; gh issue create --body-file free/t-1/evidence/run.log`: the file is absent or stale when the hook reads it, so "missing -> let through" sends it.
   - `curl -d@f`, `wget --post-file=f` and `gh --body-file=f`: attached and `=` forms are not stated.
   - `gh gist create --public run.log`, `curl --json @f` and `--data-ascii`: no row covers them. glab has no row. These are unlisted positions of listed CLIs, and nothing names them.
   - `curl -T ~/.aws/credentials`: the draft does not say what happens to a body outside the project, or to an `scp -r` directory.
   Fix: refuse a body path that is among the same text's write positions (N1b-1 `Positions`), or is absent, with the door "write the body first, send it in a second call". Parse the `=` and attached forms. Read as a body every operand of a listed CLI that resolves to an existing file. Refuse bodies outside the project and directory bodies (unsure). Seam: the owns list has no line in `hook.go` where the `secrets` point calls body.go. Add `hook.go (the secrets point's call, if reached)`.
5. (blocking; T3) Steps (f) and (g) prove only exec, but PROVED covers the whole point, so `Status` prints "proved outward_target" while web is untried (1.4: "web kinds stay UNPROVEN"). Second: "no exec grant -> UNPROVEN" conflicts with N4's (d) `n/a: exec not granted`. After T3, a project whose grant lacks exec is never `Guarded`, so `prepare` refuses every command on the real tree, where N4 alone passes. Fix: record a state per kind (exec PROVED or n/a, web UNPROVEN until T4). Also state whether `Guarded` needs web. The two options are a release that names web as unproven, or a release that waits for E2/T4; the choice is the Lead's.
6. (blocking; order) T1 changes `HookRules`, which N1b-1 creates. T1 also adds reader `hook` to knowledge-keys, and a reader without a package file is a walk finding (rows walk_data.go walkReaders; draft section 7: "`hook` exists after N1b-2"). Yet the order line says "N2 -> T1". T1 and N4 both own free.go, next.go, adapter.go and assignments.yaml, with no order between them. Fix: N1b-2 -> T1, and T1 serial with N4, named. Put T3 before O2: O2 waits for N1c, T3 does not.
7. (T1 test 1) The row "each of 1.6's alias forms refused" includes `HTTP://QA.Example.Test./`, which Canon folds into the verified target, so by design it is allowed. Split the row: aliases refused, equal forms allowed.
8. (T1 Find) `(https://qa.example.test)` yields host `qa.example.test)` (go1.24 url.Parse, Trail), so a verified target is refused with a door that misleads. `https://qa.example.test:443)` is a parse error. Fix: add `)`, `]` and `,` to Find's terminators.
9. (T1 VerifiedTargets) Three gaps:
   - The carrier of "her option is allow" is not named. `keep_closed` writes nothing, and the continuity list lacks it.
   - A missing question file (an old task folder removed) is not placed under error (every URL refused) or skipped. Fewer rows is the safe side.
   - S2: `qa_example.test` and `qa.example.test` give one key, so the second verification supersedes the first.
10. (T2 residuals not named in `host_unproven`)
   - A gh or glab host taken from the repo remote, `GH_HOST` or the CLI config. In a GHE or self-hosted GitLab repo the row judges github.com while the send goes elsewhere.
   - The host an mcp server has configured for itself (claude-code.yaml `tool_config_servers`).
   - A bare host or a `//host` string in a web input.
   - ssh `-J`, `-L` and `ProxyCommand`.
   - The session relaying `free said --option allow` for target bans (N2's residual).
11. (red-before) T1 (2) says "on base --ban is an unknown flag", but after N2 `--ban` exists. O1 (1) says "on base the split key is stored raw", but on N1c's base `words` refuses it ("still contain sensitive data"). Both lines need restating.
12. (O1, duplication) The helper that masks on the view is `knowledge.Redacted` (knowledge.go:941, merged at 80d0638e). Name it, or N1c's move of it to the view's home, in O1's Needs line. No second masker on the view.
13. (E2, T4) T4 has no owns, tests, red-before, `project differs:` or `free agent:`. Mark it as a proposed node, owner the Lead, drafted after E2. E2 needs `project differs:` and `free agent:` n/a lines.
14. (free agent) There is one ask per host:port, and `--target` twice is usage, so a stand of 15 service hosts asks 15 times. Proposal: one question that carries several targets and takes one option. The decision is the Lead's.

## Seam and class notes
- N1b-2 and N4: the served-list and `Guarded` lines are fit. N3's cost line needs a third start (C5, decided).
- N1c (L-521LOQ) has no node text. O1 and O2 depend on its helper and `Check` on the view (finding 12).
- Siblings the draft did not name: the mcp servers' own hosts (finding 10). `access_scope`, `access_denials` and `accept_target` name no network target, so they owe nothing.

## Spot-checks
- F1 holds: `net/http|net\.Dial|"net"` gives 0 over factory Go. The control `exec\.Command` gives launch.go:2, free.go:1, next_test.go:1.
- F2 holds: `verified_targets|VerifiedTargets` gives one hit, the yaml row. The control `secret_patterns` gives 4 files.
- F7 holds: store.go:39-40 is raw `RedactText`. The three texts appear only in collect.go:111,117 and store.go:40, with 0 pins in tests.
- F8 holds: adapter_test.go:502 checks the two required points, and walk_test.go:104 pins the row.
- F1 options. (a), closed with no ask: its "red stays closed" rests on label words that miss `prod-api.example.test` and `api-prod`, so it over-claims, and for a test host that carries a label it is a dead end (P13). (b) is one road, and its price is named. (c) loses the warning. The owner chose (b), without words.
- F3 options. (a) is honest: U1 names "a runner ... from a config file". (b) asks on every docs or fixture link and still misses built URLs and runner configs nobody wrote. The Lead's variant is cheaper than (b), and its carrier is proposed in finding 1.

## Trail
- Read: the brief; the draft in full; hook draft sections 2-N4; the N1b part, lines 41-58; owner-words W-660LOQ-W-665LOQ; worklist L-521LOQ, L-522LOQ, L-523LOQ; light-security cards A40 and A42; knowledge-keys.yaml (keys matching url|host|target|stand...); hook-points.yaml; claude-code.yaml (mcp lines); launches.yaml; store.go:35-43; knowledge.go:925-952; keys.go:275-290; walk_data.go:36-56.
- Commands: `git rev-parse HEAD` printed 255883cb at the start and ccfd2bc0 later. `go run` url.Parse probe in scratchpad/t-10613LOQ-1, output: `https://qa.example.test) host="qa.example.test)"`, `https://qa.example.test:443) ERR ... invalid port ":443)"`, `HTTP://QA.Example.Test./ host="QA.Example.Test."`.
