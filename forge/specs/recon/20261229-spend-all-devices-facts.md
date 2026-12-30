# Facts for the draft of the shared spend page (t-11567ZSB), measured by the Lead, 29.12.2026

- Full pass, `spend.py --memory <scratch>`, four other heavy processes beside it: 4275 files, 170034 replies, 3 min 51 s.
- `band.everything(None)`: 4237 files, 6342 MB, listed in 0.3 s. Changed in the last hour: 12 files, 389 MB; 24 h: 222 files, 768 MB; 7 days: 1172 files, 2091 MB; 31 days: 1887 files, 3570 MB.
- `spend.Reader` over the 222 files of the last 24 h, the files in the system's cache: 3.8 s, about 200 MB/s. A full pass on a quiet computer is an estimate, not measured: 0.5 to 2 minutes.
- Sessions on this computer: 378 by the file names. In the 222 files: 10 sessions, 29 rows of `Totals.rows`, 214 of `cats`, 53 of `outs`, 35 of `buckets` (each table's key holds no session today).
- The page's data: rows 257, cats 1213, outs 306, buckets 230, misses 43, launches 126, top 376 (all sessions, their titles with them); the page file 129 KB.
- A public repository answers `git -c credential.helper= ls-remote <https url> HEAD` with `GIT_TERMINAL_PROMPT=0`: the head, exit 0. A private one and one that does not exist answer alike: `could not read Username`, exit 128. Offline was not tried.
- `archive.py` runs at the close already, in the background (session-handoff, section 5).
- Memory search of 29.12.2026, Russian and English on the token spend and a private repository: no conversation, the card alone.
