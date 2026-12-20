# Plan re-review t-10624LOQ of r2 (t-10615LOQ): release addresses and outgoing text (L-371JGZ, L-373JGZ)

Draft: forge/specs/20261219-release-addresses-outgoing-draft.md at fbdf8b20, 39831 bytes (cap 40000). Prior review: t-10613LOQ (file 20261219-t-10611LOQ-addresses-outgoing-review.md).

## Verdict lines
- plan: blocker -- 4 blocking findings (1-4); failure_class: spec (the URL reader, the Edit text and the unnamed list defaults are in the design)
- T1: blocker -- 1; fixes 5, 6, 12
- T2: blocker -- 1, 2, 3, 4; fixes 8, 10
- T3: fit
- O2: blocker -- 4 (its residual has no carrier); fix 9
- O1: fit
- E3, M1: fit. T4, L1 (proposed): fit_with_fixes -- 13
- one road: blocker -- 4: `sends`, `run_flags`, `body` rows, `web_host_fields` and `content_places` are closed lists whose default judges LESS, and most of what they leave out is not named. 1.4's "the default judging more" holds only for `readers` and the no-rows exec fallback.
- VARIETY: blocker -- 4: on an unknown CLI, the bare host is silently not judged and not named. The unknown dialect, web fields and tool kinds are walked as drafted.
- factory node (`project differs:`, `free agent:`): fit_with_fixes -- 10, 13
- tests (Q5): fit_with_fixes -- 8, 9, 10. Rows are given strongest first, each with a red-before. The rows for 1-3 are missing (named in their fixes).
- DUPLICATION AND CONSISTENCY: none found: `url\.Parse|netip\.|net\.ParseIP` over factory and forge/tools Go non-test, 0 hits (control `strings\.Fields`, 9 files). Canon/Find are new. There is one tokenizer (`Commands` beside `Positions`) and one masker (`knowledge.Redacted`).
- CODE QUALITY: none found -- plan gate, no code
- seams: fit_with_fixes -- 2 and 7 touch the profile part (named below, not judged)
- readers: fit. Section 7 answers each file. The stale base was rechecked: HEAD is fbdf8b20, which is the draft's own commit.
- Lead decisions: F3b (b) blocker -- 2. F9 (b) fit_with_fixes -- 6. F10 (a) fit_with_fixes -- 5, 12. F11 (b) fit_with_fixes -- 7. F12 (a) blocker -- 3, 4. F14 (a) fit.
- contradictions: C6 fit (closed by F3b, with hole 2). C7 fit (M1 is the measuring step, L1 refines it, and F14 is the Lead's words). C8 fit.
- owner word W-665LOQ: fit. No label words remain: Grep -i `label` finds only lines 10, 96, 123 and 179, which are DNS labels and the W-665LOQ note. Live sites come only from `--live <host>=<file>` with a code xref.
- class completeness: I walked the address-reader surface against the parsers that actually send: curl 8.5, Go net/url, Python urlsplit and WHATWG (node). I checked userinfo after each terminator, slash count, backslash, tab/newline, scheme case, the empty host, IPv4 forms and the trailing dot. I walked the exec surface through redirects to network paths, pipes deeper than one reader, unlisted CLIs, unlisted run flags and the no-rows dialect. I walked the write surface through Write, Edit, `sed -i` and scheme-less host fields. The body surface was walked through non-row operands written in the same text.
- probe: none -- plan gate, no new behaviour in code. Parser witnesses were run in scratchpad/t-10624LOQ-1 (Trail).

## Status of t-10613LOQ's findings
1 fixed (T1 `--live`, F10 (a); T2 `write`). 2 in part: the raw-text Find is there, but a bare host of a non-`sends` command on a no-rows dialect is neither judged nor named (4). 3 in part: operators, assignments, run flags and every-word sends were added. F12's price "named" has no carrier (4), and the `/dev/tcp` neighbour is open (3). 4 fixed in its rows; a non-row neighbour is open (9). 5, 6, 7 fixed. 8 fixed, but the new terminators opened finding 1. 9, 10, 11, 12, 13, 14 fixed.

## Findings
1. (blocking; T1 `Find`, every T2 kind) The SURFACE is Find's scheme and authority cut compared with the parsers that send. Verified `https://qa.example.test`:
   - `https://qa.example.test,@evil.test/` -> Find cuts at `,` -> `qa.example.test` -> allowed. curl, Go, Python and WHATWG all send to `evil.test` (Trail: curl connected to `evil.invalid`). The same happens with `;@`, `)@` and `'@` (Go: `evil.test`).
   - A literal tab or newline inside a written URL, `https://qa.example.test<TAB>.evil.test/`: Find cuts at whitespace -> allowed. WHATWG and Python strip it, which gives host `qa.example.test.evil.test`.
   - Find needs `://`. WHATWG reads `https:/prod.example.test`, `https:prod.example.test` and `https:\\prod.example.test` as host `prod.example.test`, and curl reads the first one too. A Write of `baseURL: 'https:/prod.example.test'` into an opened config exits 0, and so does `node -e "fetch('https:/prod.example.test')"`.
   Fix: Find also reads each special scheme (`http`, `https`, `ws`, `wss`, `ftp`) followed by any run of `/` or `\`, including none. It strips tab, CR and LF inside the run. Each run yields a second candidate: the WHATWG reading, with the authority up to `/ ? # \` and the host after the last `@`. Every candidate is judged, and one unverified candidate refuses (1.6, refuse when unsure). Rows go into T1 (2). Battery: add a kind `url-reader` to forge/batteries.json with rows "userinfo after a delimiter", "slash count and backslash after the scheme", "tab or newline inside a URL".
2. (blocking; T2 `write`, F3b) The N1b part's profile maps Edit to text `new_string`. An Edit of an opened `tests/playwright.config.ts` with old `localhost:3000` and new `prod.example.test` puts no scheme in the judged text, so it exits 0 and the config now sends to production. This is the most natural way an agent repoints tests, and it beats the owner's F3 choice. Fix: judge the file's resulting text for Edit: read the current bytes, bounded to 1 MiB, apply `old_string`->`new_string`, then Find. `sed -i` and other exec edits that complete a URL go into `host_unproven`. Add a T2 (3) row. Seam: the profile part's `tool_kinds` needs an `old` text field for Edit (PF4's payload).
3. (blocking; T2 exec, F12) `cat f > /dev/tcp/prod.example.test/443`, `echo x > /dev/tcp/...` and `cat < /dev/tcp/...` reach the network through bash's own redirects (Trail: `bash: connect: Connection refused` on /dev/tcp/127.0.0.1/9). Find sees no scheme, the path is in no `sends` row, and an input redirect does not unspare `cat`. The result is exit 0, and the hosts are unnamed. Fix: add a posix dialect row of network paths (`/dev/tcp/<host>/<port>`, `/dev/udp/`) read as a send position on any redirect or operand. On a no-rows dialect, name it in `host_unproven`. Add a T2 (1) row.
4. (blocking; one road, VARIETY; T2, O2, 1.4) Some closed lists judge less, and their remainder has no carrier:
   - A bare host of a command with no `sends` row is neither judged nor named: `http prod.example.test` (httpie), `psql -h prod-db.example.test`, `redis-cli -h ...`, `Invoke-WebRequest prod.example.test` on a no-rows dialect. T2's "a new CLI -> ... its host named" has no line in `host_unproven`.
   - F12's price, "a reader's unlisted run flag is a miss (named)", has no line either.
   - O2: "an unlisted CLI -> bodies unseen, named", but O2 owns no `assignments.yaml` line.
   - A scheme-less host in a web field outside `web_host_fields`, or in written content (a `"apiHost": "prod.example.test"` key in an opened config), has no line.
   Fix: add each of these to `host_unproven` (O2 owns that line or T2 carries it), and narrow 1.4 to say which lists default to judging less.

Fixes (none block on their own; fix before the r3 acceptance):
5. (T1, F10 (a)) A live site is looked for only at the first ask. Say deploy.yml names `app.example.test` and `api.example.org`, and the first ask gives only the first. A later ask for `https://api.example.org` then says "not a live site the project shows (looked: .github/workflows/deploy.yml)", which is false. Fix: at each ask, search the files cited by `live_targets` rows (bounded) for each target host. Word the `--live-none` text as the agent's finding ("no live site found in: ..."), not as a negative checked by code.
6. (F9 (b)) A live target can sit among 19 stands in one question, so she must allow production or none. Proposal: ask a live target in a question of its own. The decision is the Lead's.
7. (F11 (b)) "Granted web tool" is not defined. launches.yaml lists `web` on every free stage, and the N1b profile maps `WebSearch` to kind web in the measured init list. Fix: say that the grant's tool classes decide (like exec's `n/a` by grant sha). State the price this way: any project whose config names an mcp server stays off the real tree until T4.
8. (T2 (1)) Add `echo https://prod.example.test | tr a a | sh`. Unsparing must be transitive (a reader piped into a reader that is unspared). The single-level rows pass a "next is a reader by name" implementation.
9. (O2) In `go test > run.log; gh gist create run.log` the operand is not a body row, and it is absent at hook time, so it is "not an existing file" and is sent unchecked. Fix: every delivered operand that is a same-text write position takes the two-call door. Add a row.
10. (T2, RULES Universality) A shared safety mechanism must be shown on the agent-led road. Add a session-bound row (open request, `curl https://prod.example.test` refused).
11. (forks) "DECIDED by the Lead (W-669LOQ)": W-669LOQ is not in git at fbdf8b20 (it is in the working tree only). It is also the owner's delegation, not a record of the Lead's decision. Name the decision's carrier and commit the word.
12. (T1 `--live`) If deploy files name an IDN site in Unicode form, the `xn--` host never matches, so `--live` dead-ends into `--live-none`. Fix: match the Unicode form too, or add a door line that names it.
13. (L1) There is no "`project differs:`, `free agent:` come with its draft" line like T4's.

## Seam and class notes
- Profile part (t-10616LOQ, t-10617LOQ; not judged): the Edit `old` field (2), the definition of a granted web tool (7), and `hostadapter.Event` kinds after PF4.
- Siblings: section 6 holds. Of the 28 knowledge keys, `mock_base`, `publish_commands` and `stand` are the only target namers (Grep, key list). `repositories` holds roots, not remotes. Factory Go non-test has 0 `https?:` hits (control: secret_rows_test.go hits).

## Traced scenarios (the brief's tests)
- (a) Live site in a CI deploy job. `ask --target https://api.app.example.test --live app.example.test=.github/workflows/deploy.yml`: Canon, then the file read, which names the host, then a `live_targets` row. `Allowed` gets suffix `.app.example.test`, so the question is headed live. The hook's `curl` door is headed "(found in .github/workflows/deploy.yml)". This holds. The second host in the same file is fix 5.
- (b) A reader inside a pipe. In `echo https://prod.example.test | xargs curl`, `echo` is unspared (it feeds a non-reader), Find hits, and the call is refused. This holds. `cat < /dev/tcp/...` passes (3).
- (c) A URL in a written test config. Write `baseURL: 'https://prod.example.test'` under an opened row is refused. An Edit of the host only passes (2), and `'https:/prod.example.test'` passes (1).
- (d) Unknown dialect. `Invoke-WebRequest https://prod.example.test` is caught by raw Find and refused. `Invoke-WebRequest prod.example.test` exits 0 and is unnamed (4).

## Spot-checks
- F11 premise reproduced: the key list from knowledge-keys.yaml has no place, test, config or dir key except `docs_place`, `evidence_place` and `test_timeout_s`.
- F12 reproduced: ask.go `questionsOf` is "the one reader of questions/". onboard.go reads `questions/%d.json` by name, as section 7 says.
- `Edit` text is `new_string`: hook N1b draft, profile `tool_kinds` line.
- launches.yaml: every `free_*` stage has `tools` including `web`. claude-code.yaml `web` = `mcp__%(server)s`.

## Trail
- Read: the brief; the draft in full; review t-10613LOQ; owner-words W-662LOQ-W-669LOQ (and `git diff`, which shows W-669LOQ uncommitted); the hook main draft (Grep for said/Guarded/Edit/outward_write); the N1b draft (Grep, line on `tool_kinds`); RULES Universality; claude-code.yaml `tool_argv`; launches.yaml; knowledge-keys key list; ask.go `questionsOf`.
- Commands in scratchpad/t-10624LOQ-1:
  - Go url.Parse gives `,@`, `;@`, `)@` and `'@` -> host="evil.test", and `]@` -> invalid userinfo.
  - Python urlsplit gives `,@`, `;@`, `)@` -> evil.test, and tab -> qa.example.test.evil.test.
  - `curl -sv --noproxy '*' --resolve evil.invalid:4431:127.0.0.1 'https://qa.invalid,@evil.invalid:4431/'` -> "Hostname evil.invalid was found in DNS cache". `https:/evil.invalid:4431/` gives the same.
  - node `new URL`: `https:/`, `https:`, `https:\\` and `HTTPS:///` -> prod.example.test, and tab/newline -> qa.example.test.evil.test.
  - `bash -c 'echo hi > /dev/tcp/127.0.0.1/9'` -> "bash: connect: Connection refused".
- DoD: `wc -c` gives 39831 (below).
