# Verdict t-11185YTF: forge/CLOUD.md, "Before the start" (L-700VTL)

Judged: the text standing in the main checkout after the coordinator's addition (forge/CLOUD.md at 7897 bytes), not the older diff file.

cloud-start rule: blocker -- the take is not pushed, so the cloud session never sees it, and the freeing step added to repair the landing fails in the case it was measured on
failure_class: spec

- E1 the moved sentence: fit_with_fixes -- the duty is whole; two readings to close (F4, F5)
- E2 both halves of L-700VTL: blocker -- the cloud side still sees nothing (F1); withdrawal rests on a session that may be gone (F3)
- E3 open cases: fit_with_fixes -- only "a start with no take" is named (F3, F6)
- E4 who, when, command, what code refuses: fit_with_fixes -- the refusal does not print the name, and the holder is not refused (F2)
- E5 no contradiction, and the merge: blocker -- F1; also F3 against Parallel writers (6) and Owner away
- E6 cost and carrier: fit_with_fixes -- worth its cost; the cheapest carrier for the cloud half is unused (F1); the case's number is wrong (F7)
- sibling, a local card or session: fit -- the duty is not owed there (Seam notes)
- VARIETY: fit_with_fixes -- an unstarted card, a dead proposer and a brief without records had no road; R2 and R3 give one
- otherwise: tried a card with a dead proposer, a take by the starter itself, a record dropped on the base, a main pushed mid-work, a brief with no records; the first four go wrong today (F1, F2, F3)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the page's header contradicts the new section (F5); no second copy of the duty found: grep for `CLOUD.md`, `cloud session`, `spawn_task`, `proposed card` over forge/*.md, tools, hooks, .claude
- One road: fit -- a forge rule for forge sessions; no language or project name
- class completeness: axes walked: take pushed or not, record state on the base, who writes second, card started or not, local sibling

## Findings

**F1 (blocks). forge/CLOUD.md, second bullet: the take must be pushed before the start, and then no freeing is needed.**

The coordinator's question. `set --state in_work --note` writes `state`, `by`, `since` and one `history` entry. History is append-only and merges. `state`, `by`, `since`, `commit`, `reason`, `probe`, `redecide`, `answer` and `carried` are one group (`worklist.py`, `GROUPS`): if both sides changed it differently, the merge stops. So (a), the mark only in `--note`, is right. (b), freeing before landing, is right only when the group returns to exactly what the merge base holds.

Results of `worklist.merge_record`, in memory:

| Sides | Result |
|---|---|
| take unpushed, still held; cloud in_work or done | stops |
| take unpushed, freed; base `open` | clean |
| L-684YTF, real three versions (base `dropped`, main `open`, cloud `in_work`) | stops |
| the same after the rule's take and `--state open` | **still stops** |
| freed, then taken by another local session | stops |
| take reaches origin/main after the clone, cloud merges main mid-work | stops |
| take pushed first, cloud takes over and closes | clean |
| the same, but the starter frees as the text orders | **stops** |
| take pushed first on a `dropped` base | clean |
| `note_ru` changed on both sides, any road | stops |

So the added sentences do not cure the measured case: that record was `dropped` on the base, and `open` is a change too. The mid-work row is likely: the two stores are committed whole, so any neighbour's commit carries the unpushed take to main, and this page orders the cloud session to merge `origin/main` before its first push. Freeing also reopens the record to a second local take before landing.

The unpushed take guards only the owner's computer. In the recorded loss the order was the reverse: the local Lead took both records at 14:05Z, and the cloud session took them at 14:10Z because origin/main showed them `open`. Under the text, a take-over of a carded record that is not pushed gives the same loss again.

Pushing first repairs all of it, but then the cloud session is refused at its own first `set` (`held in_work by <starter>`) and nothing tells it that this is expected. It needs one line in "First command", a page the start print already sends every cloud session to: the cheapest carrier that exists. Fix: R2 and R4.

**F2 (fix before merge). Same bullet: "Code then refuses a second take there; whoever takes such a record over reads the name".** `hold_refused` prints the last note only when it starts with `take-over`; the card's name is not in the refusal, only in `worklist.py show <id>`. The holder's own second take is accepted, so a starter that later does the work itself meets no refusal. Fix: R2, R3.

