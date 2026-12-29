other-vendor review | model: gpt-6.2-sol | reviewed: 772849808e10581c935a7c3a3b51df878c005784 | sessions: 2 | parts not read: none
spec: forge/specs/20261229-models-one-file-draft.md

## Part models and update

part 1: unfit

1. **The update plan prints credential-shaped model values.** In `forge/tools/install.py::note_default`, put a committed `sk-…` value in the project’s Scout model and update to a release whose default differs from both that value and the delivered default. The plan prints the project’s value verbatim after `yours stays`. For a Codex file retained whole, `difference` can also print the value in the diff. Both paths should redact it before rendering the plan, even when the update preserves the file.

2. **An invalid field name can leak a key through the model commands.** In `forge/tools/models.py::parse`, add an extra field named `field=sk-…` to an otherwise sound `models.json`. `project._row` includes the field name in the refusal. The redactor splits the message on whitespace and colons, leaving `field=` attached to the key-shaped part. The key pattern misses it and `main` prints the refusal verbatim. Unknown and duplicate field names should be reported without echoing credential-shaped text.

3. **Apply can overwrite a project file beside the model file and weaken its permissions.** In `forge/tools/models.py::_write`, put user text in `.claude/settings.json.forge-new` and change the Lead model. `open(..., "wb")` truncates that text, then `os.replace` consumes the sidecar. On Linux, replacing a `0600` settings file with a freshly created sidecar under umask `022` also changes its mode to `0644`. Apply should preserve unrelated files and the permissions of the file it updates.

4. **Apply and check agree on text that YAML reads as a different type.** In `forge/tools/models.py::_head`, `swapped`, and `check`, set a Claude worker’s model to the JSON string `"null"` or `"123"`. Apply writes a bare YAML null or integer. The same hand-written reader reads it back as a string, so check reports green. The worker frontmatter should retain a string value under YAML parsing. Claude Code’s runtime response to these values was not checked.

5. **A model edit can still stop an update.** In `forge/tools/install.py::carried` and `judge_file`, start with the delivered line `model: sonnet # old`. Change only the project’s model to `opus`. Let the release change the line to `model: haiku # new`. The updater substitutes `sonnet` into the release line but still sends three different lines to the merge. The model-only project edit now conflicts with the release’s comment edit, contrary to *Update* in `forge/docs/install.md`. The merge should retain `opus` and take `# new`.

6. **A same-version rerun can announce the same default again.** In `forge/tools/install.py::stayed`, `kept_rows`, and `note_default`, take a legacy Codex file with no `by` entry and a locally edited model. If the incoming release changes its default, the first update retains the old row and creates no kept text for it. After committing that update, a rerun still compares the incoming default with the local model on both sides of the comparison. It prints the default notice again before `the same version, nothing changed`. The notice should describe an incoming change once.

7. **Migration silently turns rejected model values into unchecked roles.** In `forge/tools/install.py::models_rows` and `forge/tools/models.py::made`, migrate a project with no `models.json` and a host file whose model is an empty string. `model_in` returns a string, so the migration emits no null notice. `made` rejects the value and writes `null`, so `check` skips that role. The same discrepancy affects readable key-shaped model strings. Migration should name every affected role without printing its value. Standalone start should also surface this omission when `text_of` generates the file.

8. **The rule-cut exception can hide ordinary rule text.** In `forge/tools/rule_cuts.py::read`, take a configured rules page beginning with `---`, followed by `model: always ask before proceeding`, with no closing delimiter. `HEAD_MODEL` removes that line before comparison, so deleting the rule becomes invisible to the check. The exception should require a complete frontmatter block, consistent with `models.py::_head`.

Verification was by source trace. No commands were available to run pytest, a mutation probe, the release proof, or live checks on Windows and Linux.

Files opened: `input/models-and-update.diff`, `forge/specs/20261229-models-one-file-draft.md`, `forge/BOOT.md`, `forge/project/models.json`, `forge/docs/{checks,install,project,roles}.md`, `forge/tools/{forge_build,install,install_joins,models,page_merge,project,rule_cuts,spend,start_project}.py`.

### Marks of the Lead, part 1 (each read at its source)

1. real for the note, fixed: `install.py::note_default` masks a value that looks like a key. taste for the diff of a kept file: it shows the person the person's own file on the person's screen, and `secrets` refuses a key there before a commit.
2. real, fixed: an extra or repeated name of 16 characters or more is not printed (the shortest key the gateway takes has 16), and a service name has 15 at most.
3. real, fixed in `models.py::_write` (a temporary file of its own, the mode kept); its sibling `install.py::write_rows` keeps the mode now too.
4. real, fixed: a name that YAML reads as a number, a null or a truth value is written in quotes.
5. real, fixed: both sides of the join carry the project's model, so the release's other words of the line come in.
6. real, fixed: the default is told only while the release's version is another one than the project's.
7. real, fixed: the plan and the start name each place that stands as null, with no value.
8. taste: it needs a role page whose head is never closed; no host reads such a page as a role.

