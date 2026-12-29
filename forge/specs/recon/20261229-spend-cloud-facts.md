# What a cloud session shows about the kept environment and about token counts, 29.12.2026

Two short sessions in the environment `Default`, whose setup script is the text of forge/CLOUD.md, First command; read-only,
nothing pushed. Read by the Lead from the sessions' own output. For L-726SKE (the kept environment) and section 8 of
forge/specs/20261229-spend-all-devices-draft.md (L-739ZSB).

## The kept environment

| | first session, 15:09 UTC | second session, 15:11 UTC |
|---|---|---|
| machine booted | 15:08:51 | 15:11:14 |
| `.forge-venv312/pyvenv.cfg` made | 15:09:20 | 15:09:20, the first one's |
| clone | complete | shallow, 686 commits; the start script fetched the rest |
| `cloud_start.sh` | ready, nothing installed, 0.7 s | ready, nothing installed, 5.0 s |

So the environment built by the setup script is kept for a later session, and the clone is made anew. Not measured: how long it
is kept (the host's documentation says about two days).

## Token counts (section 8, items 1 to 5)

1. The owner's private repository, not attached to the session: `git ls-remote` is refused, `could not read Username`, exit 128.
   Not measured: the same after `add_repo`.
2. A push there: not tried. The session took its rule on repositories as forbidding it.
3. Transcripts: `/root/.claude/projects/<folder>/<session>.jsonl`, one file, 0.6 MB; its name equals both `FORGE_SESSION` and
   `CLAUDE_CODE_SESSION_ID`; seven lines held token counts. `band.config_base()` finds the folder.
4. What can carry the setting: the setup script can write a home file that is kept, and an environment variable reaches the session
   (the host's documentation; not tried).
5. Whether a conversation moved to a computer keeps its session id: not measured.

The host's documentation, read the same day (code.claude.com/docs/en/cloud-environments.md, settings.md): a network secret is
never added to a request to GitHub, the host's own proxy signs those; API requests for a repository that is not attached get a 403,
a git push there is not described; a session that started with several repositories loads no hook of any of them, a session that
started with one and added none later reads that one's settings. So the road left to measure: the session starts with this
repository alone, adds the private one by `add_repo` at its close, and pushes the counts then.
