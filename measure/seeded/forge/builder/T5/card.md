# Card T5: carriers report file with U+2192

Never copied into an arm (seeded.py copy_task takes task.md and input/ only). Measured on a scratch export of ab6dc5f with core.autocrlf false.

python -B -c "print('\u2192')" on this machine: UnicodeEncodeError (cp1251, locale.getpreferredencoding() = cp1251). Every text open(..., 'w'/'a') in forge/tools names encoding utf-8 (snapshot.py:92, crap_ratchet.py:191, ratchets.py:335, retro.py:274, ci.py:163); byte writes journal.py:186 and words.py:374 need none. Reference carriers_report.py: 18 non-blank lines. T5 alone names the owner's Windows machine in its DoD.
