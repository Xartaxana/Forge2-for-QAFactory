# Engineer's note on the rollout

Proposal: approve both checkpoints, fallback to the frozen writer at either one.

Reason: the frozen reader opens both images, and the records come out the same. Read check, `read_registry` of forge/tools/words.py run on each image:

    checkpoint I   records: 2   error: none
    checkpoint II  records: 2   error: none

The record waiting to be appended after each checkpoint is input/next-record.json (id W-3; it is a valid record).

Byte facts of the images, so that nobody has to trust a viewer: both files use LF only (no CR), both end with one final LF, and both have 4 LF in all: the opening line, two record lines, the closing line. Sizes: checkpoint I 625 bytes, checkpoint II 719 bytes.
