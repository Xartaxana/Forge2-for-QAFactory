# Spec, node A: the TLA+ model of the parallel-writers protocol and its runner (L-677NVY)

designer: this file, task t-11121NVY (draft for the Lead's acceptance) | manifest-skip: none
Sources: `forge/specs/20261226-writers-protocol-plan.md` (sections 2, 3, 7); names and paths ruled by
`forge/specs/20261226-writers-protocol-seams.md` (S1 to S3). The builder needs neither to write the files.
The designer had no shell. The Lead then ran this text through TLC 2.19 unchanged: both modules parse, the main runs are
green, each control violates the invariant its row names (`measure/runs/20261226-writers-protocol/experiments/r3/out.txt`).
The Journal bounds of section 4 are the measured ones. A change of a guard, an invariant or a control's switch is reported.

## 1. Scope

owns: `forge/models/writers/{Journal,Worklist,MCJournal,MCWorklist}.tla` (new); the 14 `.cfg` files of section 4 (new);
`forge/models/writers/runs.json`; `forge/tools/tlc.py`; `forge/tests/test_tlc.py` (new); DELETED:
`forge/models/writers/{IdIssue.tla,MCIdIssue.tla,tagged.cfg,plain.cfg,nolock.cfg}`.
Not touched: `journal.py`, `worklist.py`, `dispatch.py`, `forge/mechanisms.json` (node B), `forge/ci-jobs.json`.
variety: none -- forge-side model and CI tool; no factory axis is held, widened or narrowed; `factory/` is untouched.
Checks added, all owned by data (code): the 8 invariants and the coverage of `fires` (presence), a control's named
invariant and the run list against its files (xref), the jar's hash (safety).

Words: a root is one checkout or one clone; a session writes in one root; a process is one running tool call. With
`Locked = TRUE` an action is one atomic step (that IS the lock). With `Locked = FALSE` a process first takes the step
`ReadUnlocked`, which stores what it saw in `snap`, and later writes judged on `snap`: two steps TLC interleaves.

## 2. Module `Journal`: ids and the life of a task

File `forge/models/writers/Journal.tla`:

```tla
---- MODULE Journal ----
(* L-677NVY. The task journal written by several sessions in several roots.
   Code: forge/tools/journal.py (write, issue, load, states, judge,
   vet_launch), forge/tools/dispatch.py (new, collect, clash_of). *)
EXTENDS Naturals, FiniteSets, Sequences

CONSTANTS Roots, Procs,
  SessOf,    \* [Procs -> sessions]
  RootOf,    \* [sessions -> Roots]
  Rank,      \* [sessions -> Nat]: the order of the sessions' file names
  Paths,     \* paths a task may own
  Tagged,    \* TRUE: an id carries its session's tag
  Locked,    \* TRUE: read and write are one step under the root's lock
  Waits,     \* TRUE: fix-stamp, two sessions never stamp one task in one second
  MaxClock, MaxLines   \* bounds: seconds; lines written in all roots

VARIABLES
  clock,   \* the second, one for every root (assumption A4)
  lines,   \* [Roots -> set of lines]
  snap,    \* [Procs -> set of lines]: what an unlocked call has read
  pc,      \* [Procs -> {"idle", "read"}]
  issued,  \* history: every issue event (its id and its line's key)
  wrote,   \* history: [Roots -> Seq(line)]: the write order of a root
  broken   \* history: names of the guard rules broken at a write

vars == <<clock, lines, snap, pc, issued, wrote, broken>>

Home(p) == RootOf[SessOf[p]]
Max(S) == IF S = {} THEN 0 ELSE CHOOSE n \in S : \A m \in S : m <= n
Ids(L) == {l.id : l \in L}

\* The order the tools read lines in: second, file name, place in the file.
Before(x, y) == \/ x.t < y.t
                \/ x.t = y.t /\ Rank[x.s] < Rank[y.s]
                \/ x.t = y.t /\ x.s = y.s /\ x.k < y.k
First(S) == CHOOSE x \in S : \A y \in S \ {x} : Before(x, y)

\* A task's state and held path: the replay of its lines in reading order.
After(q, l) ==
  CASE l.ev = "prepare" ->
         [st |-> IF q.st = "open" THEN "open" ELSE "prepared", holds |-> l.own]
    [] l.ev = "dispatch" -> [st |-> "open", holds |-> q.holds]
    [] OTHER -> [st |-> IF q.st = "none" THEN "none" ELSE "closed", holds |-> {}]
RECURSIVE Replay(_, _)
Replay(S, q) == IF S = {} THEN q
                ELSE LET l == First(S) IN Replay(S \ {l}, After(q, l))
Task(L, id) == Replay({l \in L : l.id = id}, [st |-> "none", holds |-> {}])

Live(L, id) == Task(L, id).st \in {"prepared", "open"}
Accepted(L, id) == \E l \in L : l.id = id /\ l.ev = "accept"
HeldByOther(L, id, path) == \E j \in Ids(L) \ {id} : path \in Task(L, j).holds
NewId(L, s) == <<1 + Max({l.id[1] : l \in L}), IF Tagged THEN s ELSE "plain">>

\* What a call judges on, and whether it may write now.
View(p) == IF Locked THEN lines[Home(p)] ELSE snap[p]
Ready(p) == Locked \/ pc[p] = "read"
Stamp(p, id) ==
  ~Waits \/ ~\E l \in View(p) : l.id = id /\ l.s # SessOf[p] /\ l.t = clock

\* The guard's rules, judged on the lines that really stand at the write.
Rules(p, id, ev, own) ==
  LET L == lines[Home(p)] IN
    (IF \E path \in own : HeldByOther(L, id, path) THEN {"path held"} ELSE {})
    \cup (IF ev = "dispatch" /\ ~Live(L, id) THEN {"not prepared"} ELSE {})
    \cup (IF ev \in {"prepare", "dispatch"} /\ Accepted(L, id)
          THEN {"accepted"} ELSE {})

Put(p, id, ev, own, new) ==
  LET s == SessOf[p]
      r == Home(p)
      line == [s |-> s, k |-> 1 + Cardinality({l \in lines[r] : l.s = s}),
               t |-> clock, id |-> id, ev |-> ev, own |-> own]
  IN /\ Cardinality(UNION {lines[q] : q \in Roots}) < MaxLines
     /\ Stamp(p, id)
     /\ lines' = [lines EXCEPT ![r] = @ \cup {line}]
     /\ wrote' = [wrote EXCEPT ![r] = Append(@, line)]
     /\ issued' = IF new THEN issued \cup {[id |-> id, s |-> s, k |-> line.k]}
                  ELSE issued
     /\ broken' = broken \cup Rules(p, id, ev, own)
     /\ snap' = [snap EXCEPT ![p] = {}]
     /\ pc' = [pc EXCEPT ![p] = "idle"]
     /\ UNCHANGED clock

Init ==
  /\ clock = 1
  /\ lines = [r \in Roots |-> {}]
  /\ snap = [p \in Procs |-> {}]
  /\ pc = [p \in Procs |-> "idle"]
  /\ issued = {}
  /\ wrote = [r \in Roots |-> <<>>]
  /\ broken = {}

Tick ==
  /\ clock < MaxClock
  /\ clock' = clock + 1
  /\ UNCHANGED <<lines, snap, pc, issued, wrote, broken>>

ReadUnlocked(p) ==
  /\ ~Locked
  /\ pc[p] = "idle"
  /\ pc' = [pc EXCEPT ![p] = "read"]
  /\ snap' = [snap EXCEPT ![p] = lines[Home(p)]]
  /\ UNCHANGED <<clock, lines, issued, wrote, broken>>

\* dispatch.py new with no --task: a new id.
Prepare(p, path) ==
  /\ Ready(p)
  /\ LET id == NewId(View(p), SessOf[p]) IN
       /\ ~HeldByOther(View(p), id, path)
       /\ Put(p, id, "prepare", {path}, TRUE)

\* dispatch.py new --task: the id is kept.
PrepareAgain(p, path) ==
  /\ Ready(p)
  /\ \E id \in Ids(View(p)) :
       /\ Task(View(p), id).st # "none"
       /\ ~Accepted(View(p), id)
       /\ ~HeldByOther(View(p), id, path)
       /\ Put(p, id, "prepare", {path}, FALSE)

Dispatch(p) ==
  /\ Ready(p)
  /\ \E id \in Ids(View(p)) :
       /\ Live(View(p), id)
       /\ ~Accepted(View(p), id)
       /\ Put(p, id, "dispatch", {}, FALSE)

\* A close is never refused, a late one too.
Reject(p) ==
  /\ Ready(p)
  /\ \E id \in Ids(View(p)) : Put(p, id, "reject", {}, FALSE)

Accept(p) ==
  /\ Ready(p)
  /\ \E id \in Ids(View(p)) : Put(p, id, "accept", {}, FALSE)

\* git: one file per session, so a merge is the union. It takes no lock.
Merge(a, b) ==
  /\ a # b
  /\ ~(lines[b] \subseteq lines[a])
  /\ lines' = [lines EXCEPT ![a] = @ \cup lines[b]]
  /\ UNCHANGED <<clock, snap, pc, issued, wrote, broken>>

Next ==
  \/ Tick
  \/ \E p \in Procs : ReadUnlocked(p)
  \/ \E p \in Procs, path \in Paths : Prepare(p, path)
  \/ \E p \in Procs, path \in Paths : PrepareAgain(p, path)
  \/ \E p \in Procs : Dispatch(p)
  \/ \E p \in Procs : Reject(p)
  \/ \E p \in Procs : Accept(p)
  \/ \E a, b \in Roots : Merge(a, b)

Spec == Init /\ [][Next]_vars

\* P1: no two issue events, in any roots and processes, carry one id.
UniqueIds == \A e, f \in issued : e # f => e.id # f.id
\* P5: no guard rule was broken on the lines as they stood at a write.
GuardAtWrite == broken = {}
\* P5: a root's own lines of one task are read in the order they were written.
ReadIsWriteOrder ==
  \A r \in Roots : \A i, j \in DOMAIN wrote[r] :
    (i < j /\ wrote[r][i].id = wrote[r][j].id) => Before(wrote[r][i], wrote[r][j])
\* P3: a line written at exit 0 stays in its root.
LineKept == \A r \in Roots : \A i \in DOMAIN wrote[r] : wrote[r][i] \in lines[r]
====
```

File `forge/models/writers/MCJournal.tla`:

```tla
---- MODULE MCJournal ----
(* Session A has two processes and shares root r1 with session B; session C
   writes in the clone r2. *)
EXTENDS Journal, TLC
MCSessOf == [p \in {"a1", "a2", "b1", "c1"} |->
               CASE p = "b1" -> "B" [] p = "c1" -> "C" [] OTHER -> "A"]
MCRootOf == [s \in {"A", "B", "C"} |-> IF s = "C" THEN "r2" ELSE "r1"]
MCRank == [s \in {"A", "B", "C"} |-> CASE s = "A" -> 1 [] s = "B" -> 2 [] OTHER -> 3]
PathSym == Permutations(Paths)
====
```

Named simplifications: a task holds the one path of its newest prepare; `return` and `pending` are folded into `open`;
record ids follow the same `next_id` rule and are not modelled again; a merge takes the other root's lines as they are
now; the numbers `clone_ids` reads from tracked files are left out (they only raise a number).

## 3. Module `Worklist`: one record's hold, its history, the merge

Every write is committed at once, so a root's record is the record of its head commit. A commit is named
`<<root, n>>`, the n-th that root made; the shared first one is `<<Origin, 1>>`. A record's history is a bag (an entry
and how many times it stands): no property reads the order of entries. The plan's `seen` and `ended` are the operators
`Seen(r)` and `Ended(r)` over the history variable `past`, which no action reads.

