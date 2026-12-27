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
