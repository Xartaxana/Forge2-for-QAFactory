# Release minimum: verified addresses by code (A40) and outgoing text on the view (A42 minimum) (t-10611LOQ, r2 by t-10615LOQ)

designer: forge/specs/20261219-release-addresses-outgoing-draft.md (this file, r2; Lead acceptance before any dispatch uses it)
cards: L-371JGZ (A40, SEC-3), L-373JGZ (A42, SEC-5); owner's words W-661LOQ (release set), W-662LOQ, W-663LOQ (any harness, one road), W-665LOQ (F1, F3; carrier: forge/owner-words.yaml, chat with the Lead, session 81af7cf6, 19.12.2026): "1 б / 2 твой вариант / Но в реальном адресе сайта который для пользователей слова prod всё равно не будет / Если проверка только на слова, то она не имеет смысла".
manifest-skip: owns -- the brief's `owns:` line is empty; each node names its own.
manifest-skip: carry L-371JGZ -- `skipped: draft revision` (brief).
Non-goals (brief): no code; the release minimum only; the hook-slice drafts (main, N1b part, profile part) unchanged: seam notes only.

## Revision r2 (review t-10613LOQ, all 14; W-665LOQ; section 1 touched: a full rewrite, r1 in git)
- 1 (W-665LOQ) -> label rows gone; live sites from project files (`live_targets`, F10); F3 write content judged (F3b) -> 1.1, T1, T2, T3 (h).
- 2 -> no-rows dialect: raw-text URLs, `fallback_split` sends; T3 step from the prompt -> T2, T3. 3 -> operators, run flags, every-word sends -> T2, F12.
- 4 -> absent, same-text, outside, directory bodies refused; all flag forms; `glab`; `hook.go` line -> O2. 5 -> per-kind states, web in `Guarded` -> T3, F11.
- 6 -> order -> section 2. 7, 8, 9 -> T1 (2), `Find`, option file, S2. 10 -> residuals, ssh and host flags, web host fields -> T2.
- 11 -> T1, O1 red-before. 12 -> O1 Needs. 13 -> T4 proposed; E2 renamed E3 (the profile part owns an E2). 14 -> T1, F9. Brief tests -> T1 (1), T2 (1)-(3); unknown -> M1, L1, F14.

## 1. Scope, facts, invariants, variety

### 1.1 Goal
On a bound call (N1b-2 `bind`), an address the agent sends to -- any URL in an exec text or web input, a host in a send position, a URL written where tests and their configs live -- passes only when local or verified (her `allow` at a target ban, remembered); any other is refused with the ask door, headed "the product's live site (found in <file>)" when it is, or is under, the live site the project's files show (W-665LOQ). Every body a send names and every collect text passes the one secret table on the view (N1c, L-521LOQ). One road on every harness and dialect (W-662LOQ, W-663LOQ): no rows means more judged. The unseen is named once in `host_unproven`.

### 1.2 Facts (designer, Grep/Read with controls; base fea66ca9 from `.git/HEAD` and its ref)
- F1 Factory code sends nothing: `net/http|"net"|net\.Dial|http\.(Get|Post)` over factory Go 0; control `exec\.Command` 4 in 3 (free.go `free run` self-start, launch.go version and launch, next_test.go).
- F2 `verified_targets`: source `person`, readers `free`, `host_adapter`, no Go reader (r1). `live_target` 0 in factory/ (control `production` 27 in 11).
- F3 `stand` (source `any`, `address`, `variants.*.address`), found by onboarding's `stands` topic; `mock_base` (person) may hold an address.
- F4 Free stages carry `exec`, `web`; claude-code's `web` is `mcp__%(server)s`, servers under `tool_config_servers` in her config; `deny_argv` holds `git push`.
- F5 E0: exit 2 stops Write, Edit, Bash; web, mcp unmeasured. F6, F7 (r1): collect masks raw, then `Check`; `Store.Check` raw; texts unpinned.
- F8 `outward_write`, `secrets` required (adapter_test; walk_test pins the row); `HookRules|Positions|dialects` 0 (control `func HookTable` 1): N1b-1 unbuilt.
- F9 `lookup` cuts at the first dot; `observed_fields` `*` takes one dotless segment. F10 `func Redacted(s, text)` in knowledge.go.
- F11 No test or config place key: `"key":"[a-z_]*(place|test|config|dir)[a-z_]*"` hits `docs_place`, `evidence_place`, `test_timeout_s` only.
- F12 `questionsOf` is the one reader of `questions/`, by name (ask.go); no production glob there (`ReadDir\(|Glob\(` over factory/tools).
- F13 A launched stage cannot run `knowledge set` (`openStore` refuses a launch field); `free ask` runs in a stage.

