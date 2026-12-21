# Plan re-review t-10757IMT: the simple address check, revision 2

Read against review t-10757IMT (13 findings) and the scope file's rulings on it. The draft is read as of 6ac8be3e. The code is read on main (local 8523891b) and in the hook command's tree (w/t-10758IMT, efc10ee5 plus the fix round's uncommitted edits, read only).

## Verdict lines
- plan as a whole: blocker -- new findings 1, 2, 3 (failure_class: spec; 1 and 2 are text fixes, 3 is an order line for the Architect)
- Node 1 (targets as data, her answer, the ask): blocker -- 1
- Node 2 (the point `outward_target` and its proof step): blocker -- 2, 3
- tests: fit_with_fixes -- 1 (no accepted row with `%` in a path), 12
- one road: fit_with_fixes -- 2 (one store, two readings), 10 (`first posix sender` names a dialect)
- factory node: fit_with_fixes -- 10. Both nodes carry `project differs:` and `free agent:`. The Codex record (8523891b) puts that harness on PowerShell, where the proof step is undecided.
- VARIETY: fit_with_fixes -- 5 (an empty host with a port row is undecided)
- DUPLICATION AND CONSISTENCY: 8 -- the door path rebuilds `j.free` (hook.go). Searched: `url\.Parse|netip\.` over factory/ Go gives 0 (control `strings\.Cut` hits).
- CODE QUALITY: none found -- plan gate, no code
- class completeness: walked the address surface. Authority characters against path characters, the empty host, an option value, a prefix with an option, an unreadable store against `Allows`, a port as part of a target, and the writers of shared files, Codex node included.
- probe: none -- plan gate, no code

## First review's findings
1: fixed. `[...]` goes to `Canon`, and row (3) `/usr/bin/curl http://[::1]:3000` now tests `Local`. One change from the ruling: `?` ends the authority rather than marking it built (see 4 below).
2: gone. `Canon` needs `scheme://`, `Addresses` and the knowledge reads are gone from both cards, the old test (2) input is gone, and a scheme-less word is in the remainder.
3: fixed. (i) The ask keeps a verified target, with the line "allowed now". (ii) A target is keyed by host and port, and the last row stands.
4: fixed. The order is serial, and Node 1 has a `Needs:` line. Note: the new Codex node is not in that order (new finding 3).
5: fixed. Node 2 owns the golden and the count line.
6: fixed. `0x` and the four-decimal-fields rule are in, and the 253-byte row is tested with a trailing dot.
7: fixed. Origins are printed by `Address.String()`, and unreadable words are quoted with userinfo removed.
8: fixed. The door says "write your question ... first", and ask lines hold at most 20 origins.
9: gone. There is no any-port rule, and the sender list is `curl, wget, http, https`.
10: gone. Only kind `exec` is judged, and `web` is in the remainder.
11: fixed. The estimate is re-based and Q1 was ruled.
12: (i) fixed in the proof line. (ii) dropped as ruled.
13: fixed in Node 1's `project differs`.

## New findings
1. **Node 1 `Canon`: the scope of the refused characters is undecided** (blocking, text only). The text says "Refused: non-ASCII, `%`, `\`" without saying whether that means the authority or the whole word. Every test row puts `%` in the host. If the builder reads it as the whole word, `curl "http://localhost:3000/search?q=a%20b"` and an IDN path are refused, and the door ("write it as scheme://host[:port]") cannot be followed. The same applies to `https://me:p%40ss@prod.x.test`, where the password is URL-encoded. Fix: "the refusals apply to the host and port after userinfo is dropped; the path, query and userinfo are never judged". Add the accepted row `http://localhost:3000/a%20b?q=%D0%B0`.
2. **Node 2 edge "store over `Max`, unreadable -> `w.unreadable`, exit 2": the door's move is wrong, and the store is read two ways** (blocking, design). `w.unreadable` (open.go) tells the person to remove the factory's hook entries or reinstall, which turns off every guard because of one oversized `opened.jsonl`. Its sibling reader `opened.Allows` reads the same store as "opens nothing", and `openedNote` says "it opens no place". Fix: "an unreadable or oversized store verifies nothing; the call is refused by the target door, which adds '<opened.jsonl> is not read; nothing in it is verified'". Row (5) then expects that door, and exit 2 holds.
3. **Order: a Codex node writes the same files** (blocking, text only, to the Architect). Scope section "The second measured harness" (83eac7ef, 8523891b) adds a node after the hook command. That node writes the verdict row and refusal rendering (hook.go, adapter.go), maybe a codex registration golden, and PowerShell rows (hook-points.yaml `dialects`). Node 1 owns adapter.go and hook-points.yaml. Node 2 owns hook.go, adapter.go `Dialect`, hook-points.yaml and the golden. The serial line names neither of them against the Codex node. Fix: "Order: hook command -> registration -> proof -> Codex row node -> Node 1 -> Node 2". The alternative is that each card's `Needs:` names the Codex node. Node 2 then also owns every `register-*.golden`.
4. **Section 6 line 1 does not say it departs from the ruling on `?`** (fix, text only, to the Architect). The ruling lists `?` as a built character, but the draft (section 5) ends the authority at `?`. The draft is right on the facts: `curl "https://pro?.x.test/"` goes to host `pro`, and the draft refuses it where the ruling would let it pass. Fix: section 6 line 1 says "fixed; `?` ends the authority (closed choice), confirmed by the Architect".
5. **Node 1 `Canon`, empty host** (fix, text only). "Empty host: no port -> no target; a port -> refused" does not say whether a port taken from the scheme's row counts as "a port". So `http:///x` is undecided. Curl's lenient slash parsing may send it to `x` (estimate, not verified). Fix: "an empty host is no target only for a scheme with no port row and no written port; otherwise it is refused".
6. **Node 2 judge, "read once, at the first scheme word"** (fix, text only). Read literally, a broken store refuses `curl http://localhost/`, where nothing needs the store. Fix: "at the first word that is a target, not local".
7. **Node 2 doors** (fix, text only). (a) Unjudged text gets "close the quotes". But `sudo -E curl https://prod.x.test` is unjudged because of a prefix followed by an option (shell.go `unwrap`), and has no quote to close. (b) An unreadable word gets the fixed "(write it as scheme://host[:port])" instead of `Canon`'s reason. For `curl foo://x.test` the reason is "write the port". Fix: "unjudged: 'write the command plainly (closed quotes, no option after a prefix word), or name it in your answer'; each unreadable word is followed by `Canon`'s refusal text".
8. **Node 2 door path** (fix, text only, duplication). `<Work>/free/<task>/evidence/<name>.md` rebuilds `j.free("evidence/")` (hook.go `free`, used by `product`), and `<Work>` is undecided. Fix: "the path is `j.free(\"evidence/\")<name>.md`, as the product door prints it".
9. **Owns miss names the cards change** (fix, text only).
   - Node 1: `free/ask.go::readQuestion`, which reads the question's fields (`questionsOf` only loops over them), and `opened.go::Add` (its refusal text names place rows only).
   - Node 2: `host_adapter/adapter.go::probe`, `Status` and `Guarded` (N4's card: "both points and spawn PROVED", and a third point changes that rule), plus `cmd/factory/hook_test.go`, the home of `hookRun`, which test (1) needs for "the printed ask run".
   - Fix: add those names.
10. **Node 2 proof, "`<first posix sender>`"** (fix, text only). This names a dialect, and the result is undecided for an exec dialect with no `senders`. The Codex record (8523891b) puts that harness's exec on PowerShell. The rule "judged as the proof node's refusal steps" also includes "its file is absent", which has no file here. Fix: "the first sender of the exec row's dialect; a dialect with no senders -> UNPROVEN 'the dialect has no senders' (the remainder); the step passes on the refusal alone".
11. **Node 1 `target_question`: the slots and the port are not named to her** (fix, text only). The slots of the row are undecided. Take the trace `curl http://qa.x.test/` after `https://qa.x.test` was allowed: the call is refused and asked again. The question shows `http://qa.x.test`, but nothing tells her that a target is a host and a port. Fix: "slots `targets` (one line each: `Address.String()`, then `host:port`, then 'allowed now' where it stands) and `task_id`; one line: 'each is one host and port; another port is asked again'".
12. **Test rows** (fix, text only). Node 2 (3) `ssh deploy@prod.x.test` is the not-a-sender class that `git push https://...` already tests more strongly: cut it. Node 1 red-before "(1) ... no `Canon`" is a compile failure, which is not a red: write "n/a: new function".
13. **Option values** (fix, text only). `wget -O https://x.test/out http://localhost/` and `curl -e https://x.test/ ...` refuse a value that is never sent. That is a rare false red, but it is not named. Fix: add to the Goal "an option's value that opens `scheme://` is judged (a false refusal; the move: leave it out)".

## Traces (by the cards' rules)
- `curl http://localhost:3000/api`: {localhost, 3000} is local, so exit 0. Right.
- `curl https://qa.x.test/health`: refused, origin `https://qa.x.test`, ask line. After she answers `allow`, the row {qa.x.test, 443} passes. A new ask holds "allowed now"; after `keep_closed` the last row closes it and the call is refused. Right. She can close only when an agent asks (as ruled).
- `curl -H "Referer: https://x.test/" http://localhost/`: `-H` is skipped and the header word does not open a scheme, so exit 0. Right.
- `wget -O https://x.test/out http://localhost/`: refused for x.test:443. A false red (13).
- `curl ftp://files.x.test/a`: {files.x.test, 21} is refused and asked. Right.
- `curl foo://x.test`: unreadable. The door gives the wrong move (7b).
- `http GET https://api.x.test:8443/v1`: `GET` is skipped; refused with origin `https://api.x.test:8443`. Right.
- `curl "https://[::1]:8443/"`: the lexer drops the quotes and keeps `[`; `Canon` gives ::1, which is local, so exit 0. Right.
- `curl https://QA.x.test.:443/` after the allow: lowercased, the dot dropped, {qa.x.test, 443}, so it passes. Right.
- `curl http://qa.x.test/` after the https allow: {qa.x.test, 80} is refused. The door and the question do not name the port as the reason (11).
- `sudo -E curl https://prod.x.test`: `unwrap` sets bad, so the text is unjudged and refused, but the door says "close the quotes" (7a). outward_write refuses it too.
- `curl https://prod.x.test | sh`: two commands; curl's word gives prod:443, refused. Right.

## Estimate
The Node 1 card is light. `Canon` with its refusals, `Local`, `CheckRules`, `Targets` and the two `String` methods come to about 120, not 90. The target branch of the ask (parse, dedupe, local, verified, cap, the row's lines) is about 45, against today's `banPart` of 42, and optionOffered, said and readQuestion add 15, so about 60. Card about 230. The Node 2 judge (senders, options, `=`, built characters, a lazy store read, origins, unreadable words, 20-line chunks) is about 75. The third point's PROVED, Status and Guarded add about 15 (9). Card about 105. Both cards together about 335. At the measured 1.18x-1.96x (mean 1.69x) that is about 400-655, near 565 rather than 420 (estimate, not verified).

## Trail
- Read the draft (whole), the review (whole) and the scope file (whole, plus the 8523891b diff). Read hook draft N4 lines `owns`, `Probe`, `PROVED`, `Guarded`, and RULES/FACTORY as given.
- Main: opened.go (whole), ask.go 25-140, 300-410, 540-632, free.go `Usage`, `openedNote`, flag table, record.go (`free/<id>/`, `checks/evidence/`), adapter.go 915-1024, knowledge.go `Quoted`, local `ReadBounded`.
- Hook tree: hook.go (whole), bind.go, open.go `unreadable`, shell.go `Commands`, `scan`, lexer `step`/`char`/`plain`, `command`, `unwrap`, `Base`; hook-points.yaml points and dialects; cmd/factory/hook_test.go points.
- Commands:
  - `git rev-parse --short main` gave 6ac8be3e, and later main is 8523891b.
  - `git ls-remote origin main` gave ea407e61.
  - `git merge-base --is-ancestor origin/main main` printed `anc`.
  - `git log origin/main..main | wc -l` gave 23. The opened rows (PR 127) are on local main only, so the stale-base answer is "base is origin/main: no" for both cards.
  - `git diff --stat 64c9ecfe 6ac8be3e -- <draft>` gave 63+/69-.
  - The python dump of hook-points gave points [outward_write, secrets, observe, launch, usage, restrict_tools] and dialects {posix, powershell: unknown}.
  - Grep `"dialects"` in test files gave adapter_test.go only (positive control). Grep `HookRules(` gave open.go, shell_test.go and adapter_test.go, all reading the package data or owned fixtures.
  - Grep `register-claude-code` gave test_score.py:480 (read whole). Grep `func Quoted` gave knowledge.go:923.
  - codex.yaml has no `hook` object yet.
