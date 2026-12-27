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
