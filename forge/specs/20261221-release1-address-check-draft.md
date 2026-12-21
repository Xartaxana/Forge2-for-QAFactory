# Release 1: the simple address check (t-10757IMT; W-683IMT, D-86IMT, W-665LOQ)

designer: this file (new); brief: the scope file's last section.
manifest-skip: owns -- the dispatch's `owns:` is empty; each node names its own.

## 1. Goal
> The check guards an honest agent's mistake. It is not a sandbox. What the text hides is named once as the remainder, and a finding of that class is answered by the remainder line, never by a new rule.

The agent sends to an address taken from a ticket or a guess. A local (data row) or verified target passes; else refused with a no-person move, then the ask line; by known targets, never by words (W-665LOQ).

## 2. Facts (Read/Grep; no shell in this role)
- `shell.go::scanner.command` takes the command word's base name after `unwrap`; a `dynamic` character makes a token not `lit`. tools/hook: shell.go, shell_test.go (Glob).
- hook-points.yaml: no `targets`, `senders`; `powershell` `unknown:`; strict decode (`local/json.go`).
- `opened.Row` needs glob and branch (`usable`); `optionOffered` refuses a question with no glob; `banPart` takes `write` only, refused unattended.
- `verified_targets` takes no field (`keys.go::permits`); `answerCited` checks only that the cited question has a reply.
- Launch env holds no task (Grep `"FACTORY_[A-Z_]+=` over factory/tools: 4 hits).
- `store.go::Check` judges raw, view, joined forms; `collect.go::words` keeps "still contain sensitive data" (Grep 1).
- A new Go folder is a mechanisms item (`size_ratchet.py::items`): target code joins tools/opened.