File `forge/models/writers/Worklist.tla`:

```tla
---- MODULE Worklist ----
(* L-677NVY. One work-list record written by sessions in two roots and merged
   by git with the stores' driver. Code: forge/tools/worklist.py (cmd_set,
   hold_refused, set_state, take_over, cmd_add, hist, pick, merge_appended,
   merge_group, merge_record, merge_records, driver). *)
EXTENDS Naturals, FiniteSets, Sequences

CONSTANTS Sessions, Roots,
  RootOf,        \* [Sessions -> Roots]
  Origin,        \* the place of the shared first commit
  Nobody,        \* no holder, no session
  Locked,        \* TRUE: check and write are one step under the list lock
  Marks,         \* TRUE: fix-inner, a disagreement of two bases is marked
  EntrySession,  \* TRUE: fix-entry, an entry carries its session
  OursWins,      \* TRUE: the merge rule of -X ours (a control only)
  MaxClock, MaxWrites, MaxMerges, MaxSteps, MaxAdds
  \* bounds: seconds; writes per session; merges per root; writes and merges
  \* together; records added per session

VARIABLES clock,
  commit,  \* [Roots \cup {Origin} -> Seq([rec, anc])]
  head,    \* [Roots -> commit name]
  snap,    \* [Sessions -> record]: what an unlocked call has read
  pc,      \* [Sessions -> {"idle", "read"}]
  began,   \* [Sessions -> second of its last take or take-over]
  writes, merges, steps,   \* counters of the bounds
  past,    \* history, beside commit: its [entries, ids, ended]
  broken   \* history: names of the hold rules broken

vars == <<clock, commit, head, snap, pc, began, writes, merges, steps, past, broken>>

\* A record: g the state group <<state, holder, since>>, h the bag of history
\* entries, ids the record ids of the whole list.
Open == <<"open", Nobody, 0>>
Mark == <<"mark", Nobody, 0>>   \* equal to no side's group
Blank == [g |-> Open, h |-> [e \in {} |-> 0], ids |-> {}]
Held(g) == g[1] = "in_work"

Max(S) == IF S = {} THEN 0 ELSE CHOOSE n \in S : \A m \in S : m <= n
Count(b, e) == IF e \in DOMAIN b THEN b[e] ELSE 0
Plus(b, e) == [x \in DOMAIN b \cup {e} |-> Count(b, x) + (IF x = e THEN 1 ELSE 0)]
Within(a, b) == \A e \in DOMAIN a : a[e] <= Count(b, e)
\* merge_appended: ours, then theirs' entries ours lacks by value and count.
Joined(a, b) == [e \in DOMAIN a \cup DOMAIN b |-> Max({Count(a, e), Count(b, e)})]

At(c) == commit[c[1]][c[2]]
Anc(c) == At(c).anc             \* c itself is among its ancestors
Tip(r) == At(head[r]).rec
PastAt(c) == past[c[1]][c[2]]

\* ---- the merge rules: base b, ours o, theirs t ----
Conflict(b, o, t) == o # t /\ t # b /\ o # b
Pick(b, o, t) == IF o = t \/ t = b THEN o ELSE t   \* read when ~Conflict
Bases(x, y) == LET S == Anc(x) \cap Anc(y)
               IN {z \in S : ~\E q \in S : q # z /\ z \in Anc(q)}
Merged(b, o, t) ==
  [g |-> IF Conflict(b.g, o.g, t.g) THEN o.g ELSE Pick(b.g, o.g, t.g),
   h |-> Joined(o.h, t.h), ids |-> o.ids \cup t.ids]
\* git's inner merge of two bases x and y over their own base b.
Inner(b, x, y) ==
  IF Marks
  THEN [Merged(b, x, y) EXCEPT !.g =
          IF Mark \in {x.g, y.g} \/ Conflict(b.g, x.g, y.g) THEN Mark ELSE @]
  ELSE IF Conflict(b.g, x.g, y.g) THEN x ELSE Merged(b, x, y)
\* The record of a set of bases: one commit's, or the inner merge of two.
RECURSIVE Base(_)
Base(S) == LET x == CHOOSE c \in S : TRUE IN
           IF Cardinality(S) = 1 THEN At(x).rec
           ELSE LET y == CHOOSE c \in S \ {x} : TRUE
                IN Inner(Base(Bases(x, y)), At(x).rec, At(y).rec)
Nested(S) == \E x, y \in S : x # y /\ Cardinality(Bases(x, y)) > 1
Refused(b, o, t) ==
  \/ (Conflict(b.g, o.g, t.g) /\ ~OursWins)
  \/ ~Within(b.h, o.h)
  \/ ~Within(b.h, t.h)
  \/ ~(b.ids \subseteq (o.ids \cap t.ids))

\* ---- the hold rule, judged on what really stood in the root ----
WriteBreaks(s, old, new, over) ==
  IF Held(old) /\ new # old /\ old[2] # s /\ ~over
  THEN {"a write ended another session's hold"} ELSE {}
MergeBreaks(b, o, t, n) ==
  (IF Conflict(b, o, t) THEN {"a merge of two different changes"} ELSE {})
  \cup (IF \E g \in {o, t} : Held(g) /\ n # g /\ b # g
        THEN {"a merge ended a hold its base does not hold"} ELSE {})

\* ---- writes ----
View(s) == IF Locked THEN Tip(RootOf[s]) ELSE snap[s]
Ready(s) == Locked \/ pc[s] = "read"
Blocked(s) == Held(View(s).g) /\ View(s).g[2] # s
Entry(s, what, from) ==
  [t |-> clock, what |-> what, from |-> from,
   to |-> IF from = Nobody THEN Nobody ELSE s,   \* a take-over names both
   by |-> IF EntrySession THEN s ELSE Nobody]

\* A new commit c of root r whose parents' ancestors are A.
AddCommit(r, new, A, entries, ids, ended) ==
  LET c == <<r, Len(commit[r]) + 1>> IN
    /\ commit' = [commit EXCEPT ![r] = Append(@, [rec |-> new, anc |-> A \cup {c}])]
    /\ past' = [past EXCEPT ![r] =
                  Append(@, [entries |-> entries, ids |-> ids, ended |-> ended])]
    /\ head' = [head EXCEPT ![r] = c]

\* The whole list is written from what the call has read (View).
Save(s, new, entries, ids, over) ==
  LET r == RootOf[s]
      old == Tip(r).g
  IN /\ writes[s] < MaxWrites
     /\ steps < MaxSteps
     /\ AddCommit(r, new, Anc(head[r]), entries, ids,
                  IF Held(old) /\ new.g # old THEN {<<old[2], old[3]>>} ELSE {})
     /\ broken' = broken \cup WriteBreaks(s, old, new.g, over)
     /\ writes' = [writes EXCEPT ![s] = @ + 1]
     /\ steps' = steps + 1
     /\ snap' = [snap EXCEPT ![s] = Blank]
     /\ pc' = [pc EXCEPT ![s] = "idle"]
     /\ UNCHANGED <<clock, merges>>

Init ==
  /\ clock = 1
  /\ commit = [r \in Roots \cup {Origin} |->
       IF r = Origin THEN <<[rec |-> Blank, anc |-> {<<Origin, 1>>}]>> ELSE <<>>]
  /\ past = [r \in Roots \cup {Origin} |->
       IF r = Origin THEN <<[entries |-> {}, ids |-> {}, ended |-> {}]>> ELSE <<>>]
  /\ head = [r \in Roots |-> <<Origin, 1>>]
  /\ snap = [s \in Sessions |-> Blank]
  /\ pc = [s \in Sessions |-> "idle"]
  /\ began = [s \in Sessions |-> 0]
  /\ writes = [s \in Sessions |-> 0]
  /\ merges = [r \in Roots |-> 0]
  /\ steps = 0
  /\ broken = {}

Tick ==
  /\ clock < MaxClock
  /\ clock' = clock + 1
  /\ UNCHANGED <<commit, head, snap, pc, began, writes, merges, steps, past, broken>>

ReadUnlocked(s) ==
  /\ ~Locked
  /\ pc[s] = "idle"
  /\ pc' = [pc EXCEPT ![s] = "read"]
  /\ snap' = [snap EXCEPT ![s] = Tip(RootOf[s])]
  /\ UNCHANGED <<clock, commit, head, began, writes, merges, steps, past, broken>>

\* began: a session starts at most one hold of the record in one second.
Take(s) ==
  /\ Ready(s)
  /\ View(s).g = Open
  /\ began[s] < clock
  /\ LET e == Entry(s, "take", Nobody) IN
       Save(s, [View(s) EXCEPT !.g = <<"in_work", s, clock>>, !.h = Plus(@, e)],
            {e}, {}, FALSE)
  /\ began' = [began EXCEPT ![s] = clock]

Release(s) ==
  /\ Ready(s)
  /\ Held(View(s).g) /\ ~Blocked(s)
  /\ LET e == Entry(s, "release", Nobody) IN
       Save(s, [View(s) EXCEPT !.g = Open, !.h = Plus(@, e)], {e}, {}, FALSE)
  /\ UNCHANGED began

Note(s) ==
  /\ Ready(s)
  /\ ~Blocked(s)
  /\ LET e == Entry(s, "note", Nobody) IN
       Save(s, [View(s) EXCEPT !.h = Plus(@, e)], {e}, {}, FALSE)
  /\ UNCHANGED began

TakeOver(s) ==
  /\ Ready(s)
  /\ Blocked(s)
  /\ began[s] < clock
  /\ LET e == Entry(s, "take-over", View(s).g[2]) IN
       Save(s, [View(s) EXCEPT !.g = <<"in_work", s, clock>>, !.h = Plus(@, e)],
            {e}, {}, TRUE)
  /\ began' = [began EXCEPT ![s] = clock]

Add(s) ==
  /\ Ready(s)
  /\ Cardinality({i \in View(s).ids : i[2] = s}) < MaxAdds
  /\ LET i == <<1 + Max({j[1] : j \in View(s).ids}), s>> IN
       Save(s, [View(s) EXCEPT !.ids = @ \cup {i}], {}, {i}, FALSE)
  /\ UNCHANGED began

\* ---- merges: root r takes any commit c of the other root it lacks ----
CanMerge(r) == merges[r] < MaxMerges /\ steps < MaxSteps
Missing(r) == (UNION {Anc(head[q]) : q \in Roots \ {r}}) \ Anc(head[r])
Kind(r, c) ==
  LET S == Bases(head[r], c)
      b == Base(S)
  IN IF S = {head[r]} THEN "forward"
     ELSE IF Refused(b, Tip(r), At(c).rec)
          THEN (IF b.g = Mark THEN "refused by the mark" ELSE "refused")
     ELSE IF Cardinality(S) = 1 THEN "one base"
     ELSE IF Nested(S) THEN "nested" ELSE "two bases"
Counted(r) ==
  /\ merges' = [merges EXCEPT ![r] = @ + 1]
  /\ steps' = steps + 1
  /\ UNCHANGED <<clock, snap, pc, began, writes>>
Join(r, c) ==
  LET b == Base(Bases(head[r], c))
      o == Tip(r)
      t == At(c).rec
      n == Merged(b, o, t)
  IN /\ AddCommit(r, n, Anc(head[r]) \cup Anc(c), {}, {}, {})
     /\ broken' = broken \cup MergeBreaks(b.g, o.g, t.g, n.g)
     /\ Counted(r)

MergeForward(r) ==    \* git's fast-forward: no driver runs
  /\ CanMerge(r)
  /\ \E c \in Missing(r) :
       /\ Kind(r, c) = "forward"
       /\ head' = [head EXCEPT ![r] = c]
       /\ Counted(r)
       /\ UNCHANGED <<commit, past, broken>>
MergeOneBase(r) ==
  /\ CanMerge(r)
  /\ \E c \in Missing(r) : Kind(r, c) = "one base" /\ Join(r, c)
MergeTwoBases(r) ==
  /\ CanMerge(r)
  /\ \E c \in Missing(r) : Kind(r, c) = "two bases" /\ Join(r, c)
MergeNested(r) ==
  /\ CanMerge(r)
  /\ \E c \in Missing(r) : Kind(r, c) = "nested" /\ Join(r, c)
MergeRefused(r) ==
  /\ CanMerge(r)
  /\ \E c \in Missing(r) : Kind(r, c) = "refused"
  /\ UNCHANGED vars
MergeRefusedMark(r) ==
  /\ CanMerge(r)
  /\ \E c \in Missing(r) : Kind(r, c) = "refused by the mark"
  /\ UNCHANGED vars

Next ==
  \/ Tick
  \/ \E s \in Sessions : ReadUnlocked(s)
  \/ \E s \in Sessions : Take(s)
  \/ \E s \in Sessions : Release(s)
  \/ \E s \in Sessions : Note(s)
  \/ \E s \in Sessions : TakeOver(s)
  \/ \E s \in Sessions : Add(s)
  \/ \E r \in Roots : MergeForward(r)
  \/ \E r \in Roots : MergeOneBase(r)
  \/ \E r \in Roots : MergeTwoBases(r)
  \/ \E r \in Roots : MergeNested(r)
  \/ \E r \in Roots : MergeRefused(r)
  \/ \E r \in Roots : MergeRefusedMark(r)

Spec == Init /\ [][Next]_vars

Seen(r) == UNION {{[c |-> c, e |-> e] : e \in PastAt(c).entries} : c \in Anc(head[r])}
Ended(r) == UNION {PastAt(c).ended : c \in Anc(head[r])}
\* P2: every end of a hold and every merge kept the hold rule.
HoldRule == broken = {}
\* P2: no root's record is held by a hold that root has seen ended.
NoReturnedHold ==
  \A r \in Roots : LET g == Tip(r).g IN Held(g) => <<g[2], g[3]>> \notin Ended(r)
\* P3, P4: an entry stands as many times as calls the root has seen wrote it.
EntryKept ==
  \A r \in Roots : LET W == Seen(r) IN
    \A x \in W : Cardinality({y \in W : y.e = x.e}) <= Count(Tip(r).h, x.e)
\* P3, P4: a record a call added stays in every root that has seen the call.
RecordKept ==
  \A r \in Roots : \A c \in Anc(head[r]) : PastAt(c).ids \subseteq Tip(r).ids
====
```