**F3 (blocks). Same bullet, last rule sentence: "A proposer whose card is not started when its own session ends withdraws the card and frees the records".**
- It cancels a card left for the owner to start in the morning, which is what a night card is for.
- A session that dies does neither, and only the proposer can withdraw. Parallel writers (6) then tells the Lead to take over a dead session's takes, although a cloud session may be working on them.
- It is due at session end, when the session reads the session-handoff skill, not this page.

Fix: R3 and R5.

**F4 (fix before merge). First bullet.** "Tell the owner at once" does not say what: she must start the card with the Lead's model picked. And a proposer may be gone when the owner starts the card, so "read the model from the first events" has no actor. Fix: R1.

**F5 (fix before merge). forge/CLOUD.md line 3 and the pointer in forge/COORDINATOR.md, Tiers and roles.** The header says the page is read by a cloud session and holds only what differs on the cloud host; the new section is neither. The pointer has no verb and stands under a sentence about the model only, so a starter who already knows the model skips the take. Fix: R0, R6 (+41 bytes; 63070 becomes 63111, ceiling 63187).

**F6 (fix before merge). A cloud session that proposes work for records the owner's computer holds is not named.** It cannot see those takes, and its own do not reach main before landing. Fix: last sentence of R3.

**F7 (fix before merge). The case's number.** The cloud retro (97c093c4, branch `claude/friendly-bohr-y5t9ea`) gives [private] tokens as the Lead's own use before the first line of code and names [private] for the critic separately. "A spec and a plan critic, about [private]" merges the two. Fix: in R2.

## Replacement texts

R0, the first sentence of line 3, and its last clause:

> Read by the Lead or the Architect of a cloud session after `forge/BOOT.md`, when the start print shows the `cloud host` line; its first section, Before the start, is read on the owner's computer by whoever starts or proposes one.

> this page holds only what differs on the cloud host and what a cloud start needs.

R1, first bullet, up to its brackets:

> - For Lead-class work name the Lead's model in the start call. When the call answers that the model was ignored, tell the owner at once, in one line: start the card with the Lead's model picked. Whoever made the call reads the model from the session's first events before the track goes on; when that session has ended, the cloud session's own first message says it (Role and acceptance).

R2, replaces the second bullet:

