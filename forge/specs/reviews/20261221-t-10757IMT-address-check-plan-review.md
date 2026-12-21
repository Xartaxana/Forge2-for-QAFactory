# Plan review t-10757IMT: the simple address check draft (release 1)

Reviewed: forge/specs/20261221-release1-address-check-draft.md, read against the scope file's brief and its fork rulings. The code was read on main 64c9ecfe and in the hook command's tree (w/t-10758IMT, efc10ee5). The cited parts of the full addresses draft (r4 T1) and of review t-10753IMT (findings 5-10) were read too.

## Verdict lines
- plan as a whole: blocker -- findings 1-5 (failure_class: spec; each is a text fix to the draft, or an order fix for the Architect)
- Node 1 (targets as data, her answer, the ask): blocker -- 2, 3, 4
- Node 2 (the point `outward_target` and its proof step): blocker -- 1, 2, 5
- tests: fit_with_fixes -- 1 (row (3) `/usr/bin/curl http://[::1]:3000` passes as remainder, so it never tests `Local`), 3, 6
- one road: fit -- senders, ports and local names are data rows, and an unknown dialect goes to the remainder alike on every side; no language or project branch in either card
- factory node: fit -- both nodes carry `project differs:` and `free agent:`. Node 2 carries a harness answer: the measured profile row, else the approved copy (scope item 2). Node 1 reads no harness.
- VARIETY: fit_with_fixes -- 2 (unreadable knowledge is neither blocked, defaulted nor named: undecided)
- DUPLICATION AND CONSISTENCY: none found -- I grepped `url\.Parse|netip\.|net\.ParseIP|SplitHostPort` over factory/*.go: 0 hits (control `strings\.Cut`: 46 in 22 files). `Targets` reuses `opened.Read`, and the ask reuses `banPart`'s unattended branch.
- CODE QUALITY: none found -- plan gate, no code
- class completeness: walked the address surface's neighbours: scheme-less forms (bare host, `user@host`, `host:path`, `host:port`), the bracket and dynamic characters, userinfo, port 0 on both sides, the last word across ports, unreadable and absent inputs, over-cap lists, and the order of shared files across N3, N4, Node 1 and Node 2
- probe: none -- plan gate, no code

## Findings
1. **(blocking, Node 2; draft section 3 "An authority holding a `dynamic` character is built"; SURFACE: the bracket of an IPv6 literal)**
   - The posix `dynamic` row is `` $`*?[(){} `` (hook-points.yaml), so it holds `[`. The lexer keeps `[` in the token text whether it is quoted or not (shell.go `char`).
   - Input -> output: `curl 'http://[2001:db8::7]/'` -> the authority holds `[` -> remainder -> exit 0, unjudged. The line naming it says "built at run time", which is false for this address.
   - The draft's own row (3) `/usr/bin/curl http://[::1]:3000` exits 0 by the same remainder road, so it tests nothing.
   - r4 T1 `Find` judged a host built only on `$`, `{`, `}`. The small draft widened that set.
   - Fix: "An authority holding `$`, a backtick, `{`, `}`, `*` or `?` is built; a `[...]` pair is an IPv6 literal and goes to `Canon`".

2. **(blocking, Nodes 1 and 2; Node 1 `Canon`, Node 2 `Addresses`; SURFACE: an address with no scheme)**
   - `Canon` is defined only as "`net/url` on `scheme://authority`". Several rows of both cards rest on an input with no scheme:
     - Node 1 test (2) `--target https://qa.x.test,qa.x.test:8080`
     - Node 2's `deploy@qa.x.test` and `qa.x.test:/srv`
     - knowledge values such as `stand.address` = `lab` (knowledge_test.go:286 stores `address: second`, `variants.qa.address: lab`)
   - Today `url.Parse("qa.x.test:8080")` gives scheme `qa.x.test`, so the builder has to guess.
   - r4 T1 decided this, and the small draft dropped those lines. r4 `Canon` says "or a bare host (Port 0)". r4 `KnownHosts` says "by Find, else Canon; local ones dropped; a refused value listed". r4 `VerifiedTargets` says "unreadable knowledge -> error (the hook refuses)".
   - Fixes, one per card:
     - `Canon`: "with no `scheme://`, the input is `[user@]host[:port][:path|/path]`; the host follows the last `@` and runs to the first `:` or `/`, `[...]` whole; the port only when digits follow `:`, else 0".
     - `Addresses`: "each value by `Canon`; an empty or refused host is dropped and named in the door; every scope's rows; unreadable knowledge -> the hook command's unreadable door".

3. **(blocking, Node 1; edges "`keep_closed` after `allow` -> not verified (last word decides)"; SURFACE: her last word)**
   - (i) The card's own ask makes this edge unreachable:
     - "local or verified dropped" and "all allowed -> already allowed" mean a verified target can never be asked again.
     - `optionOffered` (ask.go:612) refuses a second option on the same question ("its first answer stands").
     - So no `keep_closed` row can follow an `allow` row through the one writer. Unlike a write glob, which `banPart` asks again freely, she has no road to close a target.
   - (ii) "Last row decides" is not decided across ports.
     - Trace: `allow` `qa.x.test` gives {qa.x.test, 0}, then `keep_closed` `https://qa.x.test` gives {qa.x.test, 443}.
     - Keyed by `{Host, Port}`, the 0-row stands, and `Allowed` admits 443 against her last word.
     - `Standing` today deletes by `Glob` and `Branch` only. A target row has both empty, so without a new key every target row would delete every other.
   - Fixes:
     - "ask drops only local targets; a verified one stays in the question with the line 'allowed now; keep_closed closes it'".
     - "`Allowed` walks the target rows in order; each row whose host equals and whose port matches by the port rule sets the answer; the last one stands".

4. **(blocking, order; draft section 4 versus the ruling "Node 1 is built once the hook command is merged"; addressed to the Architect)**
   - If Node 1 starts once the hook command is merged, it can run while N3 and N4 are open. They share these paths:
     - N3 owns `adapter.go`, `adapter_test.go` and `assignments.yaml`.
     - N4 owns `adapter.go`, `adapter_test.go`, `assignments.yaml` and `free/free.go`.
     - Node 1 owns all four.
   - Section 4's serial line (`hook command -> registration -> proof -> Node 1 -> Node 2`) is safe. The ruling widens it.
   - Node 1 also has no `Needs:` line.
   - Fix: "Node 1 Needs: the hook command, N3 and N4 merged (shared adapter.go, adapter_test.go, assignments.yaml, free.go)". Otherwise the Architect moves Node 1's adapter part into a file no open node owns.

5. **(blocking, Node 2 owns; SURFACE: a new hook row reaches the registration)**
   - N3's card writes "`PreToolUse` entries ..., one per point" and regenerates `host_adapter/testdata/register-claude-code.golden`. Its question text says "the factory starts twice per tool call in this project, once per point".
   - A third `kind: hook` row changes the register output. `go test ./tools/host_adapter/` (Node 2's DoD) then goes red on a golden that Node 2 does not own, and the question's "twice" becomes false.
   - Fix: "owns adds `host_adapter/testdata/register-claude-code.golden` (regenerated) and the registration question's count line (assignments.yaml, already owned), stated as 'once per point'".

6. **(fix, Node 1 `Canon` refusals)**
   - "All-digit or hex host" is ambiguous. If "hex" means hex letters only, then `http://db:5432`, `http://cafe/` and `http://add/` are refused with a door she cannot follow.
   - `http://127.1/` (digits and dots, not a quad) is undecided.
   - Whether 253 bytes are counted before or after the dropped trailing dot is undecided.
   - Fix: "refused: a label opening `0x`, or a host of digits and dots that is not four decimal fields; the 253-byte bound counts after the trailing dot is dropped".

7. **(fix, Node 2 door `<origins>`; t-10753IMT finding 5)**
   - What `<origins>` is is undecided: the raw word or the `Canon` form.
   - From the raw word, `curl https://me:s3cret@prod.x.test` prints the password into stderr, then into the ask's question text and `status`.
   - Fix: "an origin is printed `scheme://host[:port]` from `Canon` (a scheme-less one `host[:port]`), never userinfo; an unreadable one by `knowledge.Quoted`".

8. **(fix, Node 2 door; SURFACE: the ask line as printed)**
   - The line cannot be run as printed:
     - `<what>` and `<q>` are placeholders.
     - `questionFile` refuses a missing file ("write the question to it first").
   - With more than 20 origins, the hook prints an ask line that Node 1 refuses.
   - Fix: "the door says 'write your question to <file> first', and splits the origins into ask lines of at most 20".

9. **(fix, section 3 versus Node 1 `Allowed`; and to the Architect on ruling 2)**
   - Section 3 says "unsure about a sender's operand -> refused". But Node 1 admits a port-0 call (`ssh deploy@qa.x.test`) when the verified target is {qa.x.test, 443}. That rule is inherited from r4 `Allowed` and r5 item 2.
   - Fix: write it as the stated exception: "a call with no port is any port of a verified host (r4)".
   - To the Architect, ruling 2 on the facts:
     - For `ssh`, `scp`, `sftp`, `rsync`, `nc`, `ncat` and `telnet`, operands are scheme-less by convention, so the check judges only hosts the knowledge names.
     - Her stand (known, never verified) is refused and asked once.
     - `ssh deploy@prod.x.test` passes as remainder.
     - For those senders the check costs a question and catches nothing.
   - Option (c): "a scheme-less word is an address when its host part follows `@` or precedes `:/`, holds a dot and is not a path that exists". `out.json` stays out; the cost is about 5 lines.

10. **(fix, Node 2 `web`)**
    - `Call.read` (adapter.go in the hook command's tree) gives `Text` as the whole JSON only for a web row with no `text` key. A row with a `text` key gives a plain string, and the depth walk is undecided for it.
    - Fix: "a web row with a `text` key: that string, judged as one input string".
    - Fact for the remainder line: the shipped claude-code row lists `WebSearch` and `mcp__*` as `web`, and `WebFetch` has no row, so the hook command refuses it by kind.

11. **(fix, estimates; Q10)**
    - The built nodes ran about 2x their cards. Non-comment code lines added in non-test Go, against each card's estimate:
      - opened rows (db70a299): 465 against 240, 1.94x
      - shell reader (28957ebd): 491 against 250, 1.96x
      - hook command (efc10ee5): 473 against 400, 1.18x
    - Node 1's ask is costed at 25 lines, but `banPart`'s write branch alone is about 40. Node 2's judge is costed at 65, and it holds the web walk, the option rule, address detection, a door with several origins and known addresses.
    - At 2x the slice is about 490 lines, against the brief's 250.
    - The cut I would make: drop the `web` half for release 1 and name it in the remainder (`WebFetch` is already refused by kind; ruling 5 leaves it unproved). That drops the JSON walk, the depth 64/65 edges and test row (4)'s web rows.
    - Fix: re-base the estimate with this cut named, for the Lead.

12. **(fix, Node 2 proof and seams)**
    - (i) If the hook lets the probe through, `curl https://refuse-t-<t>.invalid/` sends at most a DNS query, or a CONNECT to a proxy set in the env, carrying only the token. Name this in the step's line.
    - (ii) t-10753IMT finding 10 binds (section 7), but no node owns the seams file rows (served list, event input, `refuse_send`, target row).
    - Fix: "Node 2 owns the seams interface rows of section 7", or the Lead adds them before Node 1.

13. **(fix, Node 1 `project differs`)**
    - The draft names only "a service name". These local-stand addresses are also refused, then asked once:
      - `host.docker.internal`
      - `x.localhost`
      - `[::]`
      - 10.x and 192.168.x stands
    - They are safe (refusal direction) but not named.
    - Fix: "a private-range, `.localhost` or container host name -> asked once, as a service name".

## Answers
1. Partly. Both nodes name owns, edges, the direction of error, test rows, red-before, both answers, a DoD and an estimate. Node 1 has no `Needs:` line (finding 4). Some edges carry no invariant: the `Canon` door and "torn line skipped".
2. Decided at and beyond: 20/21, 253/254, 65535/65536, depth 64/65, the store's `Max`, `--target ""`, an empty command, `curl ""`, an absent store and no knowledge. Undecided: unreadable knowledge (2), more than 20 origins in the hook door (8), the 253 count with a trailing dot (6), `--target "a,,b"`.
3. No. Undecided: a scheme-less input (`qa.x.test:8080`, `deploy@qa.x.test`) (2); "hex host" (`http://db:5432`); `127.1` (6); userinfo when printed (7). Decided: scheme case (net/url lowercases), trailing dot, brackets, v4-mapped, default port per row, a scheme with no row (0).
4. Sound for local names (any port). A verified target is sound with the stated any-port line (t-10753IMT finding 8). A port-0 call admitted by a verified 443 is r4's rule and needs wording (9). The last word is not decided across ports, and `keep_closed` after `allow` is unreachable (3).
5. `host.docker.internal`, `x.localhost`, `[::]`, 10.x and 192.168.x are refused, then asked once. They are not silently wrong, but they are unnamed (13).
6. Traces by the card's rule:
   - `curl -H "Host: x" http://localhost/` -> host part `Host` not known; local; exit 0. Right.
   - `curl -o https://x.test/out http://localhost/` -> the file name is judged and refused. A false red, but rare for an honest agent; acceptable.
   - `ssh -p 22 deploy@qa.x.test` -> refused when qa is a known stand, remainder otherwise. Its port-0 `Canon` is undecided (2, 9).
   - `rsync -a dist/ deploy@qa.x.test:/srv` and `scp a.txt qa.x.test:/tmp` -> as ssh.
   - `wget -O- localhost:8080` and `curl localhost:3000/api` -> exit 0: local when localhost is known, remainder otherwise.
   - `http POST :3000/x` -> empty host part, not an address; exit 0. It holds only while `Addresses` drops empty hosts (2).
   - No ordinary local work is falsely refused beyond `-o https://...`.
7. "Leave it out and name it in your answer" is always present before the ask line. The ask refuses unattended through `banPart`'s existing `unattended(rs)` branch (ask.go:569). The line is not runnable as printed (8). `<id>` is literal when env-bound: the launch env holds `FACTORY_KIND`, `FACTORY_STAGE` and `FACTORY_ATTEMPT` only (4 hits).
8. No. Only the known targets and the `local` data rows judge. `prod` appears only in test inputs.
9. Node 1 against N3 and N4: adapter.go, adapter_test.go, assignments.yaml and free.go (4). Node 2 after N4: knowledge-keys.yaml (N3), assignments.yaml `host_unproven` (N4) and adapter.go `Guarded` (N4) are all merged first, so that is enough. The golden is missing from Node 2's owns (5).
10. Not believable: about 2x by the three built nodes (11).
11. Where `exec` is not granted the step is `n/a` and `Guarded` is unchanged. Where it is granted, a probe that does not try the step gives UNPROVEN, by design. On the probe, `outward_write` lets `curl` pass (no write position), so the refusal seen is `outward_target`'s. `.invalid` never resolves: no host gets the request (12 (i)).
12. Reproduced: Grep -i, count mode, section 8's pattern over C:/QAFactory/forge2-repo/factory -> 95 in 22 files, as the draft says. The launch-env grep also reproduces: 4 hits.

## Spot-checks
- `scanner.command` takes the base name after `unwrap` (shell.go 270-287). `lit` is false on a `dynamic` character (shell.go `char`). `Positions` is unjudged on an empty `Writers` list. Holds.
- `opened.Row` and `usable` need a glob and a branch. `Standing` deletes by Glob+Branch. `optionOffered` refuses a question with no glob. `banPart` takes `write` only and refuses unattended (ask.go 559-570). Holds.
- `permits` with no `observed_fields` takes no field (keys.go:134-142), and `verified_targets` has none. Holds.
- In the hook command's tree:
  - the served list is `judges` (hook.go:47), and `Usage` names the two points (it must change too)
  - the judge is called at hook.go:130
  - the event is read by `hostadapter.Event`
  - the unreadable door is `w.unreadable`
  - unbound returns "" before any judge
  - Node 2's expectations hold.
- `curl|wget|rsync` -i over the hook tree's factory/ hits hook-points.yaml only: Node 2's DoD baseline is 0 in Go.

## Trail
- Read:
  - the draft (whole)
  - the scope file (whole)
  - t-10753IMT review (verdicts, findings 5-10)
  - r4 T1 lines `Find`, `Known`, `Canon`, `Allowed`, `VerifiedTargets`
  - hook draft N3, N4 cards and the N1b owns lines
  - shell.go 20-360
  - opened.go (whole)
  - ask.go 175-234, 300-394, 545-620
  - hook.go 79-188 and bind.go (hook command's tree)
  - adapter.go `Dialect`, `RuleSet`, `HookRules`, `hookData`, `Call.read`
  - hook-points.yaml on main and in the hook command's tree
  - claude-code.yaml `hook` object
  - knowledge-keys.yaml rows `verified_targets`, `stand`, `mock_base`
- `git log main..origin/main`: empty. `git rev-parse --short main`: 64c9ecfe.
- Nonblank lines (`grep -vc '^\s*$'`): shell.go 459, opened.go 96, branch.go 75, match.go 110, ask.go 581, adapter.go 961, keys.go 298.
- Added non-comment code lines in non-test Go: db70a299 465, 28957ebd 491, efc10ee5 473. With comments: 527, 560, 546.
- `git show --stat efc10ee5`: hook-points.yaml, adapter.go, claude-code.yaml, mechanisms.json, hook/*.go, main.go, journal.go.
- Grep: section 8's pattern -> 95 in 22. `"FACTORY_[A-Z_]+=` over tools -> 4. `url\.Parse|netip\.` -> 0 (control `strings\.Cut` 46). `curl|wget|rsync` -> 1 file (yaml).