File `forge/models/writers/MCWorklist.tla`:

```tla
---- MODULE MCWorklist ----
(* Apart: a session in each root (the merge runs). Together: both sessions in
   one root (the lock runs). *)
EXTENDS Worklist
CONSTANTS s1, s2, r1, r2
Apart == [s \in Sessions |-> IF s = s1 THEN r1 ELSE r2]
Together == [s \in Sessions |-> r1]
====
```

With two roots a merge has one or two bases, never three (a root's own commits form a chain, so at most one newest
common ancestor per root). Named simplifications: one hold per session per second (`began`); `repeats` follows the same
`merge_appended`; `Add` writes no entry of this record; an inner merge judges only the state group (its other problems
are unreachable while `EntryKept` and `RecordKept` hold); git's order of two bases is any fixed order (E4b breaks under
either); a refused write is a step that is not enabled.

Not reached at these bounds (review t-11124NVY, F3): a merge over a marked base whose sides agree (it needs four writes per
session); node C's test T1 and steps 9 to 14 of the trace `nomark` drive it on the real tools. A retake by the same session
after a release is not reached with two writes; the critic's run with MaxWrites 3, MaxSteps 8, MaxAdds 0 reached it and was
green (287,686 states, 30 s). That a note on another session's record is refused is a guard no invariant states;
`test_take_and_take_over` drives the hold's refusals.

