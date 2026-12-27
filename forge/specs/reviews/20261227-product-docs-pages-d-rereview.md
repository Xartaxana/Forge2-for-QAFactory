# Re-review: factory/docs/collect.md, fix round (t-11175ERL)

Reviewed head 1528b85e; the fix diff ends at the page's blob at that head (ed6cb974). First verdict: 20261227-product-docs-pages-d-review.md. "Blocking" means false as written. Runs used the package named in the dispatch, in a fresh project, with invented names; two lists of names and addresses were run against the package code in a scratch copy of `factory/`.

## Verdict lines

- factory/docs/collect.md: blocker -- the fix round is applied as asked, but four sentences it added are false for a case the first critic had not run (N1 to N4); N1 and N2 promise more cleaning than the code does. N5 and N6 do not block
- failure_class: capability (the replacement texts of the first verdict, not the builder's work)
- R2, findings against hunks: fit_with_fixes -- all eleven are applied in their place; N1 to N4 are in the new texts
- R4, changes nobody asked for: fit -- outside the literal replacements there are three: "of the secrets and mail addresses the program recognises" (Writes, fault note), "file or folder" (Left out), and the order of the D6 paragraph. All three follow from a finding and are true
- R6: fit -- no Cyrillic and no secret-like string in the page or here; commands are spelled as the usage output spells them
- class completeness: mail forms (24 tried), names by length, script and place, price by session id, file and model, kinds of stop, tracked records, reasons of a refused finding
- otherwise: the cases tried and got wrong by the page are those of N1 to N4
- one road: fit -- the difference between the two hosts in N3 comes from their data rows
- factory node, tests, duplication, code quality: not judged -- text only
- replacement texts: N1 to N6 re-read against code or a run; not re-read: none
- probe: none -- a docs-only gate, no new behaviour

## First verdict, finding by finding

- fixed: D1 (all six places; the sentence added after line 100 is wrong in one part: N1)
- fixed: D2
- fixed: D3 (the two old sentences are gone; the new text is wrong in parts: N2)
- not fixed: D4 -- the old condition is gone, but the new "only when" is false: N3
- fixed: D5
- fixed: D6
- not fixed: D7 -- a folder is now named, but "entries not taken" is still not what is counted: N4
- fixed: D8 (one exception has no record to point at: N5)
- fixed: M1
- fixed: M2
- fixed: M3

## New findings: factory/docs/collect.md

**N1, blocking** (line 101). "Of an address with an unusual mark before the `@`, such as an apostrophe, a part can stay."
The whole address stays when the mark stands right before the `@`. The words files and the pack file of a run hold `anna!@example.com` whole; `anna'@example.com` and `anna#@example.com` behave the same. An underscore in the first name after the `@` also keeps the address whole, though it has a dot: `anna@my_host.example.com` (run). Control: `ann@example.com` became `[masked]`. Cause: tools/collect/collect.go::emailRe.
Replacement for the three sentences from "A mail address is recognised" to "a part can stay.": "A mail address is recognised by its usual form. An address written in another way can stay, whole or in part. Not recognised are, for example, one with no dot after the `@`, such as `name@intranet`, one with a quoted name, one with a number address in square brackets, one with an underscore in the first name after the `@`, and one with an unusual mark, such as an apostrophe, right before the `@`. When such a mark stands further to the left, the part up to the mark stays."

**N2, blocking** (line 103). "One of one or two characters is, in most scripts, replaced inside paths alone. [...] Any other is replaced inside longer words too. The pack warns you about a user name of one or two characters, not about the other cases or a short project name."
- A short name is replaced only right after a slash, a backslash or `~`. Run with user `zq`: `/opt/zq/x` becomes `/opt/<user>/x`, but the paths `zq/file` and `/opt/my-zq/x` stay whole. For project `qa`, `see qa/x.txt` stays.
- "Any other" covers names of three or four characters with a mark, such as `a-b1`; the code treats them as `anna`: `xa-b1x` stays (hide.go::nameRule).
- A long name in another spelling stays: user `josé`, text `jose`.
- The warning also comes for a word of the full name: "Q. Li Petrova" sets it (hide.go::newHider).
Replacement, from "How far a name" to "a short project name.": "How far a name is replaced depends on its length. One of one or two characters is, in most scripts, replaced only right after a slash, a backslash or `~`: for the user `zq`, `/opt/zq/x` changes, while `zq/x`, `/opt/my-zq/x` and `zq` in a sentence stay. One of three or four characters, all of them plain Latin letters, digits or marks, is replaced only where no plain Latin letter or digit touches it: `anna` stays in `annasmith`. Any other is replaced inside longer words too. A name spelled in another way than your system holds it, such as without its accent, stays. The pack warns you when your user name or a word of your full name is of the first, shortest kind, not about the other cases or a short project name."

**N3, blocking** (line 72). "A request can be priced only when the program learned the session id as the request ran [...] Otherwise the price is missing or incomplete, and the words beside it say so."
With no session id the program looks through the Claude Code session files for the one that holds the printed start line of the request (tools/host_adapter/transcript.go::find, ::printedFiles; the Codex profile is excluded there). Runs, each a request with an invented session file:

| Session id | File | Model | Price | Gaps |
|---|---|---|---|---|
| none | holds the start line | listed | 0.0048 USD | `price_incomplete` |
| learned | there | listed | 0.0048 USD | `price_incomplete` |
| learned | there | unlisted | none | `price_incomplete` |
| learned | there | in the correction file alone | priced | `price_incomplete` |
| learned | absent | -- | none | `unmeasured` |
| none | none | -- | none | `unmeasured` |
| learned | there, no model use | -- | none | none |

The first row breaks "only when"; the last has no price and no word beside it. (`price_incomplete` in the listed rows comes from fields my invented files lack.)
Replacement for the whole paragraph: "A request can be priced only when the program finds the session file of the chat that ran it and can read it, and the price list or your correction holds the model. It looks for the file by the session id it learned as the request ran. With no such id it looks, for Claude Code alone, for the file that holds the line `factory free start` printed for this request. When no file is found, a file is not read whole or a model has no price, the price is missing or incomplete, and words beside it say so. A session file that shows no use of a model for the request gives no price and no such words. In a trial, requests run outside a chat, with no session id, were marked as unmeasured."

**N4, blocking** (line 84). "how many entries of `collect/` were not taken; a folder that was left out counts as one"
Earlier packs are entries of `collect/` that are not taken, and they are not counted: a second pack in a folder that held `pack/` with one file gave `"left_out": 0` (tools/collect/pack.go::pack skips the name `pack`). Control: a tracked words file, an unknown folder and a folder inside `findings/` gave 3.
Replacement: "how many entries of `collect/` were left out; a folder that was left out counts as one, and earlier pack files are not counted"

**N5, not blocking** (line 98; builder's remark 3). "Names and paths stay as they are in these records, except in a kind or a gap word too long to keep whole."
"These records" are words, fault notes, doubts and returns; a gap word stands only in `paths/`, so the exception points at a record the sentence does not name, and the page does not say here that names stay in `paths/`.
Replacement: "Names and paths stay as they are in these records and in those of `paths/`, except in a kind or a gap word too long to keep whole."

**N6, not blocking, outside the fix diff** (line 101; builder's remark 5). "the ones you added to project knowledge"
False in the plural: a project holds one pattern. Run, with an answered question as source: the first `knowledge set secret_patterns` was taken; a second value was refused ("stays: only a new answer of theirs changes it"); `secret_patterns.two` was refused ("takes no field"). Words with a text of each shape kept the second one. safety.md says it rightly.
Replacement for the sentence: "Secrets are found by the shipped patterns and by your own pattern, if project knowledge holds one."

## The builder's remarks

1. D6 order: reads true as one text. Every case was run: absent, empty, over 1 MiB, not UTF-8, NUL byte, a key split by an invisible character; each message is as the page says.
2. "file or folder": true; the print named `collect/words-before` and `collect/findings/sub`.
3. "these records": the doubt is right, see N5.
4. The Writes bullet: true, and it agrees with line 98.
5. The plural: false, see N6.

## Spot-checks that hold

- M1: the named file was byte-equal after `collect words`.
- D2: the brief's plan form tells the planner to replace names; tools/collect/collect.go::Doubt checks only for an empty text.
- D5: two requests stopped while the first stage was out left no new file in `paths/`; the finished onboarding left one.
- D8: a long kind with `/opt/zq/x` is stored with `<user>`.
- M3: tracked fault notes and paths were packed, the tracked words file was not.
- "A path that reaches your project through a link": the link path stays and the real one becomes `<project>`, also when the pack is run from the link.

## Trail

Read: the first verdict, the fix diff, the page; tools/collect (collect, hide, pack) whole; in part tools/free, dashboard, host_adapter, knowledge, paths; data/; docs/dashboard.md, knowledge.md, safety.md.

Runs, in the scratch folder t-11175ERL-1:
- `collect words --file w.txt`, `collect finding --file <each bad file>`, `collect pack` -> N1, N2, N4, remark 1
- `free start --onboard` to its end; `free start --new --request-file rq.md` six times with and without a session id -> N3
- `free resume --task <id> --choice stop`, twice -> `state: stopped`
- `knowledge set secret_patterns` in a copy of the first critic's project -> N6
- `go test -run TestProbe` in the scratch copy -> the tables of addresses and names

Not run: a full name taken from the operating system (the name was passed to the code directly), Windows, macOS, a real chat's session file, a Codex session.
