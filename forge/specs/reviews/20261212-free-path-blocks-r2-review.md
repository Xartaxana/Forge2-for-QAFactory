# Review r2: free-path blocks spec and its card-edits split (t-10178PKP, critic)

Files: forge/specs/20261212-free-path-blocks-spec.md, forge/specs/20261212-free-path-card-edits-spec.md. Base 2a181163 (HEAD d60d2238 adds journal only).

## Verdict lines

- spec (both files): blocker -- 1 blocking finding (N1); failure_class: spec (the r1 review's own fix text, carried verbatim)
- r1 findings 1-10: 1 partly (N1), 2-6 fixed, 7 partly (N3), 8 fixed, 9 partly (N4), 10 fixed
- split: fit -- 33 r1 pairs moved, 26 byte-identical, 7 (b5, e3, e4, e6, g2, p2, p3) differ only by their listed fixes; r1 E keys all moved, b5's replaced
- designer's E keys (a3, e3, e4, e6, e7, e8, k3, g2, b5): fit_with_fixes -- N6
- b7: fit_with_fixes -- N5
- e7 "below": fit_with_fixes -- N2
- sizes: fit -- 24,093 B, 23,050 B
- tests (Q5): fit_with_fixes -- N6, N7
- one road: fit -- p5
- VARIETY: fit -- unchanged
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N4
- CODE QUALITY: n/a -- no code
- class completeness: walked: `--free` refusals vs carriers (N1); each "about 0.45 KB" (N3); each "host in `other:`" (N4); each new K vs its test line (N7); q2's siblings b5, b7 (N5)
- probe: none -- a spec gate, no code or tree to mutate

## Findings

N1. BLOCKING (error direction; carrier missing). p2 NEW refuses `context.py --free` when "a story whose flow already runs". `--free` takes no story and the agent-led path has no launch env (part4-2 A2), so the only carrier left is "any open story under `work_root`". Input: story S open on the agent-led path; she asks in a new chat "check the login form" -> `--free` refused, the main mode (P32) gets no pointer or knowledge. K17 tests only the launch env. The agent-led agent is held by the entry line ("a flow's brief: follow that"). The text was r1's own fix. Fix (p2 NEW): delete ` or a story whose flow already runs`.

N2. Not blocking. e7 NEW "the other the entry line below": on the built C4-13 line e4's entry-line text stands before it, ENTRY (e3) on the line above (r1's own text). Fix: `the other the entry line below` -> `the other the entry line above`. E unaffected.

N3. Partly fixed (7). Fix 1 lengthened the entry line: 494 B raw, 562 B with a 26-character package path (scratch build). "about 0.45 KB" in e3, the section 1 Writing-factory-code line and d3's cost text is low again. Fix: `about 0.5 KB` in all three; e3's E key `about 0.5 kb, in every session's start load here`.

N4. Partly fixed (9). g2 reads "a URL", but the parent's Direction of error still says "a secret or host in `other:` words -> redacted at `pack` (C4-9)". Fix: `a secret or host in` -> `a secret or URL in`.

N5. Not blocking (b7; q2 sibling). b7 NEW "no route fits -> a free request" stands on C4-1's project-differs line (route data rows), where it also reads as q2's "missing route row" of a chosen flow, which q2 sends to "the agent-led path of the chosen flow ..., never a free request"; its tail "-> `--route none`" lacks a1's `--follows <route>`. Fix: extend b7 OLD to ``no route fits, or no host profile whose `launch` point is PROVED (a harness with none gets one assembled and probed at the profile step, C4-13) -> `--route none`, never a refusal;`` (1 hit at 2a181163). NEW ``a request whose goal and scope match no whole flow -> a free request (C3-2 FREE PATH; a record by `--route none` only when its agent wants one); a chosen flow with no route row, or no host profile whose `launch` point is PROVED (a harness with none gets one assembled and probed at the profile step, C4-13) -> its agent-led path (`--route none --follows <route>`, A19), never a refusal;``. The E keys stand.

N6. Not blocking (Q5, duplicate row). Gone `a host in `other:` words` counts 0 at base; it kills only r1's g2 text, which g2's present key already kills. Fix: drop the gone key. Also p3 K17 "refused with its door, nothing printed": the door is printed. Fix: `nothing printed` -> `no context printed` (E key `a launch env -> refused with its door, no context printed`).

N7. Not blocking (Q5, the class of r1 finding 5). k3 adds C3-6 K13, but the C3-6 test line has no row for it ("`applicable` by stage, scope, supersedes, rank"). New pair k4: OLD ``rank | frame 2g four properties;`` (1 hit) NEW ``rank, no `--stage` (K13, C3-2 FREE PATH) | frame 2g four properties;``. E part3 present `no `--stage` (k13, c3-2 free path)`.

## Seam and class notes

N2 (part2b) and N2b (part3, part3b, part4-2) are disjoint. e4 and e7 share a part3b line, disjoint anchors (each NEW counted once after). p1, p3, p4 hit at base: the pointer split landed. Stale base: branch tracks origin/ccr-4f606c08-4bu8ql at d60d2238, origin/main b4b75cff (`base is origin/main: no`).

## Spot-checks

- Every OLD of both files (40: c1 in the parent; 39 in the split, g1 twice) hits once at 2a181163, every NEW 0 times. Control per file: a copied fragment 1, plus NUL 0.
- Witness on the scratch build: parent PASS, split PASS, both exit 0. Control on the unchanged copy: 8 and 64 failing lines.
- Killing power: each present key 0 at base, hit on the build (`agent_led`: an unchanged-row guard); each gone key hit at base, 0 on the build, except N6's.

## Trail

Read: r1 review; both files; the diff's non-pair hunks; r1 parent (blob be591c46); definition review F-3, spec q2; C3-2 tool line, C3-6 test line; built C4-13 register, C4-1 edges and project differs, A11; "launch env" greps.
Scripts (scratchpad/t-10178PKP-s): `verb.py` (r1 vs r2); `pairs2.py` (40 pairs, equal to r1's parse on the 28 unchanged); `count2.py 2a181163` -> `pairs 40 off 0`; `git archive 2a181163` into scratchpad/t-10178PKP-1 and -1ctl; `apply2.py` -> `entry_line bytes 494`, with path 562, `craft 26390`; witness -> `PASS`, `PASS`; `keys.py` (killing power).
