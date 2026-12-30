# t-11045VCS builder report, fix round 2: two whole views of one text

Branch `w/t-11045VCS`, commit `a7dc03b5` on top of `8365b45a`, not pushed.

## Result

Built as section 3 (amended) directs. 20 rows and the seeded probe pass, DoD green. No question blocks accept.

- DONE: `bothReadings` and the wrapping of `s.Redact` are gone. `Redacted` takes `view(s, text)` and `view(s, line)` and merges their spans (`factory/tools/knowledge/knowledge.go`).
- DONE: `onText` takes the reading and reads its word offsets from it.
- DONE: rows 19 and 20, `TestRedactedNeverShowsMore` (`factory/tools/knowledge/knowledge_test.go`).
- DONE: 200,000-text probe by hand: **0 failures**. A second 200,000-text run with more fragments (mask word, quotes, `-`, `:`, tab, U+2028, U+001C, URL login, key block head): 0 failures.

## dispatch check: clean

1. Claims hold. `git grep "knowledge\.Redacted"`: 6 sites in `free`. Control `knowledge\.OneLine(`: hits in `journal` and `dashboard`. `marker` is unexported in `secret_rows.go`. 8365b45a runs the union inside `view`: its rows 19 and 20 and the probe fail.
2. Fit: fit.
3. Outside owns: none.
4. Mechanism: `none`; no other mechanism path touched.

## Cost (table runs, `view` -> `Redacted`)

`plain words` 1->1; `plain\u200b words` 2->2; `plain\nwords` 1->2; CRLF 2->3; lone CR 2->3; `plain\u200b\nwords` 2->4; `Bearer\nT` 1->2. A model view with no line end makes no extra run; any other makes one more view.

## Unproven, for the critic

- `hiddenSpans` finds a middle piece at its first occurrence. In `password: "qqq x rrr" x password: cccccccccc` the piece ` x ` also sits inside the first hidden value, so the floor holds by content but not by position. The piece shown is one today shows too, and both outputs read `<secret> x <secret>`. Section 3 keeps `hiddenSpans` as it is, so it is not changed.
- No live `factory free status` run; CI-only Go checks not run.

## RULES.md pass (read whole before; walked again after)

- Minimal code: without the change `free status` prints a token on the next line raw.
- Refusals and doors; Measurement and money; Contracts between code and roles; Continuity: no refusal, question, field, state or report word added.
- Text shown to a person: more is masked, never less than before (probe).
- Identity and evidence; Delivery and reporting: untouched.
- Writing factory code: standard library only; the Go code was written with Edit; red before below.
- Universality: project patterns are read by the same masker.
- One action, one way: one masker; see `similar`.
- Changing the factory: invariants kept: `view`'s order, never less than today, today's bytes when the one-line view adds nothing.

`project differs:` n/a -- package-internal; a project's shapes come by `secret_patterns`. `free agent:` not worse; the factory only masks more.

Choices beyond `otherwise:`: unchanged from round 1 (a first piece not at the start hides the whole reading; a span over only white space or the lead makes no mask).

## Other

- similar: `grep -rn "local\.ModelView(line)\|view(s, line)\|func covered\|ContainsFunc(was\|strings\.Join(strings\.Fields(" factory/tools` (tests excluded) -> `knowledge.go` (the control, `Redacted` and `OneLine`); `pages_check/selfcheck.go`, `collect/collect.go`, `dashboard/capture.go`, `dashboard/blocks.go`: differs: they flatten text and map no spans back. `local.RedactJoined` with `shownAt` maps one zero-width run: differs, unexported.
- Still open (analogs, not edited): `Authorization:` then a bare opaque value on the next line; `view`'s other doors; `local.Store.Check`; direct `RedactText` callers.
- friction: n/a -- no tool a role calls. New config keys: none. Needed from integration: none. Carry: skipped by dispatch.
- Lines, `git diff --numstat origin/main...HEAD`: code 107 added, 3 removed; test 64 added. Nonblank (`git diff origin/main...HEAD -- <file> | grep -E '^\+' | grep -v '^+++' | grep -vE '^\+\s*$' | wc -l`, `-` alike): code +101 -3, test +62 -0. **estimate: 90; over by 11** (the last round stood at +106).
- Hygiene: the two by-hand probes edited `knowledge_test.go` in place; it was restored from a byte copy in the scratchpad (sha256 `a6a60bdf...` before and after).

## Witness

Red before (new tests, code of `8365b45a`):

```
--- FAIL: TestRedactedLineAfter (0.01s)
    knowledge_test.go:1412: "\u200eCookie: opaqueValue1 Bearer\ndXNlcjpwYXNzdXNlcjpwYXNz": "Cookie: opaqueValue1 <secret>", again "<secret>", one line "Cookie: opaqueValue1 <secret>"
    knowledge_test.go:1412: "Cook\u200eie: opaqueValue1 password:\nhunter2hunter2 tail": "Cookie: opaqueValue1 <secret> tail", again "<secret> tail", one line "Cookie: opaqueValue1 <secret> tail"
--- FAIL: TestRedactedNeverShowsMore (2.06s)
    knowledge_test.go:1439: 8 texts show more than today, first "\r\nword\rX-Api-Key: \r\u200bAuthorization: hunter2hunter2"
FAIL	factory/tools/knowledge	2.064s
```

After commit `a7dc03b5` (`go test`, `go vet`, names, `ci.py --local --head HEAD`; three `refs: not judged` lines of `forge/COORDINATOR.md` trimmed):

```
ok  	factory/tools/knowledge	2.778s
ok  	factory/tools/free	20.911s
ok  	factory/tools/journal	1.400s
ok  	factory/tools/dashboard	2.992s
ok  	factory/tools/secret_rows	1.334s
ok  	factory/tools/local	0.027s
vet=0
factory/tools/knowledge/knowledge.go
factory/tools/knowledge/knowledge_test.go
ok   carry  1.9 s
refs: green
ok   refs  3.4 s
ok   landing  0.5 s
ok   rates  0.2 s
not built: 0
ci=0
```