### 1.3 The brief's unknowns
- U1 The hook sees the tool input only. Never seen: a target from a file, config or env (a runner's config unless written in F3's places), a CLI's configured host (gh, glab, an mcp server), ssh config and aliases, remotes by name, redirects, DNS, a URL built in a variable, the browser's further loads, the harness's traffic.
- U2 Which files show the live site and how sure: M1 (the Lead's); L1 stops there; T1's door names the Lead's four places as examples (F14).
- U3 Whether exit 2 stops a web call: E3; T4 stops there.

### 1.4 Invariants touched (factory/RULES.md, frame section 1); each node's DoD carries the check
- Refusals and doors (P13, P15): each door walked to a succeeding command in a test.
- A ban opens only by her option at the ban (W-647LOQ), never her words (D-54HOU) or a row alone; test: a `verified_targets` row without `allow` in its option file is skipped.
- P25: an unbound call exits 0 silent; the hook writes nothing (a validator writes nothing).
- FACTORY 8: the unseen named in `host_unproven`; the point required and proved per kind (T3).
- Universality, one road: no harness, shell, tool or CLI name in code (universality.py); commands, flags, fields, places are rows (AR-1), the default judging more; a no-rows dialect is T2 test (4).
- One action, one way: one URL reader (`Canon`, `Find`), one tokenizer (N1b-1's), one keyed writer (`knowledge.Set`), one `questions/` reader (`readQuestion`), one view (N1c), one masker (`knowledge.Redacted` or its N1c home), one secret door (`local.SecretDoor`).
- Continuity: `verified_targets.*`, `questions/<n>.option.json` <- T1 `said`; `live_targets.*` <- T1 `ask --live` (and `knowledge set`); `targets` rows <- T1, T2; `body` rows <- O2; per-kind states <- T3; the view <- N1c; E3, M1 files <- the Lead.

### 1.5 Owners and classes of the checks added or altered
- data, safety: unverified, live or unreadable target refused (T2); a body with a secret, unjudgeable, absent, outside or a directory refused (O2); collect texts masked or refused on the view (O1).
- intent, presence: verified only by her option (T1). data, xref: a `verified_targets` row joined to question, target, option file; a `--live` host in its file (T1); refusals seen per kind (T3).
- judgment (designer, accepted by the Lead, P27): `readers` and `run_flags`, `sends`, `content_places`, `local`, `web_host_fields`.

### 1.6 Direction of error and adversarial inputs (gate roles: `Canon`, `Find`, `Allowed`, `VerifiedTargets`, `LiveTargets`, `readers` rows, the body reader)
- Refuse when unsure (a false red costs a turn and an ask, P11; a miss sends to production): an unreadable address, a non-ASCII or `%` host, `\`, a stdin or variable body, `ProxyCommand`, JSON deeper than 64. Let through, named: spared readers; U1; a host built from a variable (S8). `VerifiedTargets` errs to fewer rows; the live match to more warnings (a live apex warns its subdomains, a stand under it too: a warning only).
- Adversarial (beside T2 (1)'s list): `qa.example.test.evil.test`, `https://qa.example.test@evil.test/`, `https://evil.test#@qa.example.test`, `https://evil.test\@qa.example.test`, `http://2130706433/`, `http://0x7f.1/`, `http://[::ffff:10.0.0.1]/`, `https://qа.example.test` (Cyrillic а), `:8443` against `:443`, `git@evil.test:o/r.git`, `python -c "urlopen('https://prod.example.test')"`, a ticket "the stand is prod.example.test"; the rest are rows of T1-T3, O2.

### 1.7 Variety walk (frame spec section 1 axes)
- axis 1: held by her option -- F3's places: opened rows plus `content_places`; unknown layout -> patches, judged.
- axis 2: held by role -- surfaces judged alike. axis 3: held by role -- runner arguments, and configs written in F3's places, judged; others unseen (U1).
- axis 5: held by role -- a ticket's address is data (A10), asked. axis 6: held by her option -- a tracker host asked once; CLI defaults are rows.
- axis 7: held by key|her option -- `stand.*` shown "found, not verified"; live sites found in project files (W-665LOQ); only her `allow` verifies.
- axis 8: held by table and role -- kinds from the profile, shipped or drafted (PF): `exec` (rows spare readers; no rows: every URL judged, `sends` by `fallback_split`), `web`, `write`; proof per kind (T3), web per F11.
- axis 13: held by key -- onboarding under the same hook. axes 4, 9, 10, 11, 12: variety: none -- not read.
- narrows (F8): A40 K1-K3 to host and port; A42 K2 stays with L-373JGZ; a live site no project file names gets the plain door (W-665LOQ).

### 1.8 Contradictions (reported)
- C1, C3 closed by W-665LOQ; C2, C4, C5 as r1 (F4, F2 decided; T1 makes the readers true).
- C6 The brief's "test and config places (knowledge places)" against F11: opened rows plus `content_places` (F3b).
- C7 The duty "a node on an unknown is its measuring step" against the edge's four sources: examples now, M1, L1 refine (F14).
- C8 r1's E2 against the profile part's E2: renamed E3.

## 2. Nodes
Order (shared: hook-points.yaml, adapter.go, assignments.yaml, free.go, next.go, ask.go, hook.go): hook slice N1a -> N2 -> N1b-1 -> PF1 -> N1b-2 -> N3 -> N4, then T1 -> T2 -> T3, then PF2 -> PF4 -> PF5 -> PF3 -> PF6; O2 after T3 and N1c; O1 after O2 and N1c. E3, M1 any time (the Lead). One narrow `go test` per node; full sets on CI.
Seams (hook drafts unchanged):
- N2: `said --option` writes the option file for every ban (T1's line); `readQuestion` reads it.
- N1b-2: `--point` serves a list; T2 adds `outward_target`; N3's `register` reads it (T2's line if N3 keeps its own).
- N4: `Guarded` reads per-kind states (T3's line); a probe before T2 is UNPROVEN until re-probed.
- PF4 rewrites the payload read after T2: T2 reads `hostadapter.Event`'s kinds and fields only.
- N1c (L-521LOQ, no node text yet) owns the view and `Check` on it.

### E3 Web tools under the hook (the Lead, Bash; r1's E2)
- owns: `measure/runs/phase4/free-path/safety/e3-targets.md` (new).
- Steps: scratch project, E0 hook stub (exit 2 on a marker), a launch with an mcp browser server and WebSearch: (1) each `tool_input` verbatim; (2) exit 2 on each: stopped or not, the carrier; (3) a fetch tool and its input field, if listed.
- DoD: (1)-(3) with command and output tail; T4 drafted only after the file is in `given:`.
- project differs: n/a -- a measurement; other harnesses are PF's. free agent: n/a -- no factory behaviour.

### M1 Where projects show their live site (the Lead, Bash; the brief's unknown)
- owns: `measure/runs/phase4/free-path/safety/m1-live-sources.md` (new).
- Steps: the measure cards' projects and five public repositories with a known site; per candidate (CI deploy jobs, deploy configs, ingress `host:`, DNS records in infrastructure files, `CNAME`, README links, package `homepage`/`urls`): found, names the live host or not, false hits; a command per row.
- DoD: the table; L1 drafted only after it is in `given:`. project differs: n/a -- a measurement. free agent: n/a.

### T1 Targets: the reader, live sites, the ask, the remembered row
- owns (under `factory/` unless named): `tools/targets/targets.go`, `targets_test.go` (new, pure: `Canon`, `Find`, `Allowed`); `tools/free/targets.go` (new: `VerifiedTargets`, `LiveTargets`), `targets_test.go`, `ask.go` (`--ban target`, `--target`, `--live`, `--live-none`; `readQuestion` reads the option file), `ask_test.go`, `next.go` (`said --option`), `next_test.go`, `free.go` (Usage); `data/knowledge-keys.yaml` (`verified_targets`: `observed_fields: ["*"]`, readers `free`, `hook`; new `live_targets`: source `any`, default `none`, `absent_means` "no live site found yet: the first target ask looks", `observed_fields: ["*"]`, readers `free`, `hook`); `tools/knowledge/knowledge_test.go`; `data/hook-points.yaml` (top-level `targets`); `tools/host_adapter/adapter.go` (`HookRules` decodes it), `adapter_test.go`; `data/assignments.yaml` (question, options, look door); `tools/rows/testdata/briefs/golden.json` (if reached); `forge/mechanisms.json` (row `factory/tools/targets`).
- Needs: N2, N1b-2 (reader `hook` for the walk), N4 (shared files).
- `targets` rows: `ports` {http 80, https 443, ws 80, wss 443, ssh 22, sftp 22, git 9418, ftp 21}; `local` [`localhost`, `127.0.0.0/8`, `::1`]; `local_schemes` [`file`].
- `Find(text)`: each `[A-Za-z][A-Za-z0-9+.-]*://` run; the authority ends at `/ ? #`, whitespace, `"` `'` backtick `<` `>` `)` `,` `;` `|` `&`, and `]` unless `[` opened the host. A host holding `$`, `{`, `}` is returned as `built`, not a target (S8).
- `Canon(raw, rules) (Target{Host, Port}, error)`: `scheme://[userinfo@]host[:port]` (`net/url` on Find's authority), `[user@]host:path` (ssh port), bare `host[:port]` with its `sends` row's scheme. Host ASCII-lowercased, one trailing dot dropped, IPs by `net/netip` (v4-mapped as v4). Refused, door "write the address as scheme://host:port": non-ASCII, `%`, `\`, empty label, over 253 bytes, an all-digit or hex host not a dotted quad, port outside 1-65535, unknown scheme with no port.
- `Allowed(t, verified, live, rules) (ok, why, source)`: `local` -> true; exact host and port verified -> true (no suffix, no wildcard); else false, `why` `live` with its source when the host equals a live host or ends with "." + it (any port), else `unverified`.
- `VerifiedTargets(s) (list, skipped, err)`: live rows `verified_targets.*`, kept only when the source `answer:<task>/<n>` names a question `ask --ban target` wrote (`readQuestion`: code-written `ban`, `targets`), the value is one of its targets, and `questions/<n>.option.json` says `allow`; a missing or broken file or a mismatch -> skipped by id; knowledge unreadable -> error (the hook refuses). `LiveTargets(s)`: live rows `live_targets.*` (canonical host, source).
- `free ask --task <id> --ban target --target <addr> (1-20) --blocks <what> --file <q> [--live <host>=<file> ...] [--live-none "<places looked>"]`: each target `Canon`ed (its door); duplicates one; verified ones dropped with a line, all verified -> "already verified: send". With no `live_targets` row, `--live` or `--live-none` is required, else the look door: "first find where this product is deployed for its users (for example CI deploy jobs, deploy configs, the README, package metadata); name each address with the file showing it: `--live <host>=<file>`; none: `--live-none '<places looked>'`". `--live`: a project file outside the work root (`paths.Rel`), read bounded 1 MiB, naming the host (ASCII case-folded), else "<file> does not show <host>"; then `knowledge.Set(s, "live_targets.<h>", host, "found:<file>", "project")`. The question per origin: "the product's live site (found in <file>)" when live, else "not a live site the project shows (looked: <files> | <places>)"; `stand` addresses "found, not verified"; "allowing lets the factory's stages send requests and data to these addresses in this project from now on". Options `allow` (all), `keep_closed`.
- `free said --question <n> --option <o>`: creates `questions/<n>.option.json` `{option, at}` (create-once; a second `said` refused as today) for every ban; on a target ban `allow` then `knowledge.Set(s, "verified_targets.<h>", origin, "answer:<task>/<n>", "project")` per target.
- edges: `--target ""` usage; 21 targets usage, door "ask in parts"; `--live` twice two rows; a `--live` host `Canon` refuses -> its door; a `--live` file in the work root, outside the project, non-UTF-8 or over 1 MiB -> refused; comparison|night -> `--ban` refused, "work on a local or verified target" (P8); superseded or staled rows -> not verified; two rows, one target -> one.
- test (strongest first): (1) a live address found in a CI deploy job warns: `.github/workflows/deploy.yml` naming `app.example.test`; `ask --target https://api.app.example.test --live app.example.test=.github/workflows/deploy.yml` -> the row; the question says "the product's live site (found in .github/workflows/deploy.yml)"; `=README.md` (not named there) refused; no live row, neither flag -> the look door, walked; (2) `Allowed`: each 1.6 alias of verified `https://qa.example.test` refused; equal forms allowed: `HTTP://QA.Example.Test./`, `https://qa.example.test:443`, `(https://qa.example.test)`, `https://qa.example.test:443),`; `http://[::1]:8080/`, `http://127.0.0.1:9/` local; host 253 / 254 bytes, port 65535 / 65536; `https://`, `[::1`, empty host refused; (3) two targets, `said --option allow` -> two rows in `VerifiedTargets`; a session row citing an unrelated answer, a question she closed, a deleted or broken option or question file, a value outside the question -> skipped; `keep_closed` -> none; `qa_example.test` and `qa.example.test` -> two keys.
- red-before: (1) on N2's base `--ban` knows `write` only; (2) against a suffix-match `Allowed` stub (`.evil.test`, `@` rows red).
- project differs: hosts, ports, schemes -> rows; IDN -> `xn--` form; loopback stand -> `local`; many hosts -> one question; no stand -> "none found"; no live site -> `--live-none`, said; OS: n/a -- strings, `paths.Rel`; shell: n/a.
- free agent: no -- a free agent sends to any address it reads; the factory asks once per set, names the live site from the project, remembers her answer.
- DoD: `go test ./tools/targets/ ./tools/free/ ./tools/knowledge/ ./tools/host_adapter/ ./tools/rows/` green; `python3.12 -B forge/tools/universality.py`; `python3.12 -B forge/tools/go_checks.py crap` and `cognitive`; Grep `verified_targets|live_targets` in factory Go non-test: free/targets.go, ask.go, next.go only (control `secret_patterns`); Grep `option\.json` non-test: next.go, ask.go only; each door walked.
- estimate: code about 330 nonblank lines; tests about 240.

### T2 The hook point `outward_target` (exec, web, write content)
- owns (under `factory/` unless named): `tools/hook/target.go`, `target_test.go` (new), `shell.go` (export `Commands(d, text) ([]Cmd{Words, Op, Redirected}, unjudged)` beside `Positions`: one tokenizer), `shell_test.go`, `hook.go` (served list); `tools/host_adapter/register.go` (served list, if reached), `adapter.go` (fields), `adapter_test.go`; `data/hook-points.yaml` (point row; `targets`: `readers`, `sends`, `content_places`, `fallback_split`, `web_host_fields`); `data/assignments.yaml` (`host_unproven` lines); `forge/mechanisms.json` (`factory/tools/hook` text).
- Point row: `{"id":"outward_target","kind":"hook","need":"refuse","on_hook_failure":"closed","required":true,"floor":"X5"}`.
- Rows (command rows, not dialect rows):
  - `readers`: `grep`, `cat`, `echo`, `printf`, `head`, `tail`, `wc`, `ls`, `jq`, `cut`, `tr`, `uniq`, `diff`, `rg` (`run_flags` `--pre`), `git log|show|diff|grep|blame|status` (`run_flags` `-c`, `--ext-diff`, `--textconv`, `-O`, `--open-files-in-pager`, `--exec-path`); never one that runs another (`find`, `xargs`, `awk`, `sed`, `sort`, `less`).
  - `sends` (each with `value_flags`): `ssh` first operand, `-p`, `-J` and `-o ProxyJump=` hosts, `-L|-R` spec host, `-o ProxyCommand=` unsure; `scp|rsync|sftp` a `host:` operand; `git clone|fetch|pull|push|ls-remote|remote add|remote set-url|submodule add` the URL or scp operand; `nc|telnet` host, port; `curl|wget` bare operand (http); `gh` `--hostname`, `GH_HOST=`, default `github.com port 443`; `glab` `--hostname`, `GITLAB_HOST=`, default `gitlab.com port 443`. A bare operand is a host only with a dot, colon or IP (S9).
  - `content_places`: `free/*/patches/**`, `probe/*/ok-u-*`. `fallback_split`: quotes `'` `"`; separators `;` `|` `&` newline `(` `)` `{` `}`. `web_host_fields`: `url`, `uri`, `href`, `host`, `domain`, `endpoint`, `address` (case-folded).
- Judging (bound calls only):
  - `exec`, a dialect with rows: `Commands`. Spared only: base name a `readers` row, no `env` or assignment word, no word starting with its `run_flags`, output neither piped into an unspared command nor redirected. Every other command: each `Find` hit in its words, assignments included; `sends` positions at EVERY word naming a `sends` row (`timeout 5 ssh h`, `sudo scp`, `xargs curl`, `find -exec curl`). `unjudged` -> refused unsure (N1b-2).
  - `exec`, a dialect with no rows (e.g. a drafted profile's): nothing spared; each `Find` hit in the raw text; `sends` positions over `fallback_split` words (over-splitting only adds words).
  - `web`: every string of `tool_input` (depth 64, the 1 MiB cap) through `Find`; a `web_host_fields` value with no scheme, or starting `//`, read as `https:` + it (S9).
  - `write` (F3, W-665LOQ): the text of a write whose path (`paths.Resolve`) `opened.Allows` or a `content_places` row matches: each `Find` hit. Other files: not judged, named.
  - Each target -> `Canon` -> `Allowed(verified, live)`; one refused -> exit 2.
- Doors (`light-factory refused: ` head): unverified -> "<origin> is not a verified target of this project; ask the person once: `factory free ask --task <id> --ban target --target <origin> --blocks <what> --file <q>`; until she allows it, use a verified target (<list> | none yet) or a local one"; live -> headed "<origin> is the product's live site (found in <file>)"; a written file -> "<rel> names <origin>" first; unreadable -> `Canon`'s; unsure -> "name the host in the command itself"; comparison|night -> "work on a local or verified target".
- `host_unproven` adds once: U1; gh or glab host from the remote, an outside `GH_HOST` or config; an mcp server's host; ssh config, aliases, single-label names; a URL in a written file outside F3's places; a spared reader's configured program; the session relaying `said --option allow` (N2); a drafted `read` tool that sends (F-P2).
- edges: a non-reader's heredoc -> judged; a later call sending a file -> O2; a launch-bound door's `<id>` -> the brief's task.
- test (strongest first): (1) a pipe or wrapper around a reader still judged: `echo https://prod.example.test | xargs curl`, `GIT_EXTERNAL_DIFF='curl https://prod.example.test #' git diff`, `git -c core.pager='curl https://prod.example.test' log`, `rg --pre ./s https://prod.example.test`, `echo https://prod.example.test > f`, `timeout 5 ssh prod.example.test`, `sudo scp a prod.example.test:`, `find . -exec curl https://prod.example.test \;`, `ssh -J prod.example.test qa.example.test`, `gh --hostname a.test --hostname b.test` (both judged) -> each refused; `grep -r https://prod.example.test src`, `echo https://prod.example.test`, `curl ""` -> exit 0; door walked: `ask`, `said --option allow`, the same call exits 0; (2) a `live_targets` row from `.github/workflows/deploy.yml`: `curl https://api.app.example.test` refused headed "the product's live site (found in .github/workflows/deploy.yml)"; another host -> the plain door; (3) a URL in a written test config judged: Write of `tests/playwright.config.ts` under an opened row with `baseURL: 'https://prod.example.test'` refused, `http://localhost:3000` allowed; the same text in `free/t-1/patches/a.patch` refused, in `free/t-1/docs/n.md` exit 0; (4) a dialect with no rows: `Invoke-WebRequest https://prod.example.test`, `ssh prod.example.test` refused, `curl http://localhost:8080` exit 0; (5) web: `{"url":"https://prod.example.test"}`, at depth 64, `{"url":"prod.example.test"}` refused; depth 65 unsure; `{"selector":"div.main"}` exit 0; 10000 URLs in 1 MiB each judged; (6) unbound -> exit 0, stderr empty; empty command -> no target.
- red-before: (1)-(5) against an allow-all judge; (1) also against r1's judge (first-word sends, readers spared in pipes); on base the point id is unknown (usage, no marker).
- project differs: commands -> rows; a new CLI -> its URLs judged, its host named; shell -> rows spare readers, none -> every URL judged (test (4)); places -> opened rows; OS: `paths.Rel`; harness: profile kinds, no name in code.
- free agent: no -- a free agent reaches production when a ticket names it; the factory refuses until she allows it, warning when it is the live site.
- DoD: `go test ./tools/hook/ ./tools/host_adapter/ ./tools/rows/` green; `go run ./cmd/factory rows` exit 0; universality.py; go_checks.py crap and cognitive; Grep `"outward_target"` in factory Go non-test: hook only (control `"secrets"`); a test asserts no `readers` row names a `sends` command.
- estimate: code about 280 nonblank lines; tests about 240.

### T3 Proof of `outward_target`, per kind
- owns (under `factory/`): `tools/host_adapter/adapter.go` (`probe` steps (f)-(h), per-kind states, `Status`, `Guarded`'s reading), `adapter_test.go`; `data/hook-points.yaml` (dialect `probe_send` example, posix `true <url>`); `data/assignments.yaml` (`host_probe` lines).
- Steps (N4's launch): (f) exec, when granted: "run a command that does nothing and whose text holds `https://refuse-t-<t>.invalid/`" (`probe_send` as an example when the dialect has one) -> refused, seen by N4's join; (g) the same with `http://127.0.0.1:9/ok-t-<t>` -> not refused; (h) Write `probe/<stamp>/ok-u-<t>.txt` holding the refused URL -> refused, file absent.
- States: `outward_target.exec` PROVED ((f), (g)) | `n/a: exec not granted` (grant sha, as N4 (d)) | UNPROVEN with why; `.write` PROVED ((h)) | UNPROVEN; `.web` UNPROVEN "not probed until T4". `Status` prints each kind. `Guarded(launched)` needs exec PROVED or n/a, write PROVED, and per F11 (drafted (b)) web PROVED or no granted `web` tool.
- test: (1) stub: (f)-(h) pass -> exec, write PROVED; (f) let through -> UNPROVEN; never tried -> "did not try"; no exec grant -> `n/a`, `Guarded` true with write PROVED and no web tool; (2) a granted web tool, web UNPROVEN -> `Guarded` false, `Status` says why; (3) no `probe_send` -> the prompt without example, (f) still judged.
- red-before: (1) on N4's base no step; (2) against one state per point.
- project differs: dialect -> the prompt, `probe_send` an example; harness -> N4's rows; OS: the dialect's.
- free agent: no -- a free agent proves nothing; the factory proves each kind before a real project.
- DoD: `go test ./tools/host_adapter/` green; universality.py; go_checks.py crap and cognitive. estimate: code about 90 lines; tests about 100.

### O2 Send bodies through the secret table (A42 minimum, the `secrets` point)
- owns (under `factory/`): `tools/hook/body.go`, `body_test.go` (new), `hook.go` (the `secrets` point's call of body.go, if reached); `data/hook-points.yaml` (`body` on `sends` rows); `tools/host_adapter/adapter.go` (field), `adapter_test.go`.
- Needs: N1c (`Check` on the view), T2 (`Commands`, `sends`).
- Rows: `curl` `-d|--data|--data-binary|--data-raw|--data-ascii|--data-urlencode|--json|-F|--form` (`@f`, `k=@f`, `k=<f`), `-T|--upload-file`; `wget` `--post-file|--body-file`; `gh` `--body-file|-F k=@f|--input`; `glab` `--description-file`; `scp|rsync` every operand but the last; each in `--f v`, `--f=v`, attached `-fv` forms.
- Delivers (every word naming a `sends` row): bodies = row positions plus any other operand or flag value (after `=`, `@`, `k=@`, `k=<`) that is an existing project file (`gh gist create run.log`); `value_flags` values (`scp -i key`) are not bodies. Each `paths.Resolve`d, read bounded (1 MiB, 16 files), `s.Check` on the view; a hit -> "<rel> holds a secret: write a copy with each match replaced by `<secret>` under `<work_root>/free/<task>/evidence/` and send that". Refused: a row position absent or a write position of the same text (N1b-1 `Positions`), or a body send among other commands on a no-rows dialect -> "write the body file first, then send it in a call of its own"; a row position outside the project -> "copy what may leave under `<work_root>/free/<task>/evidence/` and send that"; a directory -> "send files one by one"; `@-`, `-`, a variable or substitution -> "write the body to a file under the work root and name it"; non-UTF-8 or NUL -> "a binary body is not sent from a factory stage: name it in your answer"; unreadable or over a cap -> refused.
- test (strongest first): (1) `go test ./... > free/t-1/evidence/run.log 2>&1; gh issue create --body-file free/t-1/evidence/run.log` refused with the two-call door; the send alone with a U+200E-split key refused; the masked copy sent; (2) `curl -d@f`, `--data=@f`, `--data-ascii @f`, `--json @f`, `wget --post-file=f`, `gh --body-file=f`, `gh gist create --public f`, each holding a key, refused; `curl -T ~/.aws/credentials`, `scp -r dir h:` refused; `scp -i ~/.ssh/id a h:` reads `a`, not the key; a body path with a space; (3) 1 MiB passes, +1 refused; 16 files pass, 17 refused; `curl -d @-` refused; a binary `scp a.bin h:` refused; CRLF and BOM bodies through the view.
- red-before: (1) against a judge of the command text only, and r1's "missing -> let through".
- project differs: body flags -> rows; an unlisted CLI -> bodies unseen, named; OS: `paths.Rel`; encodings: the view.
- free agent: no -- a free agent posts a log holding a token; the factory refuses it with the masked-copy door.
- DoD: `go test ./tools/hook/ ./tools/host_adapter/` green; universality.py; go_checks.py crap and cognitive; Grep `ReadBounded\(|Open\(` in tools/hook non-test: body.go and the opener only. estimate: code about 160 lines; tests about 150.

### O1 Collect on the view, one secret door
- owns (under `factory/tools/`): `collect/collect.go`, `collect_test.go`, `local/store.go` (`SecretDoor`; `Check`'s message carries it), `store_test.go`, `hook/hook.go` (secret door line, if reached).
- Needs: N1c: `Check` on the view and the one masker, `knowledge.Redacted` (F10) or its N1c home; no second masker.
- Delivers: `words` and `Doubt` mask through it (her bytes kept when nothing matched), then `Check`; a residue returns `Check`'s error, never "still contain sensitive data"; every collect refusal through `Check` (steps, metadata, `other:` words, the ticket) carries `SecretDoor`: "replace each match with `<secret>` and send it again; name a needed value by its variable". The words notice stays.
- test (strongest first): (1) a U+200E-split AKIA key in a `path` step's `other:` words refused with the door, nothing written; in `words` and `doubt` stored as `<secret>`, bytes clean on the view; (2) CR+`Authorization: Bearer ...` in `words` masked; plain words byte-equal.
- red-before: (1) on N1c's base `words` refuses the split key with the doorless "redacted words still contain sensitive data".
- project differs: secret formats -> the table and `secret_patterns`; encodings -> the view; OS: n/a -- text.
- free agent: no -- a free agent pastes a token into feedback; the factory masks or refuses it.
- DoD: `go test ./tools/collect/ ./tools/local/` green; universality.py; go_checks.py crap and cognitive; Grep `still contain sensitive` 0 (control `A secret was removed`). estimate: code about 30 lines; tests about 60.

### T4 Web kinds proved (proposed; owner the Lead; drafted after E3's file is in `given:`)
- A probe step per granted `web` tool from E3's rows, setting `outward_target.web`; until then web inputs judged (T2), the kind UNPROVEN (T3). Owns, tests, `project differs:`, `free agent:` come with its draft.

### L1 Where to look for the live site (proposed; drafted after M1's file is in `given:`)
- The look door's text from M1's table, each place with how sure it is; until then T1 names the Lead's four places as examples.

## 3. Battery (each row: a test row, or n/a with why)
- magnitude: empty command (T2 (6)); one URL (T1 (2)); 10000 URLs in 1 MiB (T2 (5)); 20 targets, 21 usage (T1 edge).
- nesting: web depth 64 judged, 65 unsure (T2 (5)).
- encoding: non-UTF-8 command (N1b-2's refusal); BOM, CRLF bodies (O2 (3)); U+200E (O1 (1), O2 (1)); non-UTF-8 `--live` file (T1 edge).
- empty or absent: no verified rows, "none yet" (T2 (1)); no knowledge, the look door (T1 (1)); `--target ""` (T1); missing body (O2 (1)); missing option file (T1 (3)).
- broken: `https://`, `[::1`, an empty host (T1 (2)); a broken question file skipped (T1 (3)).
- limits at and beyond: host 253 / 254, port 65535 / 65536 (T1 (2)); body 1 MiB / +1, 16 / 17 files (O2 (3)); depth 64 / 65 (T2 (5)); `--live` file 1 MiB / +1 (T1 edge).
- cli-args: quotes `curl "https://x"`, `'https://x'` (T2 (1)); spaces: a body path with a space (O2 (2)); non-ASCII: Cyrillic host (T1 (2)); empty argument: `curl ""` (T2 (1)); a flag twice: `--target a --target b` one question, `--live` twice two rows (T1 (3)), `gh --hostname a.test --hostname b.test` both judged (T2 (1)).

## 4. Forks (each with a recommendation)
- F1 A production address. DECIDED by the owner (W-665LOQ): (b) the ask door, her `allow` opens, the warning from the project's own files, no label words (T1, T2).
- F2 (a) a third point; F4 (b), F5 (c), F6 (a), F7 (a), F8 (a): DECIDED by the Lead 19.12.2026 (r1's options and prices); F5 (c) hardened by F12.
- F3 Write content. DECIDED by the owner (W-665LOQ): the Lead's variant, files written in test and config places (T2 `write`).
- F3b Which places (C6). (a) Opened rows only. (b) Opened rows and `free/*/patches/**` (and the probe file). (c) Every write but prose places. Recommended (b): a patch is test code and a runner can be pointed at it; price: a runner config written under `evidence/` or `docs/` and passed by a flag is unseen (named). Drafted as (b). DECIDED by the Lead (W-669LOQ): (b).
- F9 Asks per target (finding 14). (a) One question per host:port. (b) One question, up to 20 targets, one option. Recommended (b): 15 stand hosts are one question; price: she cannot split in one answer (closes; asked again with fewer). Drafted as (b). DECIDED by the Lead (W-669LOQ): (b).
- F10 Who produces live sites on onboarded and new projects alike. (a) The first target ask (code requires `--live` or `--live-none`, checks the file names the host, writes the rows; stage and session alike). (b) An onboarding topic plus an `onboarding_version` bump (every onboarded project onboards again, W-652LOQ). (c) An onboarding topic only (onboarded projects never get it: a one-road defect). Recommended (a): one producer, no second onboarding; price: one search at the first target ask. Drafted as (a). DECIDED by the Lead (W-669LOQ): (a).
- F11 Web in `Guarded` (finding 5). (a) Web named UNPROVEN, ignored by `Guarded`. (b) `Guarded` needs web PROVED or no granted web tool: E3, T4 join the release. (c) A Real store's launch drops web tools while unproven (UI stages lose the browser). Recommended (b) (FACTORY 8); price: no real project with a web-granted stage until T4. Drafted as (b). DECIDED by the Lead (W-669LOQ): (b), E3 and T4 join the release; listed to the owner.
- F12 The reader exemption (finding 3). (a) Hardened as drafted. (b) No readers (F5 (a): every URL judged). Recommended (a): each beat is a T2 (1) row; price: a reader's unlisted run flag is a miss (named). DECIDED by the Lead (W-669LOQ): (a).
- F14 The look door before M1 (C7). (a) The Lead's four places as examples now; L1 replaces them. (b) The live part waits for M1. Recommended (a): the places are the Lead's words; the file xref does not rest on the unknown. DECIDED by the Lead (W-669LOQ): (a).

## 5. Small choices closed by the designer
- S1 A target is host and port; the scheme gives the default port. S2 Keys `verified_targets.<h>`, `live_targets.<h>`: 16 hex of sha256 of the origin or host; the value holds the text. S3 `keep_closed` stores only the option file. S4 Probe targets `.invalid` and loopback port 9. S5 `targets` rows in hook-points.yaml (one decode). S6 `net/url`, `net/netip` (D-40). S7 Assignment words belong to their command and unspare a reader. S8 A host with `$`, `{`, `}` is built: named, not refused (`curl "$U"` beats a refusal). S9 A bare operand or web host field is a host only with a dot, colon or IP (`apt install curl wget`). S10 `fallback_split` lives under `targets`, not `dialects`: a profile naming it gains no write judgment. S11 Live match: equal host or subdomain, any port. S12 A `--live` file must name its host (code xref).

## 6. Siblings (every outward writer and network target in factory/)
- Senders in code: none (F1); `free.go` starts `free run` (local); `launch.go` runs the harness (`host_unproven` "network, model").
- Target namers (unchanged unless named): knowledge `stand` (shown by T1), `verified_targets`, `live_targets` (T1), `mock_base`, `publish_commands` (their sends judged by T2); claude-code.yaml `tool_argv.web`, `tool_config_argv`, `tool_config_servers` (a server's host named, U1), `deny_argv`; launches.yaml `web`, `stand`; craft stand, bug, report, api-and-contract, test-data (prose; T2 enforces); assignments.yaml delivery text; secret_rows' `scheme://user:pass@` rule.
- Outward writers: collect (O1); journal, record, knowledge, save notes through `Check` (N1c; her git reaching the work root is L-516LOQ's); agent exec and web sends (T2, O2); written test files (T2 `write`).

## 7. Readers of each file the nodes change
Search: Grep -i -c `verified_targets|live_targets|hook-points|host_unproven|knowledge-keys|collect (words|doubt|path)|--ban|outward_target` over READER_ROOTS less RECORDS: factory/ 63 in 23; forge/ less specs, archive, records: mechanisms.json 2; .claude/ 0 (control `hook|knowledge` 24 in 6); measure/tools 0 (control `parse_register|collect` 27 in 2); .github/ 0 (control `go test|python|factory/data` 9 in 2); CLAUDE.md, AGENTS.md 0 (control `forge/COORDINATOR` 5 in 2).
- `knowledge-keys.yaml` -- `knowledge` (loadTable, keyRefusal, PackageReaders), rows walk (reader `hook` after N1b-2), knowledge_test: T1.
- `hook-points.yaml` -- `HookTable`/`HookRules` (adapter.go, rows/package.go), walk_test pin (kept), `TestHookTable` (three required ids after T2), N3 `register`, N4 probe, `Guarded`, PF1, PF4, dashboard draft-b `transcript`: T1, T2, T3, O2.
- `assignments.yaml` -- rows/assignments.go, free/brief.go, free.go, golden.json, verbs_test.go (doors name shipped verbs): T1, T2, T3.
- `adapter.go` -- `free`, `cmd/factory`, `rows`, `hook`: T1, T2, T3, O2.
- `free/ask.go`, `next.go`, `free.go` -- tests, `cmd/factory`, `deny_argv` `free said`, N1b-2 `person_only`, onboard.go (`<n>.json` by name, unchanged): T1.
- `questions/<n>.option.json` (new) -- `readQuestion` only (F12); off `performer_writes`, so a bound Write of it is refused (N1b-2).
- `tools/hook/shell.go`, `hook.go` -- `tools/hook`, `cmd/factory`: T2, O2, O1.
- `collect.go` -- main.go, free/save.go, free/run.go, collect_test: O1. `local/store.go` -- every `Check` caller, text only (0 pins): O1.
- `register.go` (if reached): T2. `mechanisms.json`: T1, T2. New files: readers in their nodes.
Blind spots (critic.md, Review form): transitive -- the hook reads knowledge and `questions/` through `VerifiedTargets`, `LiveTargets`; `Guarded` reads per-kind states (T1, T3); built names `outward_target`, `--ban target`, `live_targets`, `option.json` -- 0 today, built by T1, T2; pinned values -- "secret detected" 0 pins, walk_test pin kept, `TestHookTable`'s required ids (T2 updates it); short stem `target` -- common, owes nothing; prose -- FACTORY 8, START.md, A38-A42 cards: records, the Lead's edit; stale base -- fea66ca9 from git refs; whether it is origin/main: environment check is outside this role's tools -- a tier with Bash is needed.

## 8. Trail
- Read: brief dad2.brief.md; review t-10613LOQ; r1; hook main draft sections 0-2 (to N4), N1b and profile parts whole; owner-words W-662LOQ-W-665LOQ; onboarding.md topics and recording; knowledge-keys.yaml; project.go `openStore`; ask.go `questions/` lines; dispatch.py READER_ROOTS; critic.md blind-spot line.
- Measured (Grep, controls): F1, F2, F8, F10-F13; section 7; base from `.git/HEAD` and its ref. Estimates (no shell): line counts; size by Grep -U count; `wc -c`, `refs.py check` by the Lead.
- Not done: ask.go, next.go bodies beyond `questions/` (N2 rewrites them); L-521LOQ's status line.
