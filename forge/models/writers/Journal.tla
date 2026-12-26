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
