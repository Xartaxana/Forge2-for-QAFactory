# Walks by hand for the two blind readings of 31.12.2026

The judge's list (`forge/specs/reviews/20261231-ao3-depth-judging-rows1-8.md`, section "Walk list") has 12 walks. The product is the same build as in the pass, so a walk the pass has made is not made again
(`forge/specs/reviews/20261231-ao3-walks-1.md` and `-walks-2.md`; the pass's own root numbers in brackets).

| No. | Root | State |
|---|---|---|
| 1 | 5, open pages after "Clear all ratings" | panel half: a red test; listing half: seen 01.01.2026 (below) |
| 2 | 26, blank panel header | seen, walk 2 (R33) |
| 3 | 14, details of a card | reading half: a red test; download half: seen 01.01.2026 (below) |
| 4 | 23, e-ink switch on open pages | open, walk 1 (R35): seen over HTTP only, probably the stand |
| 5 | 24, dark e-ink badge borders | seen, walk 5 (R36) |
| 6 | 27, landscape with the keyboard | seen, walk 3 (R11) |
| 7 | 18, endless scroll past a hidden page | not walked, dropped |
| 8 | 13, "Delete work" asks nothing | seen, walk 16 (R15) |
| 9 | 20, side handle over the sheet, keyboard up | seen over the panel in landscape, walk 13 (R26); the listing's sheet in portrait: not walked, dropped |
| 10 | 19, "Nothing here yet" on a filtered tab | seen, walk 19 (R31) |
| 11 | 17, a failed download says nothing | not walked, dropped |
| 12 | 25, forced database error | seen, walk 9 (R37) |

## The two walks of 01.01.2026

The stand reset before each, pages over HTTP, the real site not reachable.

- **No. 1, listing half: seen.** A listing with work 1001 Favorite and 1002 Disliked, 1002 hidden; Settings, "Clear all ratings", confirmed: no row left in the database. Back in Browse the same page still hides 1002.
  Control: the page reloaded, 1002 is shown.
- **No. 3, download half: seen.** Work 1001 downloaded by the page's own EPUB link, then rated "Read" in the panel: the row has the title and no author, fandoms or word count, and its card in the Library tab "Read" shows the
  title alone.

Dropped knowingly: No. 7, 9 and 11. Each is a bug by the operator's reply alone and would move no row that bears on pull request 207, and this pair of runs is replaced as its proof by `20261231-ao3-depth-2`.
