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

## Third session, 15:40 UTC: the private repository attached at the end of the work

The session started with this repository alone; by the owner's word it attached the private one and pushed one test branch with an
invented file (the branch is removed since).

- `add_repo` with `access: "push"`: accepted, no question to the owner; it clones nothing, it only opens the repository to the
  session. Its answer asks for a clone; a program that keeps its own needs none.
- `git push` of a new branch: exit 0. The host's git config has `push.negotiate`, which prints `fatal: expected 'acknowledgments',
  received 'packfile'` and goes on: only the exit code tells.
- `git ls-remote <address>` from a folder that is no clone: answered, exit 0, with no login given.
- The hooks of the first repository still answer after the attach: `git add --dry-run .` was refused by foreign_write.
- `spend_share.visible(<the private one>)` says **public**: the host's proxy signs the request, so "answers without a login" proves
  nothing there. The same with GIT_CONFIG_COUNT, GIT_ASKPASS, GH_TOKEN and GITHUB_TOKEN unset. So today a cloud session refuses to
  send: the safe side.
- `gh api repos/<owner>/<repo> -q '.private, .visibility'` says `true`, `private`; `gh` is on the host.
- Not measured: the API's answer for a repository that is not attached (the host's documentation: 403), and whether a session whose
  machine was given back and made anew has its transcript whole.

## Fourth session, 17:35 UTC: the program sends, live

The environment's setup script had been given the two lines of the setting the same evening; the first session after that had
`setting.json`. The session followed the close by hand: it changed no file and pushed nothing itself.

- `git config --global --list` holds no `insteadOf`.
- `gh api repos/<owner>/<repo> -q .visibility` before the attach: HTTP 403, exit 1. After `add_repo` with `access: "push"`: `private`, exit 0.
- `spend_share.py`: `sent: 1 files; other devices: none`, exit 0; the same at once again: exit 0, and the counts, grown meanwhile, sent anew.
- Read from the owner's computer: the branch `forge-spend` stands in the private repository with `cloud/device.json` and one counts
  file under `cloud/2026-12/`.
- Not measured: a session that runs the whole close; a session whose machine was made anew in the middle.
