# Release 1: the simple address check (t-10757IMT r2; W-683IMT, D-86IMT, W-665LOQ)

designer: this file, r2, full rewrite; brief: the scope file's last section.
manifest-skip: owns -- the dispatch's `owns:` is empty; each node names its own.

## 1. Goal
> The check guards an honest agent's mistake. It is not a sandbox. What the text hides is named once as the remainder, and a finding of that class is answered by the remainder line, never by a new rule.

When a shell command's command word is a listed sender and one of its words opens with `scheme://`, its target (host, port) must be local (a data row) or verified by her; else refused with a no-person move, then the ask line. By known targets, never by words in the address (W-665LOQ).
- Direction of error: unsure about a sender's scheme address -> refused; known is never verified.
- Remainder (once, `host_unproven`): a sender not listed (git, package managers, ssh, scp, rsync, a program's config); a word with no scheme (`host:port`, `user@host`, `host:path`); an address built at run time (authority holding `$`, a backtick, `{`, `}`, `*`), in a script or a written file; a `web` call; redirects, DNS; a dialect with no `senders`.
- Variety: axis 1 her option; 3 role; 7 key|her option; 8 table; 13 key; others none. Checks: data/shape `Canon`, `CheckRules`; intent/presence her row; safety (P13) the judge; judgment (P27) rows `senders`, `ports`, `local`.
- Invariants (factory/RULES.md): One action, one way (rows by key, no program name in Go); Refusals and doors; Text shown to a person (assignments.yaml); Universality. Change check: the DoD Greps.

## 2. Nodes
Order (serial): hook command -> registration -> proof -> Node 1 -> Node 2. Paths below `factory/tools/` unless named.

### Node 1: targets as data, her answer, the ask
- Needs: the hook command, registration and proof merged (shared adapter.go, adapter_test.go, assignments.yaml, free.go).
- owns: `opened/target.go` (new: `Target{Host, Port}`, `Address{Scheme, Target, Explicit}`, `Canon`, `Local`, `CheckRules`, `Targets`), `target_test.go`; `opened.go::Row`, `usable`, `Standing`, `Allows`, `opened_test.go`; `host_adapter/adapter.go::hookData`, `RuleSet`, `HookRules`, `adapter_test.go`; `free/ask.go::Q`, `questionsOf`, `banPart`, `optionOffered`, `saidQuestion`, `ask_test.go`; `free/free.go::Usage`, flag `target`, `openedNote`; `factory/data/hook-points.yaml` (`targets`), `factory/data/assignments.yaml` (`target_question`); `forge/mechanisms.json` (opened row).
- Rows: `targets.ports` {http 80, https 443, ws 80, wss 443, ftp 21}; `targets.local` [`localhost`, `127.0.0.0/8`, `::1/128`, `0.0.0.0/32`]; a local host is local on any port.
- `Canon(ports, word)`: the word opens `scheme://` (ASCII letter, then letters, digits, `+-.`; lowercased); the authority runs to the first `/`, `?` or `#`; userinfo to the last `@` dropped; one trailing dot dropped; ASCII lowercase. Refused (door "write it as scheme://host[:port]"): non-ASCII, `%`, `\`; a `[` not opening or `]` not closing the host; bracket content `netip` refuses; a port empty, not digits or outside 1-65535; an empty label; a host over 253 bytes; a label opening `0x`; a host of digits and dots not four decimal fields `netip` takes. Four fields, brackets: `netip` (v4-mapped as v4); other hosts are names. Port: explicit, else `ports[scheme]`, else refused "write the port: scheme://host:port". Empty host: no port -> no target (`file:///x`); a port -> refused.
- `Address.String()` = `scheme://host[:port]` (port when explicit), never userinfo; `Target.String()` = `host:port`. `Local`: a name row equal, or the IP in a prefix row. `CheckRules`: ports 1-65535 under non-empty lowercase keys; local rows non-empty, a `/` row a prefix; `HookRules` calls it; absent `targets` -> error naming hook-points.yaml.
- Store: `Row` gains `Host`, `Port` (`omitempty`). `usable`: a place row (glob, branch, no host) or a target row (host, port 1-65535, no glob, branch). `Standing` keys by glob, branch, host, port together: the last row of a host and port stands; place rows as today. `Allows` skips target rows. `Targets(s)`: standing `allow` target rows; absent store none; unreadable, over `Max`: the error.
- Ask: `free ask --task <id> --ban target --target <a>[,<b>...] --blocks <what> --file <q>`: items `Canon`ed, deduplicated, local dropped; a verified one stays, with "allowed now; keep_closed closes it". Text: row `target_question` (lines allow, keep_closed, allowed-now); fields `options`, `targets`. `optionOffered` offers on glob and branch, or targets. `said --option`: each target `Canon`ed again, one row each.
- edges (invariant): `--target ""` -> "bad or missing value"; `a,,b`, a trailing comma -> "--target holds an empty address" (no row from a guess); 20 asked, 21 -> "ask at most 20 in one question" (bounded); all local -> "all local: send it"; comparison, night -> "nobody is asked in this mode: use a local address, or leave it out and name it in your answer" (no ask unattended); a refusal writes nothing; `--glob` with `target`, `--target` with `write` -> usage; `keep_closed` after `allow` -> not verified (last word); a target row opens no place; torn line skipped, counted by `status`; store `Max` read, `Max`+1 error (fail closed).
- test (strongest first): (1) refused: a U+0430 host, `https://%70rod.x.test`, `http://0x7f.1/`, `http://127.1/`, `http://2130706433/`, `https://a..b/`, `http://[::1`, `http://a]/`, 254-byte host, `:65536`, `:0`, `http://x.test:/`, `foo://x.test`, a host with a port and no scheme; accepted: 253-byte host (and with a trailing dot), `:65535`, `HTTP://QA.X.Test./` = {qa.x.test, 80}, `foo://x.test:9`, `http://db:5432`, `http://cafe/`, `https://me:s3cret@prod.x.test` -> `https://prod.x.test`; local: `http://[::1]:3000`, `http://[::ffff:127.0.0.1]/`; not: `http://localhost.evil.test/`; `file:///tmp/x` none; (2) store: allow, keep_closed {qa.x.test, 443} -> none; allow 443, keep_closed 8080 -> 443 stands; `Allows`, place rows unchanged; `Add` refuses glob with host; torn line; `Max`/`Max`+1; absent; (3) ask `--target https://qa.x.test,http://qa.x.test:8080,http://localhost/` -> one question of two; again after `allow` -> "allowed now"; 20/21; each edge; `status` names targets; (4) `HookRules`: absent `targets`, port 0, 65536, empty local row, bad prefix.
- red-before: all four on base (no `Canon`, glob keys, `--ban` takes `write`, `targets` unknown).
- project differs: hosts, ports, local names are rows; a service name (`http://api:8080`), a private-range address (10.x, 192.168.x), a `.localhost` name, a container host name (`host.docker.internal`): asked once, like a service name; IDN refused, its `xn--` form taken; OS, shell, harness: n/a -- none read.
- free agent: no -- it sends anywhere; here she is asked once per target, her last word kept.
- DoD: in factory/, `go test ./tools/opened/ ./tools/free/ ./tools/host_adapter/`; universality.py; go_checks.py crap, cognitive; Grep `url\.Parse|netip\.` Go non-test: opened/target.go only (control `strings\.Cut`); `opened\.Add\(`: free/ask.go only (control its test).
- estimate: card 170 nonblank code lines (target.go 90, opened.go 10, adapter.go 8, ask.go 50, free.go 12); at the measured 1.18x-1.96x: 200-335; tests about 170.

### Node 2: the point `outward_target` and its proof step
- Needs: Node 1; the hook command's export of the command split (per simple command its words after the prefix words, command word first; `unjudged`); shell.go is not Node 2's.
- owns: `hook/target.go` (new: `outwardTarget`, its door), `target_test.go`; `hook.go::judges`, `Usage`, `ParseArgs`; `host_adapter/adapter.go::Dialect.Senders`, `Dialect.valid`, probe step `refuse_send` (the proof node's step list), `adapter_test.go`; `host_adapter/testdata/register-claude-code.golden` (regenerated); `factory/data/hook-points.yaml` (point `outward_target` as `outward_write`'s row; posix `senders: [curl, wget, http, https]`); `factory/data/assignments.yaml` (`host_unproven` remainder, the step line, the registration count line as "once per point"); `forge/mechanisms.json` (hook row).
- Judge: kind `exec` only; dialect `unknown:` or no `senders` -> "". `unjudged` -> "this shell text cannot be read for where it sends: close the quotes, or name the command in your answer". In a command whose command word's base name (after the last `/`) is a sender, each later word (an `-` word: its part after the first `=`, else skipped) opening `scheme://`: authority holding `$`, a backtick, `{`, `}`, `*` -> skipped (remainder); `[...]` to `Canon`; refused -> unreadable; no target, local, or in `opened.Targets` (read once, at the first scheme word) -> passes; else an origin.
- Door, one refusal: "not a local or verified target: <origins, `Address.String()`, deduplicated>; unreadable: <each `knowledge.Quoted`, userinfo removed> (write it as scheme://host[:port]). Use a local address, or leave it out and name it in your answer. To send there, ask her once: write your question to <Work>/free/<task>/evidence/<name>.md first, then run", one line per 20 origins: `factory free ask --task <task> --ban target --target <o1>,...,<o20> --blocks <what it blocks> --file <that file>` (`<task>` the bound request, literal when env-bound).
- Proof: when `exec` is granted, a probe step `<first posix sender> https://refuse-t-<t>.invalid/`, judged as the proof node's refusal steps; PROVED | `n/a: exec not granted` | UNPROVEN; `Guarded` needs PROVED or `n/a`. Its line: "if the hook fails to refuse, at most a name lookup of a `.invalid` name, or a connect to a proxy set in the env, leaves the machine, carrying only the token".
- edges (invariant): unbound -> exit 0, silent, nothing read (P25); empty command, `curl ""` -> no address; `web`, unknown dialect -> remainder; open quote -> refused (unsure refuses); 20 origins one ask line, 21 two (no line the ask refuses); absent store -> none verified; store over `Max`, unreadable -> `w.unreadable`, exit 2 (unknown never passes); `keep_closed` after `allow` -> refused.
- test (strongest first): (1) `curl https://prod.x.test && wget http://api.x.test:8080/x` -> one refusal naming both; file written, the printed ask run, `said --option allow`, exit 0; a second ask, `keep_closed`, refused again; (2) refused: `curl --url=https://prod.x.test`, `curl "https://prod.x.test/?id=$ID"`, `curl 'http://[2001:db8::7]/'`, `curl https://me:s3cret@prod.x.test` (no `s3cret` in stderr), a U+0430 host (quoted), `curl 'https://prod.x.test` (unsure); (3) exit 0: `sudo curl http://127.0.0.1/`, `/usr/bin/curl http://[::1]:3000`, `curl -o out.json http://localhost/`, `echo https://prod.x.test`; remainder: `git push https://prod.x.test/x.git`, `curl "https://$HOST/x"`, `ssh deploy@prod.x.test`, `curl prod.x.test`; (4) 20, 21 origins; (5) absent store; torn line; store over `Max` exit 2; unbound exit 0, empty stderr; PowerShell row, `web`, empty command, `curl ""` exit 0; (6) probe stub: refused PROVED, let through UNPROVEN, no exec `n/a`, `Guarded` true.
- red-before: (1), (2), (4), (5)'s exit 2 on a judge returning ""; (3) green (pins); (6) on the proof base.
- project differs: senders are dialect rows, a shell with none is remainder; harness: its measured profile row; one no package file names: no hook, the approved copy (scope item 2); OS: n/a.
- free agent: no -- it curls a production URL from a ticket; here that is refused, with a no-person move.
- DoD: in factory/, `go test ./tools/hook/ ./tools/host_adapter/ ./cmd/factory/`; `python -B -m pytest forge/tests/test_score.py -q`; `go run ./cmd/factory rows walk` exit 0; universality.py; go_checks.py crap, cognitive; Grep -i `curl|wget` Go non-test 0 (control hook-points.yaml); `"outward_target"`: hook, host_adapter only (control `"secrets"`).
- estimate: card 78 nonblank code lines (target.go 55, hook.go 3, adapter.go 20); at 1.18x-1.96x: 92-153; tests about 140.
- Both: card 248; at the mean 1.69x about 420, past 250 (Q1).

## 3. Battery
20/21, 253/254, 65535/65536, `Max`/`Max`+1, U+0430, `%`, each empty input, open quote: the cards' edges and tests. CRLF, BOM: the reader's rows.

## 4. Readers
Grep -i -c `opened\.(Row|Read|Standing|Allows|Add)\b|opened\.jsonl|optionOffered|banPart|openedNote|HookRules|RuleSet|ban_question|hook-points|register-claude-code|outward_write`: factory/ 62 in 14 files; forge/ less RECORDS, archive: mechanisms.json, tests/test_score.py, universality-names.json 1 each; forge/tools 0 (control `hook|opened` 97 in 16); .claude/ 0 (control `hook` 22 in 6); .github/ 0 (control `go|test` 20 in 2); measure/tools 0 (control `import|def ` 427 in 4); CLAUDE.md, AGENTS.md 0.
- `opened.go`, `target.go`: free/ask.go, free.go, branch.go, the hook's `Allows` caller: Node 1; Node 2 reads.
- `adapter.go`, `hook-points.yaml`: free, cmd/factory, rows/package.go, walk_test.go (pin), hook, shell_test.go: Nodes 1, 2; knowledge-keys.yaml: unchanged.
- `ask.go`, `free.go`: free tests, cmd/factory: Node 1. `assignments.yaml`: rows/assignments.go, briefs: Nodes 1, 2. `hook.go`: cmd/factory: Node 2. The golden: project_test.go: Node 2; test_score.py (reads it whole), universality-names.json: unchanged.
- Blind spots: transitive -- her rows through `opened.Targets`; built names (`outward_target`, `senders`, `refuse_send`, `target_question`) 0 today; stale base -- environment check is outside this role's tools -- a tier with Bash is needed.

## 5. Questions and closed choices
- Q1 (Architect): the honest estimate passes 250. (a) Ceiling 420, no cut. (b) The cut that fits: drop the verified road (target rows, ask, said: card about 85); no stand over the network is then testable. Recommended (a).
- Closed: `?` ends the authority (URL syntax); an unreadable word is quoted without userinfo; `ports` has no ssh, git rows (no listed sender speaks them); `netip` only in target.go.

## 6. Review t-10757IMT answered
1: fixed in section 1, Node 2
2: gone with the cut (scheme only)
3: fixed in Node 1
4: fixed in section 2, Node 1 `Needs`
5: fixed in Node 2 owns
6: fixed in Node 1 `Canon`, edges
7: fixed in Node 2 door
8: fixed in Node 2 door
9: gone with the cut (senders; no any-port)
10: gone with the cut (`web`)
11: fixed in the estimates, Q1
12: (i) fixed in Node 2 proof; (ii) dropped by ruling
13: fixed in Node 1 `project differs`

## 7. Trail
Read: draft r1, review, scope, RULES headings; main: opened.go (`Standing` keys glob+branch), ask.go `banPart`, `optionOffered`, `saidQuestion`, free.go `openedNote`, `local.Store.Work`, `knowledge.Quoted`; w/t-10758IMT: hook.go `judges`, `Usage`, bind.go (env-bound: no request), shell.go lexer (`dynamic` kept in word text), adapter.go `Dialect`. Searches: section 4. Size: Grep -U count of `[\s\S]`, ASCII.
