# Re-review: craft pages, group A, fix round (t-10983SDF)

Reviewed: the fix diff 1dd2bcbd..aaf37273 for performance, security, privacy, compatibility and their row files, against the first review (t-10980SDF). L numbers are lines at aaf37273.

## Verdicts

performance: fit_with_fixes -- findings 1-5 closed; one added sentence leaves the result word open (N1, does not block)
security: fit_with_fixes -- findings 6-11 closed; the token example can give a false hole (N2), the written-cases line keeps half of the control (N3); neither blocks
privacy: fit_with_fixes -- findings 12-16 closed; the address rule stops short of phone numbers (N4, does not block)
compatibility: fit -- findings 17-21 closed; nothing new
group: fit_with_fixes -- all 10 blocking findings closed, 0 blocking now, 4 small fixes of one clause each
rows (criteria): fit -- the one changed criterion (compatibility, 3) matches the page's L5, L78 and L93
one road: fit -- no fix adds a language, project or tool as a condition
project differs / free agent / harness: fit -- nothing in the fixes touches these answers; the pages stay text alone
otherwise: fit_with_fixes -- tried: runs on both sides of a median target (N1); a sign-up asking for a phone number (N4); a standard not named (door now at security L26); a stand with no clock hook (door at privacy L52); a look no requirement sets (door at compatibility L78)
variety: fit -- no fix stops a stage; each new wait for the word leaves the rest going on
duplication and consistency: fit_with_fixes -- N3; the overlap of security and privacy (15) is gone
code quality, tests: n/a -- texts only
probe: none -- no new behaviour in code
class completeness: harm on a stand, false "held", false "broken", norm wording and dead ends walked again over the added text of all four pages; leftovers are N1-N4

## Findings of the first review

Performance
- 1: closed. L39 carries the percentile rule. The fixer's narrowing, "Where a handful of runs fall on both sides", is sound: a large sample judged at a percentile always has runs past the line. See N1.
- 2: closed. L43 and the waiting list both guard a shared stand.
- 3: closed. L28 says "not judged".
- 4: closed. A scratch page of known delay replaces the unclear sentence.
- 5: closed, all five parts: baseline build, same data for both builds, endurance run, both examples.

Security
- 6: closed. L40 and L66 ask for the refused account's own allowed call; the example that replaced L107 shows it. A sibling is left: N3.
- 7: closed. L59 and the L71 list put a crawling scan and installing a scanner under the word.
- 8: closed. L27 says "not judged".
- 9: closed. L44 adds the hand checks, marked "as a start and never a list"; the example is swapped. See N2.
- 10: closed. L26 has the earlier-version note, the opened-text rule and the door for another standard.
- 11: closed. L47 stops on that hole, tells the person who gave the request, and goes on. The after-sign-out and extra-field examples have their controls. The Lead's phrase in "A proof" agrees with L47.

Privacy
- 12: closed. L52, L69 and L44 carry the guards.
- 13: closed for addresses, at L39. See N4 for the neighbour.
- 14: closed. L45 and the Lead's written-case line L50 say the same, "the export holds what the product says it holds". Where the product says nothing, L29 gives the "not judged" road.
- 15: closed. "email" and "card data" left security L33 and L45, "tokens" left privacy L42; L13 of security still points to privacy.
- 16: closed. L52 looks for an older record before "not measured".

Compatibility
- 17: closed on the Outcome, L78, the own question L93 and criterion 3.
- 18: closed. L44 and the L69 list.
- 19: closed. L29 uses the ruling's words, "the project has no norm", where the first review wrote "no list"; the ruling wins.
- 20: closed. L42 separates device mode from a system emulator, as study A2 does; L75 names the kind.
- 21: closed. Both examples give version, system, screen and kind, and the broken item names a target without the fault.

## New findings

N1. Does not block. performance L39: "Where a handful of runs fall on both sides of the line, say so; that is not held." It does not say which word to use. Input: target "median under 1 s", 7 runs, median 0.8 s, one run 1.1 s. A weaker agent reads "not held" as "broken" and writes a bug on a median that met its target. Fix: replace "that is not held" with "that is neither held nor broken: write not measured, too few runs".

N2. Does not block. security L44: "change one character of your own token and resend it". In a signed token the last character often carries unused bits, so a changed last character can decode to the same signature. Measured on a 32-byte signature: 3 of the 63 other last characters decode the same, 0 of 63 for a middle one. Input: the agent changes the last character and a correct server accepts it. Output: "broken", a false hole reported at once. The wording came from the first review. Fix: "change one character in the middle of your own token's signature or value".

N3. Does not block. security L54: "Each refusal case carries its precondition "the allowed user succeeds with the same request"". This is the half control finding 6 fixed at L40 and L66. A case written from L54 and run later by another person passes on an expired session. Fix: add after the quoted words "and, for a refusal by identity or role, "the refused account makes an allowed call with the same session"".

N4. Does not block. privacy L39: "never an invented one at a public provider" covers only the address. A sign-up that sends a text message reaches a stranger through an invented phone number, the same harm as finding 13. Fix: add "The same holds for a phone number: one the project owns, or none; where the form demands one and the project has none, ask."

## Seam and class notes

- Considered and not a finding: compatibility L5, L92 and criterion 2 say "emulation" without "system emulator". L42 and L75 make the reader say which one ran, so no result is misread.
- Not a finding: with a `.example` address no confirmation mail arrives; privacy L39 names the project's mailbox as the other road.
- No rule was lost to the size cut: the sentences removed are only those the first review asked to replace. Sizes are 14,279, 14,284, 14,179 and 12,882 bytes, under the cap of 15,000.
- The fixers' commit bodies state no deviation; the two seen (1 and 19) are judged above.

## Spot-checks

- Study B2 marks the Developer Guide's chapter list as that of 4.0.3: matches security L26.
- Study B2 practice 8 gives the export's machine-readable format, and completeness only under `synthesis`: matches privacy L45.
- Study A2 calls slow decay an endurance question, and keeps a virtual device that runs the OS apart from a resized viewport: matches the performance and compatibility fixes.
- Negative for N4: "phone" in `test-data` and privacy has 1 hit, an example, no rule; control "seed" in the same command hits `test-data` many times.
- No character outside ASCII in the four pages.

## Trail

- Read: dispatch header, first review, the fix diff, the four pages and four row files at aaf37273, brief lines 1-110.
- By search only: the rest of the brief, studies t-10955SDF and t-10956SDF, `test-data`, `stand`. RULES.md was not reopened.
- Commands: the header's `git diff`; `git log` on the eight files; `git status --short` (empty before this file); `check_page.sh` for each page: `page check: ok` four times; a short Python count for N2: `43 last char variants decoding the same: 3 ; middle: 0`.
- Nothing but this file was written.
