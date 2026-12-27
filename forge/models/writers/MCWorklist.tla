---- MODULE MCWorklist ----
(* Apart: a session in each root (the merge runs). Together: both sessions in
   one root (the lock runs). *)
EXTENDS Worklist
CONSTANTS s1, s2, r1, r2
Apart == [s \in Sessions |-> IF s = s1 THEN r1 ELSE r2]
Together == [s \in Sessions |-> r1]
====