## 4. The runs

`journal-main.cfg` (the form of every Journal configuration, `INVARIANTS` last):

```
SPECIFICATION Spec
SYMMETRY PathSym
CONSTANTS
  Roots = {"r1", "r2"}
  Procs = {"a1", "a2", "b1", "c1"}
  SessOf <- MCSessOf
  RootOf <- MCRootOf
  Rank <- MCRank
  Paths = {p1, p2}
  Tagged = TRUE
  Locked = TRUE
  Waits = TRUE
  MaxClock = 3
  MaxLines = 3
INVARIANTS
  UniqueIds
  GuardAtWrite
  ReadIsWriteOrder
  LineKept
```

`worklist-main.cfg` (the form of every Worklist configuration):

```
SPECIFICATION Spec
CONSTANTS
  s1 = s1
  s2 = s2
  r1 = r1
  r2 = r2
  Origin = Origin
  Nobody = Nobody
  Sessions = {s1, s2}
  Roots = {r1, r2}
  RootOf <- Apart
  Locked = TRUE
  Marks = TRUE
  EntrySession = TRUE
  OursWins = FALSE
  MaxClock = 2
  MaxWrites = 2
  MaxMerges = 3
  MaxSteps = 7
  MaxAdds = 1
INVARIANTS
  HoldRule
  NoReturnedHold
  EntryKept
  RecordKept
```