> - A cloud session sees only the work list pushed to `origin/main` before its clone. So before the start call or the card, in the main checkout, the starter: (1) takes every record of the brief, `python -B forge/tools/worklist.py set <id> --state in_work --note "cloud: <name of the session or card>"`; a refusal means another session holds the record: it leaves the brief; (2) commits the two stores and pushes `main`, and makes no start call and no card before the push is through; (3) writes that name and the record ids into the brief, or `records: none`. After the push nobody on the owner's computer changes these records until the cloud branch has landed, and the starter does not free them: a state or a `note_ru` changed on both sides stops the stores' merge. (discipline; detector: the cloud session's check, First command; none for a brief with no name) (case: L-700VTL, 27.12.2026: a card proposed at night for two records was started after a local Lead had taken both; the cloud Lead used about [private] tokens and its plan critic [private], by its retro, before the clash was seen; L-684YTF, the same day: `state: changed on both sides`)

R3, a new bullet after it:

> - A record whose history holds a `cloud: <name>` note belongs to that cloud session, also when its starter has ended (Parallel writers (6) does not free it) and also for the starter itself, whom code does not refuse. The refusal does not print the note: read it with `worklist.py show <id>`. Take the record back only when the card is known not started, or the session has stopped: `set <id> --take-over --reason "taken back from cloud: <name>"`, the holder itself `set <id> --state in_work --note "taken back from cloud: <name>"`; push before any work, and have the card withdrawn if its proposer still runs. Not known: ask the starter or the owner, and do other work meanwhile. A cloud session starts and proposes no other session: it names the work in its pull request. (discipline; no detector)

R4, a new second bullet under "First command":

> - Before any work read each record of the brief with `worklist.py show <id>`. It is yours when it is `in_work` and no `take-over:` or `taken back` entry follows the note `cloud: <the name in your brief>`: take it with `set <id> --take-over --reason "cloud start: <name>"`; the refusal of a plain take is expected here. A brief with record ids and no name: take the records that are `open` and say so in your first message. Any other record is not yours: do not work on it, name it in your first message and go on with the rest.

R5, a new bullet in `.claude/skills/session-handoff/SKILL.md`, section 5:

> - A cloud card this session proposed and nobody started: withdraw it, set its records `--state open` and push; a card the owner is to start stays with its takes, and the closing message to her names it. (partner: forge/CLOUD.md, Before the start)

R6, the end of the COORDINATOR line:

> before starting or proposing one read `forge/CLOUD.md`, Before the start (its model; the take of its records).

replacement texts: R0, R1, R2, R3, R4, R5, R6 re-read; not re-read: none. Traced: R2 with R4 on an `open` and a `dropped` base (clean); R3 by the holder before the clone (R4 stops the cloud session) and after it (the merge is clean, but both work, hence "known not started"); R3 by another session after the clone (merge stops, same guard); R5 before a start (record `open`, R4 stops a stale card).

## Seam and class notes

- Local sibling: a local session shares the main checkout's store and `worklist.py` refuses a linked worktree, so its first take is refused before money is spent (Parallel writers (2)). CLOUD.md hides nothing a local starter owes.
- Cost: per start, one `set` per record, one commit and one push, paid by the starter; per cloud session, one `show` and one `set` per record. Small against the recorded loss of about [private] tokens.
- PR 332 needs a hand decision on L-684YTF's `state` and `note_ru`; no wording here changes that. Its landing is the coordinator's present work.

## Spot-checks

- The old model sentence against the new bullet: every duty is present. Positive control: the removed line in the diff.
- PRs 317, 318, 332 "each say" the Architect's model: confirmed in the three decision lists on their branches.
- The refusal: a second local take is refused; the same session's is accepted.
- Not verified: that a cloud clone is taken at the start and not when the card is proposed (host behaviour); R4 is safe either way, since an `open` record under a named brief is not worked on.

probe: none -- a rule text, no new code behaviour

## Trail

Read: forge/CLOUD.md whole; forge/COORDINATOR.md lines 84-123 and the bindings line; the session-handoff skill; `worklist.py` set, hold, take-over and merge code; `session_start.py` takes; records L-700VTL, L-689YTF, L-691YTF, L-696CWD, L-684YTF; the cloud retro 97c093c4; the decision lists of PRs 317, 318, 332. Two notes of the project memory on cloud starts.

Run: `merge_record`, `set_state`, `take_over` and `hold_refused` in memory from scratchpad/t-11185YTF-1 (m.py, m2.py, m3.py); the real versions are merge base cf7688576, `main` and `origin/claude/inspiring-wozniak-we28r6`. `forge/worklist.yaml` was not written.

- `python -B forge/tools/size_ratchet.py`, last line: `tests: 35225 lines, product: 42644 lines (ratio 0.83)`; its rule row: `rules_coordinator: 63070 bytes (ceiling 63187)`
- `python -B forge/tools/refs.py check`, last line: `refs: green`

## Re-review of the fix

fix of the blocker: fit_with_fixes -- the guard holds in all three places; the landing road needs a name (F8, fix before merge)

- (1) R2 step 2: guard kept: no start and no card before the take stands on `origin/main`, the state the clean merge was traced from. During the landing the unlanded take still refuses other local sessions, and no card exists yet.
- (2) R2 first sentence: guard kept, same meaning.
- (3) R3 and R5: guard kept. Until the freeing or the take-back lands, a stale card could still pass the cloud check; R3 forbids work before the landing, R5 withdraws the card first.

**F8. forge/CLOUD.md, Before the start, second bullet, step (2): "by the usual landing".** No rule file defines it (grep over COORDINATOR, BOOT, CLOUD, CLAUDE, skills: only this line; positive control: `lands it` finds Parallel writers). A second Architect session does not land main itself: its road is "the holder lands it" (COORDINATOR, Parallel writers), which this step does not name, and a red or slow landing has no answer. The bracket is also too wide: the host's activity list shows a direct push of `main` accepted on 26.12.2026 at 23:14Z (dcb4e5b52), two minutes after its `all-green` passed; what is refused is a commit without that check. Replacement for step (2):

> (2) commits the two stores and gets them onto `origin/main` by a landing pull request (`main` takes only a commit whose `all-green` check passed); a session that does not land `main` itself asks the session that does (COORDINATOR, Parallel writers). It makes no start call and no card before the take stands on `origin/main`; while the landing waits or is red, it does other work;

replacement texts: F8 re-read; not re-read: none
