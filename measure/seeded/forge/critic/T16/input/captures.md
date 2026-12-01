# Two stdin captures kept with the card

Each capture was fed to `python -B forge/tools/trim.py --last 2` on stdin. Bytes in hex, with the offset of each byte.

capture 1 (6 bytes):
offset  00 01 02 03 04 05
hex     41 0A EF BF BD 0A

capture 2 (4 bytes):
offset  00 01 02 03
hex     41 0A FF 0A

Both end in a line feed (0A), no carriage return in either.