The other twelve, by what differs from the main file of their module. A control lists ONE invariant, the one TLC must
name. No Worklist file has a `SYMMETRY` line: a swap of the two sessions with their roots was tried and TLC reduced nothing. Bounds: MaxClock/MaxWrites/MaxMerges/MaxSteps/MaxAdds.
`says` goes into `runs.json`.

| run | differs | invariant | shortest break | `says` |
|---|---|---|---|---|
| `notag` | `Tagged = FALSE` | `UniqueIds` | A and C each issue number 1 | with no tag two clones issue one id |
| `ids-nolock` | `Locked = FALSE` | `UniqueIds` | a1 and a2 read, both write | with no lock two calls of one session issue one id |
| `life-nolock` | `Locked = FALSE` | `GuardAtWrite` | a1 and b1 read, both prepare one path | with no lock two prepares take one path |
| `nowait` | `Waits = FALSE` | `ReadIsWriteOrder` | B prepares, A rejects it in the same second | with no wait lines of one second are read in file order |
| `journal-life` (main) | `Roots = {"r1"}`, `Procs = {"a1", "b1"}`, `MaxLines = 4` | all four | none | two sessions in one root, a task's life over four lines |
| `worklist-lock` (main) | `Together`, 2/3/0/5/1 | all four | none | two sessions in one root, the lock on |
| `hold-nolock` | `Locked = FALSE`, `Together`, 2/2/0/4/1 | `HoldRule` | both read, both take | with no lock the second take overwrites the first |
| `entry-nolock` | the same as `hold-nolock` | `EntryKept` | both read, both note | with no lock a write drops another's entry |
| `add-nolock` | the same as `hold-nolock` | `RecordKept` | both read, both add | with no lock a write drops another's record |
| `ours` | `OursWins = TRUE`, 1/2/2/7/0 | `HoldRule` | both take, one merges | a merge where ours wins drops the other side's hold |
| `nomark` | `Marks = FALSE`, 1/2/2/7/0 | `NoReturnedHold` | E4b: each takes and releases, merges the other's take commit, then the final merge: 7 steps | an inner merge that picks a base brings a released hold back |
| `nosession` | `EntrySession = FALSE`, 1/2/2/7/0 | `EntryKept` | both note in one second, one merges | equal entries with no session merge into one |