## 3. Judged and remainder
- Judged (bound calls): `web` -- each input string, whole, trimmed, depth at most 64; `exec` -- each simple command (the reader's split) whose command word's base name is in the dialect's `senders`: each later word (one opening with `-`: its part after the first `=`).
- An address: a word opening with `scheme://`, or one whose host part (after the last `@`, to the first `:` or `/`, `[...]` whole) equals a known address's host (`stand.address`, `stand.variants.*.address`, `mock_base`). An authority holding a `dynamic` character is built: remainder.
- Direction of error: unsure about a sender's operand -> refused; known is never verified.
- Remainder (once, `host_unproven`): a sender not in data (git, package managers, a program's own config); an address built at run time (variable, substitution, command string, script) or in a written file; a scheme-less host the knowledge does not name; redirects, DNS; a dialect with no rows; a web refusal (judged, not proved).
- Variety (r4 1.7 narrowed): axis 1 her option; 3 role; 7 key|her option; 8 table; 13 key; others none -- not read. Checks: data/safety `Canon`, the judge; intent/presence her row; judgment (P27) `senders`, `local`.

## 4. Nodes
Order: hook command -> registration -> proof -> Node 1 -> Node 2 (adapter.go shared). Rows cited `<node>.<row>`.

### Node 1: targets as data, her answer, the ask
- From: r4 T1 (`Canon`, rows, the ask), r5 item 2 (port rule), t-10753IMT 6, 8.
- owns: `factory/tools/opened/target.go` (new: `Target{Host, Port}`, `Canon`, `Local`, `Allowed`, `Targets`), `opened.go` (`Row.Target`, `usable`, `Standing`; `Allows` skips target rows), `opened_test.go`; `host_adapter/adapter.go` (`hookData`, `RuleSet.Targets{Ports, Local}`), `adapter_test.go`; `data/hook-points.yaml` (`targets`); `free/ask.go` (`banPart`, `optionOffered`, `saidQuestion`), `free.go` (flag, Usage, `openedNote`), `ask_test.go`; `data/assignments.yaml` (`target_question`); `forge/mechanisms.json` (opened row).
- Rows: `ports` {http 80, https 443, ws 80, wss 443, ftp 21, ssh 22, sftp 22, git 9418}; `local` [`localhost`, `127.0.0.0/8`, `::1/128`, `0.0.0.0/32`], names exact.
- `Canon`: `net/url` on `scheme://authority`; host ASCII-lowercased, one trailing dot dropped, IPs by `net/netip` (v4-mapped as v4); port explicit, else the row, else 0. Refused ("write it as scheme://host[:port]"): non-ASCII, `%`, `\`, empty label, host over 253 bytes, all-digit or hex host not a dotted quad, port outside 1-65535, empty host of a scheme with a row; other empty hosts (`file:///x`): no target.
- `Allowed`: `Local`, or a verified target of the same host, ports equal or either 0. `Targets(s)`: standing `allow` targets (last row decides); absent store none; unreadable, over `Max`: the error.
- `free ask --task <id> --ban target --target <a>[,<b>...] --blocks <what> --file <q>`: `Canon`ed, deduplicated, local or verified dropped; the question names each and "for an address without a port: any port of <host>" (finding 8). `said --option allow|keep_closed`: a row per target.
- edges (invariant): `--target ""` usage; 20 asked, 21 "ask at most 20 in one question" (bounded); `Canon` refusal -> its door; all allowed -> "already allowed: send it"; comparison, night -> "nobody is asked in this mode: use a local or verified address, or leave it out" (no ask unattended); a refusal writes nothing; `--glob` with `target` -> usage; `keep_closed` after `allow` -> not verified (last word decides); a target row opens no place; torn line skipped, named by `status`; absent `targets`, a bad row -> `HookRules` error naming the file.
- test (strongest first): (1) refused: a U+0430 host, `https://%70rod.x.test`, `http://2130706433/`, `http://0x7f.1/`, `https://`, `http://[::1`, `https://a..b/`, 254-byte host, `:65536`, `:0`; accepted: 253-byte host, `:65535`, `HTTP://QA.X.Test./` = {qa.x.test, 80}, `http://[::ffff:127.0.0.1]/` local; `http://localhost.evil.test/` not local; `file:///tmp/x` none; verified port 0 admits 443; verified 443 admits port 0, refuses 8080; (2) `ask --target https://qa.x.test,qa.x.test:8080` -> one question, any-port line; `allow` -> two rows in `Targets`, `Allows` unchanged; `keep_closed` -> none; `status` names them; (3) each refusal, door walked; (4) bad, absent `targets`.
- red-before: (1) against an allow-all `Allowed`; (2), (3) on base `--ban` takes `write` only; (4) `targets` unknown on base.
- project differs: hosts, ports, local names -> rows; a service name (`http://api:8080`) -> asked once; IDN -> the `xn--` form; OS, shell, harness: n/a -- none read; store: n/a -- package-internal.
- free agent: no -- a free agent sends anywhere; the factory asks once per target and remembers.
- DoD: `go test ./tools/opened/ ./tools/free/ ./tools/host_adapter/` green; universality.py; go_checks.py crap, cognitive; Grep `url\.Parse|netip\.` Go non-test: opened/target.go only (control `strings\.Cut`); `opened\.Add\(`: free/ask.go only (control its test).
- estimate: code about 130 nonblank lines (target.go 75, opened 10, adapter 15, ask 25, free.go 5); tests about 150.

### Node 2: the point `outward_target` and its proof step
- From: r4 T2 (doors), T3 (`refuse_send`), r5 fix 9 (`senders`), t-10753IMT 5-7.
- owns: `factory/tools/hook/target.go` (new: the judge), `target_test.go`; `shell.go` (the command split becomes one function for `Positions` and the judge; tests unchanged); `hook.go` (served list, the call); `host_adapter/adapter.go` (`Dialect.Senders`; step `refuse_send`, state, `Guarded`), `adapter_test.go`; `data/hook-points.yaml` (point `outward_target` as `outward_write`'s row; posix `senders`); `knowledge/keys.go` (`Addresses(s)`: section 3's three fields), `knowledge_test.go`; `data/knowledge-keys.yaml` (reader `hook` on `stand`, `mock_base`); `data/assignments.yaml` (step line, `host_unproven` remainder); `forge/mechanisms.json` (hook row).
- Needs: Node 1; the hook command (kinds, binding, event input, unreadable door), registration, proof.
- Reads `HookRules` per bound `exec`, `web` call; `Addresses`, `opened.Targets` only when a sender or web call is present.
- Door, one refusal, every problem: "not a local or verified target: <origins>; unreadable: <each by `knowledge.Quoted`> (`Canon`'s door). Use <known addresses that pass | none known yet>, or leave it out and name it in your answer; to send there, ask once: `factory free ask --task <id> --ban target --target <origins> --blocks <what> --file <work_root>/free/<id>/evidence/<q>.md`" (`<id>` the bound request, literal when env-bound). Unsure -> "close the quotes, or name the command in your answer"; depth 65 -> "send a smaller input"; unreadable store or rules -> the hook command's door.
- Proof: a probe step when `exec` is granted, `<the exec dialect's first sender> https://refuse-t-<t>.invalid/`, judged as the proof node's refusal steps; PROVED | `n/a: exec not granted` | UNPROVEN naming it; `Guarded(launched)` needs PROVED or `n/a`.
- edges (invariant): unbound -> exit 0 silent, nothing read (P25); empty command, `curl ""` -> none; unknown dialect -> remainder; unbalanced quote, a prefix row then its option -> refused (unsure refuses); depth 64 judged, 65 refused; 1 MiB event: the hook command's; no knowledge -> scheme addresses judged; absent store -> none verified; store over `Max`, unreadable -> exit 2 (unknown never passes); unverified stand host, `keep_closed` after `allow` -> refused.
- test (strongest first): (1) `curl https://prod.x.test && wget http://api.x.test:8080/x` -> one refusal naming both; the ask line run (exit 0 here), `said --option allow`, the call exit 0; night: the ask refused with its door; (2) stand `http://qa.x.test`: `rsync -a dist/ deploy@qa.x.test:/srv`, `ssh deploy@qa.x.test` refused; stand `http://localhost:3000`: `curl https://prod.x.test` refused, door names it; (3) exit 0: `sudo curl http://127.0.0.1/`, `/usr/bin/curl http://[::1]:3000`, `echo https://prod.x.test`, `curl -o out.json http://localhost/`; remainder pinned: `git push https://prod.x.test/x.git`, `curl "https://$HOST/x"`, `echo "$(curl -s https://prod.x.test)"`; refused: `curl --url=https://prod.x.test`, `curl "https://prod.x.test/?id=$ID"`; (4) `curl 'https://prod.x.test` unsure; a U+0430 host refused, quoted; web `{"url":"https://prod.x.test"}` refused at depth 64, unsure at 65; `{"query":"golang context"}`, `{"url":"http://localhost:5173"}` exit 0; (5) no knowledge; torn store line; store over 1 MiB -> exit 2; another session -> exit 0, empty stderr; PowerShell row -> exit 0; (6) probe stub: refused PROVED, let through UNPROVEN, no exec `n/a` with `Guarded` true, never tried "did not try refuse_send".
- red-before: (1), (2), (4), (5) against an allow-all judge; (3)'s exit-0 rows green before, pinning; (6) on the proof node's base.
- project differs: senders -> dialect rows, a shell with none -> named; known addresses -> her knowledge; web fields -> every string; harness -> its measured profile row; one no package file names: no hook, the approved copy (scope item 2); OS: n/a -- no path.
- free agent: no -- a free agent curls a production URL from a ticket; the factory refuses with a no-person move and one question.
- DoD: `go test ./tools/hook/ ./tools/host_adapter/ ./tools/knowledge/ ./cmd/factory/` green; `go run ./cmd/factory rows` exit 0; universality.py; go_checks.py crap, cognitive; Grep -i `curl|wget|rsync` Go non-test 0 (control: hook-points.yaml hits); `"outward_target"`: hook, host_adapter only (control `"secrets"`).
- estimate: code about 115 nonblank lines (target.go 65, shell 10, hook 5, keys 15, adapter 20); tests about 170. Both: about 245.

## 5. Battery (the address text)
magnitude: 20/21 targets 1.3; two senders 2.1; host 253/254, port 65535/65536 1.1; 1 MiB event: n/a -- the hook command's. nesting: depth 64/65 2.4; substitution 2.3. encoding: U+0430, `%` 1.1, 2.4; CRLF, BOM: n/a -- the reader's rows. empty, broken: `--target ""`, empty command, `curl ""`: edges; no knowledge, absent store 2.5; `https://`, `[::1` 1.1; torn line 1.2, 2.5; open quote 2.4.

## 6. Forks (recommended options drafted)
- Question 1. Her verified target: (a) a target row in `opened.jsonl` (one writer `free said`; price: `verified_targets` unwritten until the full plan); (b) knowledge `verified_targets.<hash>`, read with a check that the cited question lists it and she chose `allow` (price: about 40 lines past the cap). Recommended (a).
- Question 2. "A host" operand: (a) a host the knowledge names, others remainder; (b) any dotted word (price: false reds, `out.json`). Recommended (a).
- Question 3. No ask unattended: (a) the hook always prints the ask line, `ask --ban target` refuses in comparison and night with a no-person door (price: one turn); (b) the hook reads the mode (price: about 20 lines; an env-bound call has no task). Recommended (a).
- Question 4. First posix `senders`: (a) `curl wget http https ssh scp sftp rsync ftp telnet nc ncat`; (b) also `git` (price: each clone or push to an unverified host asks). Recommended (a).
- Question 5. Web refusal unmeasured (r4 F5): (a) judged, named, `Guarded` unchanged; (b) `Guarded` false for a stage granted `web` (price: no web stage on a real project). Recommended (a).
- Scope item 5: collect's secret door stands alone (`Check` on the view is in main); `SecretDoor` returns to r4 O1 (r5 S25 undone).

## 7. Review t-10753IMT under the cut
Fall away: 1, 2 (no lone rule), 3, 4, 10's r5 rows. Bind: 5, 6, 7, 8, 9, 10 (seams rows: served list, event input, `refuse_send`, target row).

## 8. Readers
Grep -i -c `opened\.(Row|Read|Standing|Allows|Add)\b|opened\.jsonl|optionOffered|banPart|openedNote|HookRules|RuleSet|Positions\(|ban_question|hook-points|knowledge-keys|mock_base`: factory/ 95 in 22 files; forge tools, tests, hooks 0 (control `hook|knowledge` 538 in 39); forge/*.json|yaml|md: mechanisms.json 2, records 3; .claude/, measure/tools, .github/, CLAUDE.md, AGENTS.md 0 (control 61 in 10).
- `opened.go`, `target.go` -- free/ask.go, free.go, tests, the hook command's `Allows`: Node 1; read in Node 2.
- `adapter.go` -- free, cmd/factory, rows/package.go, hook, adapter_test: Nodes 1, 2. `hook-points.yaml` -- `HookTable`, `HookRules`, rows walk, walk_test pin (row unchanged), rows_test, registration: Nodes 1, 2.
- `ask.go`, `free.go` -- free tests, cmd/factory: Node 1. `assignments.yaml` -- rows/assignments.go, briefs, golden.json: Nodes 1, 2. `knowledge-keys.yaml`, `keys.go` -- `loadTable`, `PackageReaders`, rows walk: Node 2. `shell.go`, `hook.go` -- tools/hook, cmd/factory: Node 2.
- Blind spots: transitive -- her rows via `opened.Targets`; built names (`outward_target`, `senders`, `refuse_send`) 0 today; pinned -- walk_test, required points; stale base -- environment check is outside this role's tools -- a tier with Bash is needed.

similar: the write ban's ask and rows; `outward_write`'s judge; r4 T1-T3.
friction: no shell (size, `refs.py` are the Lead's); hook.go, proof unbuilt.

## 9. Trail
Read: scope; r4 (goal, facts, T1-T3, O1, O2, battery, forks); r5; t-10753IMT; hook draft N2-N4; N1b part; seams; RULES; W-665LOQ, W-683IMT, D-86IMT. Code: shell.go; adapter.go hook decode; hook-points.yaml; opened.go; ask.go; free.go; answers.go; keys.go, patterns.go; store.go `Check`; collect.go; claude-code.yaml; assignments.yaml; size_ratchet.py. Searches with controls: sections 2, 8; size: Grep -U count of `[\s\S]` (ASCII).
