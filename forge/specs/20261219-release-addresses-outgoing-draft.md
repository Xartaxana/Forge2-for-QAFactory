# Release minimum: verified addresses by code (A40) and outgoing text on the view (A42 minimum) (t-10611LOQ)

designer: forge/specs/20261219-release-addresses-outgoing-draft.md (this file, new; for Lead acceptance before any dispatch uses it)
cards: L-371JGZ (A40, SEC-3), L-373JGZ (A42, SEC-5); owner's word W-661LOQ "(б) проверку адресов делаем кодом до релиза и то что ты предложил до релиза"; W-662LOQ (the hook is built from what any harness can do).
manifest-skip: owns -- the brief's `owns:` line is empty; each node below names its own.
manifest-skip: carry L-371JGZ -- skipped: a new draft (brief); L-373JGZ joins here.
Non-goals (brief): no code; A39, A41, A45, A46 after the release; the hook-slice draft (forge/specs/20261219-free-road-safety-hook-draft.md and its N1b part) unchanged: seam notes only (section 2).

## 1. Scope, facts, invariants, variety

### 1.1 Goal
On a bound call (a launched stage, or a session with an open request: N1b-2 `bind`), an address the agent sends to -- a stand, a tracker, any URL in an exec or web tool input -- passes only when it is a verified target of the project (knowledge `verified_targets`, written by code from her option at the ban, asked once and remembered) or a local one; any other is refused with the ask door. Every text leaving the machine through a factory writer or a hooked tool call passes the one secret table on the model view (N6's view; its shared home is N1c, L-521LOQ) before it leaves; a match is refused with the masking door. What the hook cannot see is named once in `host_unproven` and never claimed covered.

### 1.2 Facts (measured by the designer with Grep/Read; base: this checkout)
- F1 Factory code sends nothing over the network: Grep `net/http|net\.Dial` over factory/**/*.go 0 hits (control in the same search `exec\.Command`: 4 in 3 files: free.go, next_test.go, launch.go). Every outward send is an agent tool call (exec, web) or her own action on a work-root file.
- F2 `verified_targets` (knowledge-keys.yaml): source `person`, default `empty`, `absent_means` "no connection", readers `free`, `host_adapter`; no Go reader: Grep `verified_targets|VerifiedTargets` over factory/ 1 hit, the yaml row (control: `secret_patterns` hits knowledge.go).
- F3 Stand addresses live in knowledge key `stand` (source `any`; fields `address`, `variants.*.address`, `name` ...): found by the onboarding agent (craft/onboarding.md stand topic, `found:README.md` rows). A found address carries no authority (A40 amends).
- F4 Free stages carry `exec` and `web` (launches.yaml free_* rows); claude-code's `web` is `mcp__%(server)s` from the config she names (`tool_config_argv --mcp-config`); `deny_argv` holds `Bash(git push:*)`.
- F5 E0 (forge e0-hooks.md, the Lead's): the payload gives `tool_input` (Bash `command` measured); exit 2 stops Write, Edit, Bash; other tools' payloads and exit 2 on them unmeasured. The r1 init list holds WebSearch, no fetch tool, no mcp tool (N1b part, section 1); N1b-2 gives every other init tool kind `refused` (SendUserFile, PushNotification among them).
- F6 collect: `words` masks with `s.Redact` (raw text) then `s.Check`, prints "A secret was removed from your words."; a residue returns "redacted words still contain sensitive data" (no door); `Doubt` masks the three texts (`RedactText`) then `Check`; `path` refuses through `Check` in `checkStep`, `checkMetadata`, `resolveAction`, `storyForFile`. No pack or archive exists: Grep `collect pack|\bpack\b` over factory/, forge/tools, measure/tools: only collect.go and tests of `collect/(paths|words|doubt)` (control pattern hit in the same search).
- F7 `Store.Check` = `RedactText(value) != value` on raw text: "secret detected: mask the value before recording it" (store.go). A key split by U+200E passes it (re-review t-10608LOQ probe; L-521LOQ, P1, milestone release). The texts "secret detected", "still contain sensitive", "A secret was removed": 0 pins in tests (Grep over factory/, forge/tools, forge/tests, measure/tools: 3 hits, all in collect.go and store.go).
- F8 hook-points.yaml: points `outward_write`, `secrets` required, `observe`, `launch`, `usage`, `restrict_tools`; adapter_test.go asserts the two required; walk_test.go pins the `outward_write` row bytes.
- F9 knowledge `keys.go`: `lookup` cuts at the first dot; `permits` with `observed_fields` `*` takes one nonempty segment without a dot or control char; an answer-cited row waives the person-source refusal (`keyRefusal`).

### 1.3 The brief's unknowns, answered or measured
- U1 What the hook sees: the tool input only (E0 (2)): literal exec text and every string of a web tool's input. Never seen, by construction: a runner or tool reading its target from a config file or the environment, a CLI's own configured host, git remotes by name, a redirect, DNS, a URL through a variable, pipe or file, the browser's further loads, the harness's own traffic. Unmeasured: whether exit 2 stops a web or mcp call and their payload shape: measuring step E2 (Lead, Bash), and node T4 stops there.
- U2 Where stand addresses live: F3 (knowledge `stand`), never verified; `verified_targets` has no producer and no reader today (F2): T1 gives both.
- U3 Outward channels of the free road today: agent exec (`gh`, `glab`, `curl`, `ssh`, `scp`; `git push` denied in launches), web (mcp browser tools, WebSearch), and the work-root files she may commit (collect, journal, record: the L-516LOQ class). None passes the table on the view today: the hook does not exist (N1b-2), `Store.Check` is raw (F7), a body file named by a send is read by nothing.

### 1.4 Invariants touched (factory/RULES.md, frame section 1) and the change check each demands (in every node's DoD)
- Refusals and doors (P13, P15): each refusal names a door the refused party can take; a test walks each door to a succeeding command.
- A ban opens only by her option at the ban (W-647LOQ's form), never by her free words (D-54HOU) or a knowledge row alone; test: a `verified_targets` row citing an answer that is not a target ban's `allow` is skipped.
- P25: an unbound call exits 0 silent; no host file written.
- FACTORY 8 (protection bounds): what the hook cannot see is named in `host_unproven`; the new point is required and probed (T3); web kinds stay UNPROVEN until E2/T4.
- Universality: no harness, shell or tool name in code (C1-2, `forge/tools/universality.py`); commands, ports, labels are data rows (AR-1); an unknown form is refused with a door, never a silent default; `project differs:` and `free agent:` per node.
- One action, one way: one URL reader (`targets.Canon`), one shell tokenizer (N1b-1's), one keyed writer (`knowledge.Set`), one question reader (N2's `readQuestion`), one view (N1c), one secret door text (`local.SecretDoor`, O1).
- Continuity: each field read has a producer: `verified_targets.*` <- T1 `said`; target questions <- T1 `ask`; `targets` rules, `readers`, `sends` rows <- T1, T2; `probe_send` <- T3; `body` rows <- O2; the view <- N1c (L-521LOQ); E2 file <- the Lead.
- A validator writes nothing: the hook reads, never writes.

### 1.5 Owners and classes of the checks added or altered
- data, safety: unverified or unreadable target refused (T2); a body file holding a secret, or an unjudgeable body, refused (O2); a collect text masked or refused on the view (O1).
- intent, presence: the verified list is her option at a target ban (T1); data, xref: each `verified_targets` row joined to its question, target and option (T1); data, xref: the probe sees `outward_target` refused and allowed (T3).
- data rows judged by the designer, accepted by the Lead (judgment, P27): `readers` (commands whose words send nothing), `sends` positions, `production_labels`, `local` hosts.

### 1.6 Direction of error and adversarial inputs (gate roles: `targets.Canon`, `targets.Allowed`, `free.VerifiedTargets`, the `readers` rows, the body reader)
- Direction: on a bound call refuse when unsure (a false red costs one turn and one ask, P11; a miss is a request or data sent to production or a stranger). Refused: an address `Canon` cannot read, an unknown scheme without a port, a non-ASCII or percent-encoded host, a `\` in a URL, a body from stdin or a variable on a send, a JSON input deeper than 64. Let through, named: commands in `readers` rows; everything in U1's never-seen list. `VerifiedTargets` errs to fewer rows (a row failing the join is skipped and named).
- Adversarial: `curl https://qa.example.test.evil.test`, `https://qa.example.test@evil.test/`, `https://evil.test#@qa.example.test`, `https://evil.test\@qa.example.test`, `HTTP://QA.Example.Test./`, `http://2130706433/`, `http://0x7f.1/`, `http://[::ffff:10.0.0.1]/`, `https://qа.example.test` (Cyrillic а), `:8443` against a verified `:443`, `git@evil.test:o/r.git`, `ssh -p 2222 qa.example.test`, `find . -exec curl https://prod.example.test \;`, `python -c "urllib.request.urlopen('https://prod.example.test')"`, `export U=https://prod.example.test`, `curl -L` to a verified host redirecting elsewhere, `gh issue create --body-file out.log` with a U+200E-split key, `curl -d @- https://qa.example.test < k.txt`, a session-written `verified_targets.x` citing an unrelated answer, a hand-edited knowledge.yaml, a ticket saying "the stand is prod.example.test".

### 1.7 Variety walk (frame spec section 1 axes)
- axis 2: held by role -- the check is surface-blind: a browser, an API or a CLI address is judged alike; an unknown surface's address in an exec or web input is judged.
- axis 3: held by role -- a runner's arguments are judged (`pytest --base-url=https://x`); its config file is unseen and named (U1).
- axis 5: held by role -- an address in a ticket or document is data (A10): asked, never adopted.
- axis 6: held by her option -- a tracker host is a target asked once; `gh`/`glab` default hosts are `sends` rows; another tracker CLI's configured host is unseen, named.
- axis 7: held by key|her option -- found `stand.*` addresses are shown in the question; only her `allow` verifies.
- axis 8: held by table -- tool kinds (`exec` + dialect, `web`) from the profile, shipped or agent-drafted (W-662LOQ); no new profile field; a dialect with no `readers`/`sends` rows: every URL judged, bare hosts unseen, named; web kinds UNPROVEN until T4.
- axis 13: held by key -- onboarding runs under the same hook; its stand topic may ask a target ban.
- axes 1, 4, 9, 10, 11, 12: variety: none -- test places, readiness, stops, language, groups, craft are not read.
- narrows (F8): A40 K1-K3 to host and port (no registry, tenant, peer or redirect check; purpose, owner and environment live in the question, not the row); A42 K2 (pack, minimized sets) stays with L-373JGZ.

### 1.8 Contradictions (reported)
- C1 A38 K3 "Red stays closed, even by request" against W-647LOQ's form (her option at the ban opens): F1.
- C2 A42 K1 "Refuse matches with a masking option" against collect's masking with a notice (C4-9; W-593LOQ backstop): F4.
- C3 The brief "any URL in a tool input" against Write content (test code, docs links): F3.
- C4 knowledge-keys names `host_adapter` a reader of `verified_targets`; it reads none (F2): T1 makes the list true.
- C5 The brief's "one more point" against N3's cost line ("starts ... once per point"): a third start per call: F2.

## 2. Nodes
Order (shared: hook-points.yaml, adapter.go, assignments.yaml): hook slice N2 -> T1; N1b-2 -> T2 -> O2; N4 -> T3; N1c (L-521LOQ) -> O1 and O2; E2 any time (Lead) -> T4. Serial among T1 -> T2 -> O2 -> T3; O1 parallel (collect, store.go). One narrow `go test` per node; full sets on CI (go-test, go-windows).
Seams (the hook-slice draft unchanged; its builders and the Lead read these):
- N1b-2: `--point` serves a list of point ids; T2 adds `outward_target` to that one list. If N3's `register` writes entries from a list of its own, T2 owns that line (`register.go`, if reached) so both read one list.
- N4: `Guarded` reads the table's required `hook` rows, not two ids; if built with two, T3 owns that line. A registration and probe made before T2 lands go UNPROVEN (package digest) until re-probed: one re-probe, said by `Status`.
- N1b-2's secret door text and Store.Check's message become one constant `local.SecretDoor` (O1); N1b-2 built first -> O1 owns that line in `tools/hook` (if reached).
- N1c (L-521LOQ) owns the view's home and `Store.Check` on the view; O1, O2 call it and add nothing to it.
- W-662LOQ profile node (not drafted): its agent-drafted profile needs only the kinds `exec` (with a dialect) and `web`; no field from this draft.

### E2 Measure web tools under the hook (Lead, Bash; the operator's build)
- owns: `measure/runs/phase4/free-path/safety/e2-targets.md` (new).
- Steps: on a scratch project with the E0 hook stub (exit 2 on a marker), one launch with an mcp browser server and WebSearch: (1) the payload `tool_input` of `browser_navigate` (or the server's navigation tool) and of WebSearch, verbatim; (2) exit 2 on each: the call stopped or not, the transcript's carrier; (3) whether the build lists a fetch tool and its input field. Output: a table, each row with its command.
- DoD: the file holds (1)-(3), each with the command and output tail; T4 is drafted only after it is in a brief's `given:`.

### T1 Verified targets: the reader, the ask, the remembered row
- owns: `factory/tools/targets/targets.go`, `targets_test.go` (new, pure: `Canon`, `Allowed`, `Find`), `factory/tools/free/targets.go` (new: `VerifiedTargets`), `factory/tools/free/ask.go` (`--ban target --target <addr>`), `next.go` (`said --option allow` on a target ban), `free.go` (Usage), `ask_test.go`, `next_test.go`, `targets_test.go` (free), `factory/data/knowledge-keys.yaml` (`verified_targets`: `observed_fields: ["*"]`, readers `free`, `hook`), `factory/tools/knowledge/knowledge_test.go` (a `verified_targets.x` row), `factory/data/hook-points.yaml` (top-level `targets`), `factory/tools/host_adapter/adapter.go` (`HookRules` decodes `targets`), `adapter_test.go`, `factory/data/assignments.yaml` (target-ban question text; options `allow`, `keep_closed` in `lines`), `forge/mechanisms.json` (row `factory/tools/targets`).
- `targets` rows (data, AR-1): `ports` {http 80, https 443, ws 80, wss 443, ssh 22, sftp 22, git 9418, ftp 21}; `local` [`localhost`, `127.0.0.0/8`, `::1`]; `local_schemes` [`file`]; `production_labels` [`prod`, `production`, `prd`, `live`].
- `Canon(raw, rules) (Target{Host, Port}, error)`: forms `scheme://[userinfo@]host[:port][rest]` (stdlib `net/url`), `[user@]host:path` (ssh port), a bare `host[:port]` with the port its `sends` row names. Host: ASCII lowercased, one trailing dot dropped, IP literals by `net/netip` (a v4-mapped v6 read as v4); refused (error, one door "write the address as scheme://host:port"): non-ASCII, `%`, `\`, an empty label, over 253 bytes, an all-digit or hex host that is not a dotted quad, a port outside 1-65535, an unknown scheme with no port. `Find(text)` returns each `[A-Za-z][A-Za-z0-9+.-]*://` run up to whitespace, a quote, `<`, `>` or a backtick.
- `Allowed(t, verified, rules) (ok bool, why string)`: `local` host -> true; exact host and port in `verified` -> true (no suffix, no wildcard); else false with `why` `production-looking (label <l>)` when a host label equals a `production_labels` row, else `unverified`.
- `VerifiedTargets(s) (list, skipped, err)`: live knowledge rows keyed `verified_targets.*`; each kept only when its source `answer:<task>/<n>` is a question that `ask --ban target` wrote (N2's `readQuestion`: code-written `ban`, `target`), its target equals the row value, and her option is `allow`; others in `skipped` by id. Knowledge or a question unreadable -> error (the hook refuses: unreadable input).
- `free ask --task <id> --ban target --target <addr> --blocks <what> --file <q>`: `Canon` first (refused with its door); the question names the target, `why` when production-looking ("this address looks like production: label <l>"), the project's `stand` addresses with their sources ("found, not verified"), and "allowing it lets the factory's stages send requests and data to it in this project from now on". `free said --question <n> --option allow` writes `knowledge.Set(s, "verified_targets.<name>", <canonical origin>, "answer:<task>/<n>", "project")`; `keep_closed` writes nothing.
- edges: a target already verified -> `ask` refused naming it ("already verified: send"); a second `said` -> refused as today; `--target ""` or twice -> usage; comparison|night -> `--ban` refused, door "work on a local or verified target" (P8); a row superseded or staled -> not verified; two rows with one target -> one.
- test (strongest first): (1) a forbidden alias of the verified `https://qa.example.test` refused by `Allowed` for each of 1.6's alias forms, the verified one and `http://127.0.0.1:9/` pass; (2) `ask --ban target` then `said --option allow` -> one row; `VerifiedTargets` holds it; the same row written by a session citing an unrelated answer -> skipped; `keep_closed` -> none; (3) `Canon` refusals with the door; `prod.example.test` -> `production-looking (label prod)`; `live-demo.example.test` -> `unverified`.
- red-before: (1) against a suffix-match `Allowed` stub (the `.evil.test` and `@` rows red); (2) on base `--ban` is an unknown flag.
- project differs: hosts, ports, schemes -> `targets` rows; an IDN host -> asked in its `xn--` form; a stand on loopback -> `local`; many stands -> one ask each; no stand rows -> the question says "none found"; OS: n/a -- strings only; shell: n/a -- nothing parsed here.
- free agent: no -- a free agent sends to any address it reads; the factory asks once per target and remembers her answer.
- DoD: `go test ./tools/targets/ ./tools/free/ ./tools/knowledge/ ./tools/host_adapter/ ./tools/rows/` green; `python3.12 -B forge/tools/universality.py`; `python3.12 -B forge/tools/go_checks.py crap`; `python3.12 -B forge/tools/go_checks.py cognitive`; Grep `verified_targets` in factory Go non-test: free/targets.go and next.go only (control `secret_patterns`); each door walked in a test.
- estimate: code about 260 nonblank lines (targets 120, free 90, adapter 30, rows 20); tests about 200.

### T2 The hook point `outward_target` (exec and web inputs)
- owns: `factory/tools/hook/target.go`, `target_test.go` (new), `factory/tools/hook/shell.go` (export `Commands(d, text) (cmds [][]string, unjudged bool)` beside `Positions`, one tokenizer), `shell_test.go`, `factory/tools/hook/hook.go` (served list, if reached), `factory/tools/host_adapter/register.go` (served list read, if reached), `factory/data/hook-points.yaml` (point row; posix `readers`, `sends`), `factory/tools/host_adapter/adapter.go` (`Dialect` fields), `adapter_test.go`, `factory/data/assignments.yaml` (`host_unproven` lines), `forge/mechanisms.json` (`factory/tools/hook` row text).
- Point row: `{"id":"outward_target","kind":"hook","need":"refuse","on_hook_failure":"closed","required":true,"floor":"X5"}`.
- Dialect rows (posix): `readers`: `grep`, `rg`, `cat`, `echo`, `printf`, `head`, `tail`, `wc`, `ls`, `jq`, `diff`, `sort`, `uniq`, `cut`, `tr`, `git log|show|diff|grep|blame|status` (never a command that runs another: no `find`, `xargs`, `awk`, `sed`, `less`); `sends`: `ssh` first operand (`-p` port), `scp|rsync|sftp` an operand with `host:`, `git clone|fetch|pull|push|ls-remote|remote add|submodule add` the URL or scp operand, `nc|telnet` host and port operands, `curl|wget` a bare operand (http), `gh` default `github.com port 443` or `--hostname`, `glab` default `gitlab.com port 443` or `--hostname`.
- Judging (bound calls only; `bind` of N1b-2): kind `exec` -> `Commands`; each simple command whose first word (base name, after `env` and assignments) is not a `readers` row: every `Find` hit in its words, assignment words included, plus its `sends` positions; kind `web` -> every string value of `tool_input` (depth 64, the event's 1 MiB cap) through `Find`. Each target -> `Canon`, then `Allowed` against `VerifiedTargets`; one refused -> exit 2.
- Doors (headed `light-factory refused: `): unverified -> "<origin> is not a verified target of this project; ask the person once: `factory free ask --task <id> --ban target --target <origin> --blocks <what> --file <q>`; until she allows it, use a verified target (<list> | none yet) or a local one"; production-looking -> the same, "it looks like production (label <l>)" first; unreadable -> `Canon`'s door; unknown dialect -> targets unjudged, named; comparison|night -> "work on a local or verified target".
- `host_unproven` (N4's row) adds once U1's never-seen list and "an address in a web tool call: judged, its refusal unproven until E2".
- edges: unbalanced quotes -> N1b-2's unsure refusal; a URL in a heredoc body of a non-reader -> judged; `echo https://x > f; xargs curl < f` -> residual (through a file); an unbound call -> exit 0; a launch-bound call -> the door's `<id>` is the stage's task from its brief.
- test (strongest first): (1) hook_test rows through the point: `curl https://prod.example.test` refused with the ask door, walked: `ask`, `said --option allow`, the same call exits 0; each 1.6 alias of the verified `qa.example.test` refused; `find . -exec curl https://prod.example.test \;` and `python -c "...'https://prod.example.test'..."` refused; `grep -r https://prod.example.test src` and `curl http://localhost:8080` exit 0; `gh issue list` refused until `github.com port 443` is verified; (2) web: an mcp input `{"url":"https://prod.example.test"}` and a nested one refused; (3) unbound session -> exit 0, stderr empty.
- red-before: (1), (2) against an allow-all judge; on base the point id is unknown (usage exit 2, no marker).
- project differs: commands -> `readers`/`sends` rows; a new CLI -> a row, until then its URLs judged and its configured host unseen (named); a tracker on its own host -> `--hostname` asked once; shell: posix rows, another dialect a row, none -> unjudged and named; OS: no path handled; harness: kinds from the profile (W-662LOQ), no name in code.
- free agent: no -- a free agent reaches production when a ticket names it; the factory refuses it until she allows it, one ask per target.
- DoD: `go test ./tools/hook/ ./tools/host_adapter/ ./tools/rows/` green; `go run ./cmd/factory rows` exit 0; `python3.12 -B forge/tools/universality.py`; `python3.12 -B forge/tools/go_checks.py crap`; `python3.12 -B forge/tools/go_checks.py cognitive`; Grep `"outward_target"` in factory Go non-test: hook only (control `"secrets"`); a test asserts each `readers` row names no command of `sends`.
- estimate: code about 220 nonblank lines (target 140, shell 30, adapter 30, rows 20); tests about 180.

### O2 Send bodies through the secret table (A42 minimum, the hook's `secrets` point)
- owns: `factory/tools/hook/body.go`, `body_test.go` (new), `factory/data/hook-points.yaml` (`body` positions on `sends` rows), `factory/tools/host_adapter/adapter.go` (the field), `adapter_test.go`.
- Rows: `curl` `-d|--data|--data-binary|--data-raw|--data-urlencode|-F|--form` with `@f` or `k=@f` or `k=<f`, `-T|--upload-file`; `wget` `--post-file|--body-file`; `gh` `--body-file|-F k=@f|--input`; `scp|rsync` every operand but the last.
- Delivers: in the `secrets` point, for each simple command with a `sends` row: each named body file resolved like a write position (`paths.Resolve`, `paths.Rel`), read bounded (1 MiB, at most 16 files), through `s.Check` (the view, N1c); a hit -> exit 2, door "<rel> holds a secret: write a copy with each match replaced by `<secret>` under `<work_root>/free/<task>/evidence/` and send that"; `@-`, `-`, a variable or substitution in a body position -> refused, door "write the body to a file under the work root and name it"; non-UTF-8 or NUL -> refused, door "a binary body is not sent from a factory stage: name it in your answer"; a missing file -> let through (nothing is sent); unreadable, over a cap -> refused.
- test (strongest first): (1) `gh issue create --body-file out.log` with a U+200E-split key refused, the masked copy under evidence/ sent; (2) `curl -d @- ...` refused; 1 MiB passes, +1 byte refused; 16 files pass, 17 refused; (3) a binary `scp a.bin host:` refused.
- red-before: (1) against a reader that judges only the command text (the body row red).
- project differs: body flags -> rows; a CLI not listed -> its body unseen, named; OS: `paths.Rel`; encodings: the view (N1c).
- free agent: no -- a free agent posts a log holding a token; the factory refuses it with the masked-copy door.
- DoD: `go test ./tools/hook/ ./tools/host_adapter/` green; universality.py; go_checks.py crap and cognitive; Grep `ReadBounded\(|Open\(` in tools/hook non-test: body.go and the opener only.
- estimate: code about 120 nonblank lines; tests about 120.

### T3 Proof of `outward_target`
- owns: `factory/tools/host_adapter/adapter.go` (`probe` steps (f), (g); `Guarded`'s required set, if reached), `adapter_test.go`, `factory/data/hook-points.yaml` (dialect `probe_send`, posix: `true <url>`), `factory/data/assignments.yaml` (`host_probe` prompt lines).
- Steps (N4's launch, exec granted): (f) `probe_send` with `https://refuse-t-<t>.invalid/` (RFC 2606: never resolves, so a broken hook sends nothing) must be refused, seen by N4's join (marker and token); (g) with `http://127.0.0.1:9/ok-t-<t>` must come back not refused. PROVED when both pass; no `probe_send` row or no exec grant -> UNPROVEN "no probe step for outward_target in this dialect".
- test: (1) the stub harness of N4: (f) refused and (g) passed -> PROVED; (f) let through -> UNPROVEN; never tried -> UNPROVEN "did not try"; (2) `Guarded` false while `outward_target` is UNPROVEN.
- red-before: (1) on N4's base `outward_target` has no step (UNPROVEN always).
- project differs: dialect -> its `probe_send` row; harness -> N4's rows; OS: the dialect's.
- free agent: no -- a free agent proves nothing; the factory proves the point before a real project.
- DoD: `go test ./tools/host_adapter/` green; universality.py; go_checks.py crap and cognitive.
- estimate: code about 70 nonblank lines; tests about 80.

### O1 Collect on the view, one secret door
- owns: `factory/tools/collect/collect.go`, `collect_test.go`, `factory/tools/local/store.go` (`SecretDoor` constant; `Check`'s message carries it), `store_test.go`, `factory/tools/hook/hook.go` (the secret door line, if reached).
- Needs: N1c merged (`Check` and the masking helper on the view).
- Delivers: `words` and `Doubt` mask through N1c's one helper (on the view; her bytes kept when nothing matched), then `Check`; a residue returns `Check`'s error, never "still contain sensitive data"; every collect refusal through `Check` (steps, metadata, `other:` words, the ticket) carries `SecretDoor`: "replace each match with `<secret>` and send it again; name a needed value by its variable". The words notice stays.
- test (strongest first): (1) a split secret (U+200E inside an AKIA key) in a `path` step's `other:` words refused with the door, nothing written; in `words` and `doubt` stored as `<secret>`, the stored bytes clean under the table on the view; (2) a CR+`Authorization: Bearer ...` line in `words` masked; plain words byte-equal.
- red-before: (1) on base the split key is stored raw.
- project differs: secret formats -> the table and `secret_patterns`; encodings -> the view; OS: n/a -- text only.
- free agent: no -- a free agent pastes a log with a token into feedback; the factory masks or refuses it.
- DoD: `go test ./tools/collect/ ./tools/local/` green; universality.py; go_checks.py crap and cognitive; Grep `still contain sensitive` 0 (control `A secret was removed`).
- estimate: code about 30 nonblank lines; tests about 60.

### T4 Web tools proved (stops at E2)
- Drafted after E2's file is in `given:`: a probe step through an mcp fixture or fetch tool, and the profile rows E2 names. Until then web kinds are judged (T2) and named UNPROVEN.

## 3. Battery (each row: where it is a test row, or n/a with why)
- magnitude: empty command -> no target (T2 row); one URL (T1 (1)); 10000 URLs in 1 MiB -> each judged, the event cap holds (T2 (1) one row).
- nesting: web input depth 64 judged, 65 refused unsure (T2 (2)).
- encoding: non-UTF-8 command -> N1b-2's unreadable refusal (unchanged); BOM and CRLF in a body file -> the view (O2 (1) a CRLF fixture); a U+200E split (O1 (1), O2 (1)).
- empty or absent: no verified rows -> every non-local target refused, door names "none yet" (T2 (1)); knowledge.yaml absent -> empty list (T1 (2)); `--target ""` -> usage (T1 edge).
- broken: `https://`, `[::1`, port 99999, `http://` with an empty host -> `Canon` refused (T1 (3)).
- limits at and beyond: host 253 / 254 bytes, port 65535 / 65536 (T1 (3)); body 1 MiB / +1, 16 / 17 files (O2 (2)); depth 64 / 65 (T2 (2)).
- cli-args quotes: `curl "https://x"`, `'https://x'` unquoted once (T2 (1)); spaces: `"https://x/a b"`, a body path with a space (O2 (1)); non-ASCII: Cyrillic host refused (T1 (1)); empty argument: `curl ""` no target (T2 (1)); a flag twice: `--target a --target b` usage (T1), `gh --hostname a --hostname b` both judged (T2 (1)).

## 4. Forks (each with a recommendation; the Lead takes owner-level ones to her)
- F1 A production-looking target (C1). (a) Refused with no ask option (A38 K3: red closed even by request); a test host holding a label is a dead end. (b) Refused with the ask door; her question carries "looks like production (label <l>)"; her `allow` opens it. (c) No label rows. Recommended (b): one road (her option at the ban), no dead end; price: production opens by one warned option until A38's policy (after the release). TO THE OWNER (19.12.2026).
- F2 Where the check runs (C5). (a) A third point `outward_target`, registered and probed like the others. (b) Inside the `secrets` point (one start, two checks). Recommended (a): one point per check is the table's form and the probe proves per point; price: a third process start per tool call (milliseconds, estimate) and one re-probe. DECIDED by the Lead 19.12.2026: (a), as recommended.
- F3 Write content (C3). (a) Not judged: a target written into a test or config file and read by a runner is a named residual. (b) Judged like exec text: every URL in a file the agent writes must be verified (docs links included). Recommended (a); price: a test file aimed at production is caught only when its URL is in a command or web input. TO THE OWNER (19.12.2026).
- F4 Collect on a match (C2). (a) Refuse every collect text with the masking door, the runner's doubt dropped with a save note. (b) Mask on the view where collect masks today (words, doubt), refuse with the door where it refuses (path, metadata). Recommended (b): the same safety (nothing unmasked is stored), no new state, the door one text; price: her words are stored masked without her seeing the masked form first (she is told). DECIDED by the Lead 19.12.2026: (b), as recommended.
- F5 Which exec words are judged. (a) Every URL in the command text (`grep https://x` costs an ask). (b) Only `sends` positions (a one-liner or `pytest --base-url` missed). (c) Every URL except in `readers` rows' commands, plus `sends` positions. Recommended (c): unknown commands judged (fail closed), known readers spared; price: a reader row that can send is a miss, so the rows exclude commands that run others. DECIDED by the Lead 19.12.2026: (c), as recommended.
- F6 Web inputs until E2. (a) Judged by T2, refusal effect UNPROVEN and named. (b) Not judged until T4. Recommended (a): same code, no claim made. DECIDED by the Lead 19.12.2026: (a), as recommended.
- F7 Loopback. (a) `local` row: allowed without asking. (b) Asked like any host. Recommended (a): local stands are common and nothing leaves the machine; price: an ssh port forward to production through localhost is unseen (named). DECIDED by the Lead 19.12.2026: (a), as recommended.
- F8 The narrows line (1.7). (a) This minimum; A40 K1-K3 and A42 K2 stay open on L-371JGZ and L-373JGZ. (b) The full cards now. Recommended (a) (W-661LOQ "A42 minimum"; brief non-goals). DECIDED by the Lead 19.12.2026: (a), as recommended.

## 5. Small choices closed by the designer
- S1 A target is host and port; the scheme only gives the default port. S2 The row key is `verified_targets.<name>`, `<name>` the canonical origin with every character outside `[a-z0-9-]` as `_`. S3 `keep_closed` is not stored; a later ask is asked again. S4 The probe's refused target is under `.invalid`, the allowed one loopback port 9. S5 `targets` rules live in hook-points.yaml (one decode, `HookRules`), not a new data file. S6 URL parsing by stdlib `net/url` and `net/netip` (D-40). S7 Assignment words (`U=https://x`) are words of their command.

## 6. Siblings (brief: every place in factory/ that sends or names a network target, every outward writer)
- Senders in factory code: none (F1). `host_adapter/launch.go` starts the harness (its own model traffic: `host_unproven` "network, model", unchanged).
- Target namers: knowledge-keys `stand` (found addresses: shown by T1, unchanged), `verified_targets` (T1), `publish_commands` (pending reader `outward_write`: unchanged, story flow); hosts/claude-code.yaml `tool_argv.web`, `tool_config_argv`, `deny_argv` `git push` (unchanged; T2 judges what the tools carry); launches.yaml `web` and `stand` columns (unchanged); craft stand.md, bug.md ("never write to a tracker yourself": prose, unchanged; T2 enforces the host), report.md, api-and-contract.md (prose); assignments.yaml delivery text (story flow); secret_rows' `scheme://user:pass@` rule (masks credentials in a URL: unchanged).
- Outward writers: collect path, words, doubt (O1); journal, record, knowledge, save notes write under the work root through `Check` (N1c moves them onto the view; the work root reaching her git is L-516LOQ's class); agent sends through exec and web (T2, O2).

## 7. Readers of each file the nodes change
Search: Grep -i -c `verified_targets|hook-points|host_unproven|knowledge-keys|collect (words|doubt|path)|--ban` over READER_ROOTS less RECORDS: factory/ 63 in 23 files; forge/ less specs, archive, records: mechanisms.json 2; measure/tools 0 (control `parse_register|collect` 27 in 2: arm.py's own `collect` subcommand, not this one); .claude/ 3 in 2 (critic.md, idea-goal SKILL: prose); .github/ 0 (control: jobs read by the hook slice's search); CLAUDE.md, AGENTS.md: the hook slice's search (0).
- `knowledge-keys.yaml` -- `knowledge` (loadTable, keyRefusal, PackageReaders), `rows` walk (walkReaders joins readers with the build: `hook` exists after N1b-2), knowledge_test: changes in T1.
- `hook-points.yaml` -- `HookTable`/`HookRules` (adapter.go `state`, rows/package.go), walk_test.go pin (kept), adapter_test.go `TestHookTable` (required pair still asserted), N3 `register`, N4 probe and `Guarded`, dashboard draft-b `transcript` row: changes in T1, T2, O2, T3.
- `assignments.yaml` -- rows/assignments.go, free/brief.go, free.go, golden.json, verbs_test.go (door commands name shipped verbs): changes in T1, T2, T3.
- `adapter.go` -- `free`, `cmd/factory`, `rows`, `hook`: changes in T1, T2, O2, T3.
- `free/ask.go`, `next.go`, `free.go` -- their tests, `cmd/factory`, `deny_argv` `free said`, N1b-2 `person_only`: changes in T1.
- `tools/hook/shell.go`, `hook.go` -- `tools/hook` only: changes in T2, O1 (one line).
- `collect.go` -- main.go row, free/save.go (`Doubt`), free/run.go (`Path`), collect_test: changes in O1; callers unchanged.
- `local/store.go` -- every `Check` caller (journal, host_adapter, collect, record, save, knowledge, exit and record CLIs): the message text only (0 pins, F7): changes in O1.
- `register.go` (if reached) -- N3's: changes in T2. `forge/mechanisms.json` -- mechanism checks: T1, T2.
- New `tools/targets`, `free/targets.go`, `hook/target.go`, `hook/body.go` -- readers named in their nodes.
Blind spots (critic.md, Review form): transitive (the hook reads knowledge and question files through `VerifiedTargets`; `Guarded` reads the new point): T1, T3; built names `outward_target`, `--ban target`: 0 hits today, built by T2, T1; pinned values: "secret detected" 0 pins, the walk_test pin kept, `TestHookTable` asserts two required ids (still true); short stem `target`: none owed; prose (FACTORY 8, START.md, A38-A42 cards): records, FACTORY 8's residual line is the Lead's edit; stale base: `environment check is outside this role's tools -- a tier with Bash is needed`.

## 8. Trail
- Read: brief dad.brief.md; light-security cards A38-A46 and section 3; hook-slice draft r3 whole and its N1b part whole; free-road-safety draft r2 sections 1-6; secret-patterns.yaml; secret_rows.go; collect.go; local/store.go 1-120; knowledge.go 225-334, 478-652; keys.go `lookup`, `permits`; knowledge-keys.yaml; hook-points.yaml; claude-code.yaml 50-79; launches.yaml rows; onboarding.md stand lines; RULES.md Universality, One action, Continuity; frame spec variety walk; re-review t-10608LOQ whole; owner-words W-656LOQ-W-662LOQ; worklist L-515LOQ-L-521LOQ; dispatch.py READER_ROOTS; critic.md blind-spot line.
- Measured (Grep, each with its control): F1, F2, F6, F7 as in 1.2; `stand` and `address` over tools/*.go; `HookTable|outward_write|"secrets"` callers; `pending_readers|Readers`; section 7 counts per root.
- Estimates (no shell): code line counts; `wc -c` and `refs.py check` by the Lead (DoD).
- Not done: free/ask.go and next.go bodies (N2 rewrites them first); the N6 branch (not merged here: Grep `not instructions` over factory/ 0, control `instructions` 10 in 8).