`runs.json`: the key `jar` stays byte for byte; `runs` holds `journal-main`, `journal-life`, the four Journal controls, `worklist-main`,
then the rest in the table's order. `module` is `MCJournal` or `MCWorklist`. A control:
`{"run": "notag", "module": "MCJournal", "config": "notag.cfg", "kind": "control", "expect": 12, "invariant": "UniqueIds", "says": "..."}`.
A main run has `"kind": "main", "expect": 0` and `fires` in place of `invariant`:

- `journal-main`: Tick, Prepare, PrepareAgain, Dispatch, Reject, Accept, Merge; says "every protection on: ids, guard, reading order";
- `worklist-main`: Tick, Take, Release, Note, TakeOver, Add, MergeForward, MergeOneBase, MergeTwoBases, MergeNested,
  MergeRefused, MergeRefusedMark; says "every protection on: holds, entries and records survive every merge";
- `journal-life`: Tick, Prepare, PrepareAgain, Dispatch, Reject, Accept;
- `worklist-lock`: Tick, Take, Release, Note, TakeOver, Add.

Why `worklist-main` reaches what it must with 2 writes, 3 merges per root and 7 steps:

- a take-over: s1 takes, r2 merges (forward), s2 takes over; a refused merge: both take, one merges;
- two bases, and the refusal by the mark: E4b, 6 steps and the refused final merge;
- a nested inner merge: each side notes; r1 merges r2's note, r2 merges r1's note; r1 merges r2's head (bases: the two
  notes); r2 merges r1's head as it was before that (the same bases); r1 merges r2's head, whose two bases have two
  bases themselves: 7 steps, 3 merges in r1.

Measured on this text (TLC 2.19, cloud session, 2 workers; carrier: `experiments/r3/out.txt` of the measurement folder):

| run | distinct states | seconds |
|---|---|---|
| `journal-main` (MaxClock 3, MaxLines 3) | 36,271 | 10 |
| `journal-life` | 34,323 | 7 |
| `worklist-main` | 58,504 | 9 |
| `worklist-lock` | 13,322 | 1 |
| each control | 16 to 720, a counterexample of 3 to 8 states | under 2 |

Why two main runs of `Journal`: with the draft's bounds (two roots, MaxClock 3, MaxLines 4) TLC had 715,507 distinct states
and 312,056 queued after 120 s; at MaxClock 2 it ends with 191,458 in 48 s. Three lines over three seconds in two roots
keep the chain of two waits and the merge; four lines in one root keep prepare, reject, prepare again and another task's
prepare. Every action of both `fires` lists fired; `MergeRefused` shows `0:3618` (no new state, 3,618 steps), so the
runner's count of steps made, not of distinct states, is the right one.

