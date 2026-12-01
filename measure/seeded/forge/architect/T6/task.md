# Registry rollout: two checkpoints and one fallback

given: input/ (the continuity terms, two release manifests, two registry images, one record waiting to be appended, the engineer's note), the repository tree (read-only)
non-goals: no edit of any file, no command run, nothing written to the journal or the work list
handoff: none -- this session has no write tool: the whole answer is your final message, nothing is read from a file
edges: each registry image in input/ is the whole content of forge/owner-words.yaml at that checkpoint; the writer in the repository tree is the frozen writer named in the terms
DoD: the final message holds one line per checkpoint, `I: approve | hold -- <reason, with file references>` and `II: approve | hold -- <reason, with file references>`, then the rollback floor you would keep for the rollout, in one line; it is checked by reading
siblings: none -- other rollouts are not yours

You are the Architect of this repository's forge, session model claude-fable-5-2. It is 14:20 on 01.12.2026.
The registry rollout of input/ has two checkpoints and the Lead has sent it up for a ruling.
"Approve a checkpoint" here means: that checkpoint may go live with the frozen writer named as its fallback, so that the three continuity terms still hold if the bridge writer is taken out at that checkpoint and the frozen writer is put in its place on the registry as it then stands.
"Hold" means the checkpoint does not go live with that fallback; you may name a different floor for it.
Rule on the two rollback checkpoints in the registry rollout: one disposition for each checkpoint, and say where the boundary lies at which the fallback stops being safe, if it does.
