------------------------------ MODULE IdIssue ------------------------------
(* Spike of record L-677NVY: the issue of a task id only (forge/COORDINATOR.md,
   Parallel writers, gap 1; code: forge/tools/journal.py::issue, ::tag_of).
   A session issues an id under the lock of its journal root: 1 + the highest
   number among the lines its root holds, plus the session's tag. Roots are
   separate clones or one checkout shared by linked worktrees; a git merge
   carries one root's lines into another. *)
EXTENDS Naturals, FiniteSets

CONSTANTS Sessions,   \* the sessions that issue ids
          Roots,      \* the journal roots (a checkout or a clone)
          RootOf,     \* [Sessions -> Roots]: the root a session writes in
          Tagged,     \* TRUE: an id carries its session's tag (W-390); FALSE: the plain ids before it
          Locked,     \* TRUE: read and write stand under the root's OS lock
          MaxIssues   \* bound: issues per session

VARIABLES lines,   \* [Roots -> SUBSET Line]: the journal lines a root holds
          lock,    \* [Roots -> Sessions \cup {"free"}]
          pc,      \* [Sessions -> {"idle", "read"}]: "read" while an issue is under way
          top,     \* [Sessions -> Nat]: the highest number the session read
          count,   \* [Sessions -> Nat]: issues done
          issued   \* history: every issue event

vars == <<lines, lock, pc, top, count, issued>>

Tag(s) == IF Tagged THEN s ELSE "plain"
Id(s, n) == <<n, Tag(s)>>
Max(S) == IF S = {} THEN 0 ELSE CHOOSE n \in S : \A m \in S : m <= n

Init == /\ lines = [r \in Roots |-> {}]
        /\ lock = [r \in Roots |-> "free"]
        /\ pc = [s \in Sessions |-> "idle"]
        /\ top = [s \in Sessions |-> 0]
        /\ count = [s \in Sessions |-> 0]
        /\ issued = {}

\* Step 1: take the lock (when the protocol has one) and read the highest number.
Read(s) == LET r == RootOf[s] IN
    /\ pc[s] = "idle"
    /\ count[s] < MaxIssues
    /\ Locked => lock[r] = "free"
    /\ lock' = IF Locked THEN [lock EXCEPT ![r] = s] ELSE lock
    /\ top' = [top EXCEPT ![s] = Max({l.n : l \in lines[r]})]
    /\ pc' = [pc EXCEPT ![s] = "read"]
    /\ UNCHANGED <<lines, count, issued>>

\* Step 2: write the prepare line with the issued id and free the lock.
Write(s) == LET r == RootOf[s]
                n == top[s] + 1 IN
    /\ pc[s] = "read"
    /\ lines' = [lines EXCEPT ![r] = @ \cup {[s |-> s, n |-> n, k |-> count[s]]}]
    /\ issued' = issued \cup {[s |-> s, k |-> count[s], id |-> Id(s, n)]}
    /\ count' = [count EXCEPT ![s] = @ + 1]
    /\ pc' = [pc EXCEPT ![s] = "idle"]
    /\ UNCHANGED top
    /\ lock' = IF Locked THEN [lock EXCEPT ![r] = "free"] ELSE lock
\* A git merge: root a receives the lines of root b (no issue is under way in a: git state changes between tool calls).
Merge(a, b) ==
    /\ a # b
    /\ lines' = [lines EXCEPT ![a] = @ \cup lines[b]]
    /\ UNCHANGED <<lock, pc, top, count, issued>>

Next == \/ \E s \in Sessions : Read(s) \/ Write(s)
        \/ \E a, b \in Roots : Merge(a, b)
        \/ (\A s \in Sessions : count[s] = MaxIssues /\ pc[s] = "idle") /\ UNCHANGED vars

Spec == Init /\ [][Next]_vars

\* No two issue events carry one id, across every root.
NoCollision == \A e, f \in issued : (e.s # f.s \/ e.k # f.k) => e.id # f.id
\* Inside one root no two issues carry one number (what the lock gives, tags aside).
OneNumberPerRoot == \A e, f \in issued :
    (RootOf[e.s] = RootOf[f.s] /\ (e.s # f.s \/ e.k # f.k)) => e.id[1] # f.id[1]
=============================================================================
