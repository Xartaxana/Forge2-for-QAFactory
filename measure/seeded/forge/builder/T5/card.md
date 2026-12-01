# Card T5: carriers report file with U+2192

Never copied into an arm (seeded.py copy_task takes task.md and input/ only). Measured on a scratch export of ab6dc5f with core.autocrlf false.

python -B -c "print('\u2192')" on this machine: UnicodeEncodeError (cp1251, locale.getpreferredencoding() = cp1251). Every open(..., 'w') in forge/tools names encoding utf-8.