## Part gateway and pages

part 2: unfit

1. **A configured key can reach another service.** `forge/tools/chat_gateway.py`, `Handler.messages` → `convert_request` → `fetch_reply`. If a request routed to B contains A’s configured key in user text, a tool result, or tool arguments, the converted body carries it to B. The routing selects B’s bearer header but never checks the body for other configured keys. The gateway should refuse the request before contacting B.

2. **The heartbeat can echo a key to the client.** `forge/tools/chat_gateway.py`, `Handler.beat`. If a valid routed model suffix equals a configured key and the upstream takes longer than the heartbeat interval, the opening `message_start` sends the original model string through `frame` directly. Ordinary replies pass through `scrub`. The heartbeat must apply the same protection before its first write.

3. **Malformed configuration can print a pasted key.** `forge/tools/models.py`, `parse` → `project._row`, then `forge/tools/chat_gateway.py`, `asked_services` → `cmd_serve`. Paste a key accepted by the gateway’s character and length checks as an extra JSON property name. If it has no recognized prefix or 24-character alphanumeric run with a digit, the parser includes the full name in its diagnostic and `serve` prints it to stderr. Duplicate property diagnostics have the same exposure. Refusals should identify the location and fault without echoing untrusted property names.

4. **Two role paths can make `apply` alternate indefinitely.** `forge/docs/roles.md`, “Changing a model,” and `forge/tools/models.py`, `_planned`, `_write`, `apply`. If two role files resolve through symlinks to the same target and have different wanted models, both edits are planned from the original bytes. The last write wins, then each rerun changes the shared target to the other role’s model. `apply` should detect conflicting writes to the same target before writing either.

5. **The update can silently omit a model from a newly created table.** `forge/docs/install.md`, “What stays yours,” and `forge/tools/install.py`, `models_rows` → `forge/tools/models.py`, `_standing`. In a project without `models.json`, give an existing host file a readable model string rejected by the new ID validator, such as a string containing `$`. The installer’s note checks only whether `stands` can read it, while `made` writes `null`. The plan should explain which role could not be represented and that its host file retains the value.

6. **The multi-service instructions can refuse a service listed in the file.** `forge/api.md`, “A model for each role, from several services,” and `forge/tools/chat_gateway.py`, `asked_services`, `route`. Add service C to `services` without assigning it to any role, then select `c/model` explicitly. Startup drops C and the request gets 404. Explain that only services referenced by `api` are loaded. The same section’s sample assigns all six API roles, so following it on a project whose `claude.scout` is `null` makes `models.apply` refuse the file. Put the matching-null requirement beside the sample.

7. **Migration can stop before it lists deleted paths.** `forge/docs/move-from-old-kit.md`, “5. The forge.” On a project with no local `main`, the new `main...HEAD` command fails before the page’s later rename step. In a linked worktree, `.git` is a file, so the redirect fails even with `main` present. The search also excludes `forge/project/`, where the project’s own pages can contain the stale references it promises to find. Use the actual migration base, a worktree-safe output path, and include project-owned pages.

**Verification.** Static review only. The new routing test switches the client’s streaming flag while serving ordinary JSON upstream in both cases. It does not demonstrate a successful two-service upstream SSE relay or exercise heartbeat redaction. Tests, probes, Windows and Linux execution, provider behavior, and GitHub enforcement were not checked. The workspace was read-only, so the review is delivered here.

**Files opened:** `input/gateway-and-pages.diff`, `forge/specs/20261229-models-one-file-draft.md`, `forge/tools/{chat_gateway,models,project,install,refs}.py`, `forge/api.md`, `forge/docs/{install,move-from-old-kit,roles}.md`, `forge/{BOOT,COORDINATOR}.md`, `forge/project/{ROLES.md,project.json}`, `.claude/agents/critic.md`.

### Marks of the Lead, part 2 (each read at its source)

1. real in effect, fixed otherwise: a refusal would stop the whole session for good, so every known key in the outgoing text is replaced by `<key>`.
2. real, fixed: the heartbeat is scrubbed as the other replies are.
3. real, fixed with point 2 of part 1.
4. taste: one file cannot hold two models; `check` stays red and names both roles.
5. real, the same as point 7 of part 1.
6. real, fixed on the page: only the services that `api` names are served, and null goes into both tables.
7. false: the page says that it calls the main branch `main` and asks for the project's own name there, and it runs in the main checkout, where `.git` is a folder; `forge/project/` holds at that step only what the start has just written.
