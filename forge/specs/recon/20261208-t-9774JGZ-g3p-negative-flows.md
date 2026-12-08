# Scout t-9774JGZ: negative flows at the test plan stop G3.P (final message, verbatim)

Digest t-9774JGZ (scout, read only). No shell: the DoD `python -B forge/tools/refs.py check` was NOT run here; it is the Lead's run.

Base: forge/specs/20261125-forge2-light-factory-spec{,-part3,-part3b,-part4,-part4-2,-part5}.md
V4 classes (C3-2 at_stop, spec.md): approved -> exited; fixes -> fix_round; partial -> returned rows staled, open; intent changed -> approved_plan_seq null; stop -> stopped. Free words are classed by the conductor (C4-1, A3), never by code.

| Scenario | V4 class | Verdict | Cards | Gap |
|---|---|---|---|---|
| S1 drop check | fixes | partly | C3-2, C3-3 G3.2 | no "drop" rule; a dropped requirement owes G3.2 unless the performer writes reason "person decided not to check" |
| S2 automate | fixes | partly | C3-1 mode, A2 | stage 4 write needs a tests root; none known -> one `critical` root question |
| S3 manual only | fixes | covered | C4-4 K13, C3-5 | manual run -> `pending: judgment owed` |
| S4 other env + address | fixes | partly | C3-1 `executable_where`, C4-4, A9 | `not executable here` is not among the 8 reasons (C3-3); per-check address has no stand carrier, only project key `stand` `variants` |
| S5 automate everything | fixes | partly | G3.C | no cap on automation; critic judges pyramid only |
| S6 no autotests | fixes | partly | A2 edge (part4) | write scope covered; stage-4 exit with zero test rows not stated |
| S7 add check | fixes | covered | G3.2, A3 | none |
| S8 reject whole plan | stop or intent changed | partly (fork) | C3-2 at_stop | no class for "reject"; stop -> stopped vs intent changed -> sources/plan reopened is unresolved |

Siblings: G1.P (sources, understanding + approve) has the same five classes; intent changed reopens sources. G5.P (bug_or_not) has no V4 class; free words become a remark or a follow-up (C4-3).

Quotes (Lead spot-check):
- A3: "free words with no option -> V4 class by the conductor, else the question stays open"
- C4-4: "A check whose `executable_where` is another place -> not run here, `not executable here: <where>`"

Trail: Grep `G3\.P|G1\.P|G5\.P` and `V4|intent changed|partial` (spec*.md); `executable_where|V4` (spec*.md, positive control: "no autotests" hit in part4); `Left to you|not executable here|per check|variants`; `no reliable expectation source|person decided not to check|not run here|another place`; `drop this check|automate this check|...|rejects the whole plan` (-i, no hit in spec*.md). Files read: spec.md 90-120, 138-140, 180-209; part3 38-59, 119-131; part3b 15, 23, 49-82; part4 40-52; part4-2 26-39; part5 42-53.

Not done: parts 8, 10 and the 20261208 drafts were not read (later amendments may change the V4 wording); the DoD run; no check of the stage-4 exit with zero test rows beyond card text; S1-S8 are not mapped to fixed labels by any card; the "approve, and do not stop here again" waiver at G3.P was not traced.

Lead's check: both quotes found once each by grep -c (A3 in part4, C4-4 in part3b); refs.py check green.
