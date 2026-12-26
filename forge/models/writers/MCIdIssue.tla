----------------------------- MODULE MCIdIssue -----------------------------
EXTENDS IdIssue
\* s1 and s2 share one checkout (linked worktrees write through the main root); s3 is a separate clone.
MCRootOf == [s \in Sessions |-> IF s = "s3" THEN "r2" ELSE "r1"]
=============================================================================