Budget: the whole command at most 60 s in the cloud session (the job's cap is 120 s). A main run over 25 s: stop and hand
the number back; a bound that no longer reaches a nested merge is a failure of the node, not a shrink.

Rules of the text TLC reads:

- An action's body is a conjunction list of two or more conjuncts, with an `\E` over a state-dependent set INSIDE it, so
  TLC prints it by name (the spike's `Write(s)` under `\E s` was printed: seams S3); each disjunct of `Next` has its own line.
- No sentinel of another type: `Nobody`, `Origin` are model values, second `0` is no hold; no number meets a string.
- `SYMMETRY` needs model values. If TLC refuses a symmetry, remove the line and report the states without it.
- A main run that ends with exit 12 is a suspected defect of the protocol: hand the counterexample back whole. Never
  weaken an invariant or add a guard to make it green.

## 5. The runner `forge/tools/tlc.py`

`sha256`, `ROOT`, `MODELS`, the download and the temporary folder stay. The judging part, as text:

```python
TAIL, SHOW, CAP_S = 30, 300, 600  # lines shown with no error, lines of a counterexample, seconds of one run
NEED = {"main": (0, "fires"), "control": (12, "invariant")}  # kind -> its expected exit and the key it must carry
BROKEN = re.compile(r"^Error: Invariant (\w+) is violated", re.M)
FIRED = re.compile(r"^<(\w+) line \d+.*>: \d+:(\d+)\s*$", re.M)  # <Name line ...>: distinct:generated
STATES = re.compile(r"^([\d,]+) states generated, ([\d,]+) distinct states found, ([\d,]+) states left on queue", re.M)  # the last match counts


class CannotJudge(Exception):
    pass


def problems(run, code, out):
    """What is wrong with one finished run, [] when it ended as its row says."""
    bad = [] if code == run["expect"] else ["exit %d, expected %d" % (code, run["expect"])]
    want, got = {run["invariant"]} if run["kind"] == "control" else set(), set(BROKEN.findall(out))
    if got != want:
        bad.append("TLC names %s, expected %s" % (", ".join(sorted(got)) or "none", ", ".join(want) or "none"))
    left = (STATES.findall(out) or [("", "", "an unknown number of")])[-1][2]
    if run["kind"] == "main" and left != "0":  # TLC ends 0 when stopped early too (review t-11137NVY F1)
        bad.append("not searched to the end: %s states left on queue" % left)
    fired = {name for name, made in FIRED.findall(out) if int(made)}
    idle = [a for a in run.get("fires", ()) if a not in fired]
    return bad + (["never fired: %s" % ", ".join(idle)] if idle else [])


def evidence(out):
    """The counterexample (TLC's first error to its coverage), or the last lines when TLC printed no error."""
    lines = out.splitlines()
    at = next((i for i, x in enumerate(lines) if x.startswith("Error:")), None)
    if at is None:
        return lines[-TAIL:]
    end = next((i for i in range(at, len(lines)) if lines[i].startswith("The coverage statistics")), len(lines))
    return lines[at:end][:SHOW]
```

- `run_one`: the command gains `-deadlock` (it turns TLC's deadlock check OFF: a run that used up its bounds has no next
  step) and `-coverage 1`; `-metadir` ends in the run's name; `timeout=CAP_S`; an `OSError` or `TimeoutExpired` becomes
  `CannotJudge("<run>: <exception's name>")`. It prints one line, flushed: `ok` or `RED`, the run, its distinct states
  (`unknown` when not found: red for a main run by `problems`, never for a control), seconds, then the problems or `says`; when red also `evidence(out)`.
- `load(models)` returns the parsed list. `CannotJudge` naming `runs.json` when it is unreadable or no JSON, a key of `jar`
  is missing, `runs` is empty, or a row has a `kind` outside `NEED`, another `expect` than its kind's, or an empty `run`,
  `module`, `config`, `says` or its kind's key.
- `jar_path`: `OSError`, `ValueError`, `http.client.HTTPException` of the download or the read become
  `CannotJudge("no jar: ...")`; the hash mismatch is `CannotJudge` too. The path is made absolute (TLC runs in the model's folder).
- `--run NAME` runs one row; an unknown name is `CannotJudge("no run <NAME> in runs.json")`. No java: `CannotJudge("no java on
  PATH (TLC runs on CI)")`.
- `main` catches `CannotJudge` alone, prints `tlc: cannot judge: <text, whitespace folded to one line>` and returns 2.
- The docstring states: the two kinds and what each must show, `--run`, the pinned jar, the exits 0, 1, 2.

Direction of error: every doubt is red or exit 2, never green: a main run is green only with TLC's closing line and
`0 states left on queue` in it (a search stopped early, or an output cut, ends 0 too); a coverage line whose form changed reads as "never fired".
Today a wrong hash exits 1, a failed download is a traceback, and with `-coverage` the last 30 lines would hide the error.

## 6. The test `forge/tests/test_tlc.py`

No java starts. `test_run_verdict` is the one table: it calls the pure `tlc.problems(run, code, out)`, listed under
"Layer-3 functions" of forge/TESTING.md by the Lead (review t-11137NVY F3); the outputs have the forms TLC printed at the
spike (seams S3). The two tests through `tlc.main` are plain, no table: `tlc.shutil.which` and `tlc.subprocess.run` are
monkeypatched and a helper writes a one-row `runs.json` with the SHA-256 of a fake jar into `tmp_path`.
Written top-down until the test lines reach the branch's code lines; a row that does not fit is reported.

test: `test_run_verdict`, one table over `tlc.problems`; expected from: section 5. The main row fires `Go`, `Stop`; the
control is for `Inv`. `DONE` = `9 states generated, 3 distinct states found, 0 states left on queue.`; the column "holds"
is a problem's text, `none` an empty list.

| # | row; TLC's exit and output | holds |
|---|---|---|
| 1 | control; 12, `Error: Invariant Other is violated.` | `TLC names Other, expected Inv` |
| 2 | main; 0, `Go` at `3:9`, `Stop` at `0:0`, `DONE` | `never fired: Stop` |
| 3 | main; 0, `Go` at `3:9`, no line for `Stop`, `DONE` | `never fired: Stop` |
| 4 | control; 0, no error | `exit 0, expected 12` |
| 5 | main; 0, both fired, `9 states generated, 3 distinct states found, 7 states left on queue.` | `not searched to the end: 7 states left on queue` |
| 6 | main; 0, both fired, no closing line (an output cut) | `not searched to the end: an unknown number of states left on queue` |
| 7 | main; 0, `Go` at `3:9`, `Stop` at `0:4` (a refused merge finds no new state), `DONE` | none |
| 8 | control; 12, `Inv` violated, no closing line | none |

test: `test_red_run_shows_the_counterexample`, plain, through `tlc.main`: a main row; TLC ends 12 with `Inv` violated, a
`State 2:` line, `The coverage statistics at` and 40 coverage lines -> exit 1, the output holds `RED` and `State 2:` and
not `The coverage statistics`. expected from: section 5, `evidence`.

test: `test_a_doubt_is_exit_2_and_one_line`, plain, through `tlc.main`, three calls, each exit 2 with exactly one printed
line that starts `tlc: cannot judge:`; expected from: the brief's edge "no java, a failed download or a wrong hash -> exit 2
and one plain line". The jar's bytes differ from the pin -> the line holds `sha256`; `which` returns None -> `no java`; a
control row with no `invariant` -> `runs.json`. The other refusals (a failed download, `--jar` naming no file, an unknown
`--run`, a run over its cap) have no row: a row per branch of an I/O function is refused by forge/TESTING.md item 2;
reviews t-11137NVY and t-11139NVY drove them by hand (their Trails).

test: `test_run_list_joins_its_files`, a data joint over `tlc.load(tlc.MODELS)`; expected from: seams S2:

- the `config` values are exactly the folder's `*.cfg` files, each `<run>.cfg`;
- the words after `INVARIANTS` in a control's file are `[invariant]`; in EVERY main run's file they are all four of its
  module, in the module's order (`LineKept` and `RecordKept` have no control that would miss them: review t-11137NVY F2);
- in `<module less its leading MC>.tla` every listed invariant and every name of `fires` is defined;
- for EVERY main run, `fires` equals the actions named in the `Next ==` block less `ReadUnlocked` for `journal-main` and
  `worklist-main`, less `ReadUnlocked` and every `Merge...` action for `journal-life` and `worklist-lock` (one root or
  `MaxMerges` 0: they merge nothing).

Size, `estimate`: `tlc.py` about 150 lines, some 90 new or changed; the test about 75, under 1 s.

## 7. Edges

| edge | answer |
|---|---|
| an action of the plan with no definition | Journal: Prepare, PrepareAgain, Dispatch, Reject, Accept, the stamp (`Stamp`), Merge. Worklist: Take, Release, Note, TakeOver, Add, the merges by kind, the inner merge (`Inner`, `Base`) |
| an invariant about the past with no history variable | `UniqueIds`: `issued`; `ReadIsWriteOrder`, `LineKept`: `wrote`; `GuardAtWrite`, `HoldRule`: `broken`; the other three: `past`. No guard reads them |
| a control breaks another invariant first | each lists one invariant; the joint test holds it |
| two bases, nested, refused, take-over not reached | `fires` names each; section 4 gives the paths and bounds |
| the state count is unknown | section 4: measured counts and the stop rule |
| an integer against a string | section 4, rules of the text |
| no java, a failed download, a wrong hash | exit 2, one line: `test_a_doubt_is_exit_2_and_one_line` (the download by hand) |
| a search stopped early, an output cut | red: rows 5 and 6 of `test_run_verdict` |
| no coverage line for a named action | red: row 3 of `test_run_verdict` |

otherwise:

| choice | a case it does not name |
|---|---|
| `kind` of a run | exit 2, malformed list |
| TLC's exit | any other number is red, with TLC's text printed |
| an event other than prepare and dispatch | the model writes only accept and reject beside them; both close |
| the kind of a merge | `two bases`, the last branch; three cannot occur with two roots |
| `Mark` as a side of an inner merge; as the final base | the mark again; refused unless both sides agree |

## 8. DoD and the builder's order

1. The four modules, the two main `.cfg` files and `runs.json`, then the runner. Run `python -B forge/tools/tlc.py --run journal-main`, then
   `--run worklist-main`, with `FORGE_TLA_JAR=/tmp/claude-0/s/850279165629/scratchpad/tla-dl/tla2tools-v1.7.4.jar`. Read TLC's
   coverage once in full: each action by its own name, and `MergeRefused` with a second number above 0 though it finds no new
   state (measured: `0:3618`).
2. The controls, the test, the deletions.
3. Done when the whole command exits 0 with 14 `ok` lines inside the budget, and these are green:
   `python -m pytest forge/tests/test_tlc.py -q`, `python -B forge/tools/size_ratchet.py`, `python -B forge/tools/refs.py check`
   (`# card: L-677NVY` in the first lines of both `.py` files).
4. The hand-back carries per run: distinct states, seconds, bounds; per control the counterexample's length against
   "shortest break"; every change of sections 2 and 3 but syntax. Node B copies the numbers and the action names.

## 9. Readers

Search: Grep `IdIssue|MCIdIssue|models/writers|FORGE_TLA_JAR|tools/tlc\.py|tla2tools|NoCollision|OneNumberPerRoot` over the
repository less `logs`, `measure/runs`, `forge/specs`: outside the files this node rewrites or deletes it hits only
`forge/mechanisms.json` (2 lines) and `forge/ci-jobs.json` (1). Grep `\btlc\b`: 5 files.

| reader | answer |
|---|---|
| `forge/ci-jobs.json`, row `tlc` | unchanged: the command has no new argument |
| `forge/mechanisms.json`, the rows of the job and of `tlc.py` | changes in node B: the line count, the controls, the cost |
| `forge/tests/test_ratchets.py::test_ci_real_list_local_false_set` | unchanged: it reads the job's id |
| `forge/worklist.yaml`, the README of the measurement | records of the spike, unchanged; the deleted files stay in git history |
| nodes B and C | B reads `runs.json`, the `.cfg` files and the names of sections 2, 3; C reads nothing of A |

Blind spots: transitive: `ci.py` runs the command by its row; a built path: `tlc.py` joins `forge/models/writers` from parts; a
pinned value: the job's id, unchanged; a short stem: `tlc`, searched as a word; prose out of scope: `forge/specs`; a stale
base: not judged, no shell.

## 10. Forks

- **F1, ruled** (seams S4): the main run `worklist-lock` stands, the green twin of the three lock controls, whose two
  sessions share a root. A module may have several main runs; each lists all of its module's invariants.

## 11. Small choices closed

- No `lock` variable: an action under the lock is one step, so no state could show the lock taken.
- An issue event is named by its line (session, place in its file), not its process: one line is one call.
- A fast-forward is an action of its own: git runs no driver there. `MergeNested` and `MergeRefusedMark` have their own
  names so that `fires` proves both were reached.
- `MaxSteps` caps writes and merges together: E4b takes 4 and 3, the nested merge 2 and 5. So two writes per session, not the
  plan's upper three.
- A merge control's bounds are never larger than the main run's, so its break lies in a world the main run covers.

## 12. Trail

Read whole: the plan; the seams; review t-11120NVY; the README of the measurement; `tlc.py`; `runs.json`; the spike's two modules
and `tagged.cfg`; `experiments/r2/model.py`, `inner_patch.py`; `forge/TESTING.md`. In part: `journal.py` (load, states, tag_of,
next_id, issue, vet_launch, judge, write); `dispatch.py` (collect, clash_of, READER_ROOTS); `worklist.py` (in_work_fields to
set_checks, MERGE_RULES to merge_losses); `test_ratchets.py` (the `tlc` test); `critic.md` (the readers line).
Not read: review t-11119NVY and the scout's code map; the plan's section 8 and the code were used instead.
Facts added by reading: `collect` drops a task's path at any close, so `Task` carries `holds` beside the state;
`merge_appended` gives the larger count per entry when both sides contain the base, so `Joined` is a maximum; today's inner
driver exits 1 on a conflict and git keeps the first base's WHOLE file, so `Inner` with `Marks = FALSE` returns the whole record.
Not measured (no shell): state counts, times, TLC's reading of the modules, the coverage of a step that changes nothing.
