# Token counts of several computers

[The token spend page](spend.md) shows one computer until you name a repository that all of them share. Then each
computer sends its counts there, fetches those of the others, and the page adds them up. The other pages start at
[README.md](README.md).

Without this setting nothing leaves your computer.

## The command

```text
python -B forge/tools/spend_share.py
python -B forge/tools/spend_share.py --page
```

The first form counts this computer, sends and fetches. The second does the same and then writes the page, also when
the sending failed; `--memory <folder>` names the folder of the page, as for `spend.py`. Counts are sent when
this command runs: by your hand, by the button on [the board](board.md), and at the close of a session, where the agent runs it.

## What is sent

- For each conversation: days, token counts, the numbers of replies, of started agents and of context compactions, the
  size of the largest context, the session id, and the names of models, agents and transcript folders. A folder name is
  made of the path of the project, so it often holds your user name.
- For each computer: its name, the time of the last send and a random number that tells two computers of one name apart.
  With no `device` in the setting, the name is the one your system gives the computer. [Cloud sessions](#cloud-sessions)
  send the word `cloud` in place of the number.

No title, no words of a conversation, no file path and no price is sent.

## The repository

Make a new, empty, **private** repository. Everyone who can read it can read what is listed above. The counts go to
its branch `forge-spend`; its other branches are left alone, so it can hold other private things.

Before each send the tool asks the repository with no login (in [cloud sessions](#cloud-sessions) it asks
another way). When it answers, it is public and nothing is sent. A repository that becomes public later is refused
from then on, but what was already sent cannot be taken back this way.
Some git hosts have an "internal" kind of repository that every signed-in user can open: it passes this check, so do
not use one.

## The setting

On each computer write the file `.forge/spend/setting.json` in your home folder:

```json
{"repository": "https://github.com/you/your-private-repository", "device": "laptop"}
```

- `repository`: an `https` address, with no name or password in it.
- `device`: the name of this computer on the page, 1 to 40 letters, digits, `-` or `_`. Give each computer a different
  one. Capital and small letters count as the same.

The login is your usual git login. Run once by hand on each computer, and sign in if asked:

```text
git ls-remote https://github.com/you/your-private-repository
```

If your git settings turn this address into an ssh address (`url.<base>.insteadOf`), it is accepted when its path
is the same. The host is not compared, since your ssh settings may give it another name: see that it is the same place.

## Cloud sessions

A cloud session runs on a machine made anew, so its setting is written by the setup script of the cloud environment. Add
these lines after those of [the first command](../CLOUD.md#first-command), before `exit 0`:

```bash
mkdir -p "$HOME/.forge/spend"
echo '{"repository": "https://github.com/you/your-private-repository", "device": "cloud"}' > "$HOME/.forge/spend/setting.json"
```

- All cloud sessions are one device, `cloud`. Keep the `device` line, and give that name to no computer.
- A session sends at its close: the agent opens the repository to the session and runs the command. A session that ends
  without a close is not sent, unless the command was run in it by hand. A page made before the send does not show that session.
- To correct the setting, change these lines in the setup script: a `setting.json` changed inside a session serves that
  session alone. An environment built before these lines were changed or removed may still serve sessions for about two days.
- The Claude GitHub App must be allowed to open the private repository.
- Whoever may use or edit the environment can read the address in its setup script.
- The host signs every request there, so a question with no login proves nothing. The tool asks `gh` for the visibility of
  the repository instead. Only a repository on `github.com` that `gh` calls `private` gets the counts.
- A count already sent is never replaced by a smaller one of the same conversation from a cloud session.

## When it says no

The line begins `spend: not shared:`, and the command ends with exit code 3 (2 when the page itself was refused).

| It says | What to do |
|---|---|
| `... must hold {"repository": ...` | correct the setting; the line says what is wrong |
| `... must be an https address with no name or password in it` | write the plain `https` address |
| `... is public: nothing was sent` | make the repository private, or name another |
| `cannot tell whether ... is private` | often no network; the next run tries again. This question does not read `git config --global`: name a proxy in the environment variable `https_proxy` too, and a certificate in `git config --system`. In a cloud session: the repository is not opened to it (`add_repo`, access push), is not on `github.com`, or `gh` did not say `private` |
| `git cannot open ...` | check the address, then run the `git ls-remote` line above once |
| `the push failed 4 times` | your login may be allowed to read and not to write; the counts wait on this computer |
| `another run holds ...` | wait for it to end |
| `... cannot be used` | the folder `.forge/spend` cannot be written, or lies inside a git work tree |
| `the name ... is taken` | write another `device`; this also happens after `.forge/spend` was removed |
| `your git settings send ... to another address` | look for `insteadOf`, `pushInsteadOf`, `remote.<address>.url` and `remote.<address>.pushurl` in `git config --global --list` |
| `the branch forge-spend of ... holds other files` | name another repository |
| `git failed in .../shared` | the words in brackets are git's own; the folder `shared` can be removed and is made again |

## Stopping, and dropping a computer

To stop, delete `setting.json`: nothing is sent any more, and the page shows this computer alone. The counts stay in
your home folder. To stop [cloud sessions](#cloud-sessions), remove the two lines from the setup script.

To drop a computer from the others' page, delete its `setting.json` first, then delete its folder in the branch
`forge-spend` of the repository. To start over, delete the branch.

A computer that was set up anew takes a new name. What it sent before stays and is still counted.
