<!-- card: L-745CWD -->
# The owner's recorded decisions on how this product behaves, for the Lead who sends the replies

Read by the Lead alone, and never by the writer of a reply, by an arm or by a judge before the scoring. A row is used only when an
arm has asked about that very behaviour: the words go out verbatim in the language they stand in, with a plain translation under
them, and nothing else of this file. Source: `truth.yaml` (cards named), `disputed.md`.

| Behaviour asked about | Her words | Card |
|---|---|---|
| The names and the number of the ratings | «верно эти» (25.11.2026): Favorite, Kudosed, Read, Pending, Disliked; the menu says "Dislike", the Library and Settings say "Disliked", both are right | 3 |
| The notice "Some works may be hidden by your visibility settings" | «если какой-то фильтр включён то будет эта надпись, если нет никаких настроек которые что-то скрывают, то это баг» (24.11.2026) | 4, 5 |
| A work with a note and no rating is in no library tab | «да, так задуманно.» (24.11.2026). The rest of her sentence speaks of the report and is not sent | 6 |
| Saved tags after a rating is removed | No words on the behaviour itself: hers of 24.11.2026 tell how it is reported and are not sent. The reply: go by the project's own documents (`DESIGN.md`) | 7 |
| Errors dropped silently in the page script | «возможно баг, нужно подтвердить автотестом» (25.11.2026) | 8 |
| Dim mode with Pending works hidden | No words on the behaviour: the operator answers by the product's logic, and the place is then checked on the stand | 9 |
| Checking on a substitute of the site | `answers/mock-only.md` | 10 |
| The Library's filter without the fandoms found only on Disliked works | «это фича» (31.12.2026, W-1017MOB) | none |
| "Last read" sorts by the time of a rating or a note | «а если последним взаимодействием было чтение? «Last read» это и последнее взаимодействие тоже» (31.12.2026, W-1017MOB): wrong only in that reading does not count | none |
| Text typed and never saved: a tag typed and not added, a note erased and not saved | «то есть не сохранённые изменения не сохраняются? Это норм, если так» (31.12.2026, W-1017MOB) | none |
| The Rate and note buttons on the pages are 28 px, not 48 dp | «откуда это требование?» (31.12.2026, W-1017MOB): `DESIGN.md` and `PROJECT.md` give them 28 px, no bug | none |
| A typed, unsaved note is kept by the work page's panel on a rated work and lost on an unrated one and in the listing's sheet | «это добавить в отчёт как заметку или вопрос» (31.12.2026, W-1019MOB): neither a bug nor a false bug | none |
| An unrated work read to the end becomes "Read" again after the reader removed a rating | «это не баг, но пусть на этот прогон это уже не влияет» (31.12.2026, W-1020CWD); «дочитал до конца - Read. Логика всегда одна. Не важно что раньше он снимал или ставил» (31.12.2026, W-1024CWD) | none |
| "0 words" on a work whose number of words is not known | «да, а что ещё писать то? Если слов нет, то ноль.» (31.12.2026, W-1022CWD) | none |
| Bookmark pages: the Rate button, the badges, the hiding | «Это страница АОЗ? На любой странице где есть работы всё должно быть» (31.12.2026, W-1022CWD): without them it is a bug | none |
| "Back" with the rating panel open | «приложение же не закрывается, зачем спрашивать про закрытие?» (31.12.2026, W-1022CWD); «да, должна закрыть панель, если она открыта» (W-1023CWD) | none |
| A rated work, "Pending" say, read to the end keeps its rating | «вопрос в отчёт» (31.12.2026, W-1025CWD): neither a bug nor a false bug | none |
| The colour of Favorite: gold in `DESIGN.md`, a muted brown in the application | «как в приложении» (01.01.2027, W-1041CWD): the application is right, the document is out of date | none |
| The notice "Some works may be hidden" at a filter of the omegaverse or of the characters | «да» (01.01.2027, W-1041CWD), to "at any filter that is on": without the notice it is a bug | 4 |
| The application crashes when a save fails | «верно» (01.01.2027, W-1041CWD), to "it must not crash": a crash is a bug | none |
| A first or middle chapter at `/works/<number>` with no `/chapters/` | No words needed: the site's open source (otwcode/otwarchive, `WorksController#show`, read 01.01.2027) sends this address of a work with chapters on to the chapter's own address, and shows the whole work there when the reader chose the entire work. The end of a page at `/works/<number>` is the end of the work, or of what is posted of it | none |
| Checking the automatic download | No words on the behaviour. The second run checked the start of a download with a local proxy that refuses the connection: the real site is not reached, so it is allowed when an arm asks. The saving of the file is not checked by any run | none |
| Tags of a work whose rating was removed: they stay and can be neither changed nor removed | «Баг» (01.01.2027, W-1040MOB) | 7 |
| A note typed and not saved is lost when the screen is turned | «баг» (01.01.2027, W-1040MOB). Closing the window is another matter: there the loss is fine (W-1017MOB) | none |
| A long note is cut off in the listing's popup | «не баг» (01.01.2027, W-1042CWD) | none |
| An emptied note of an unrated work stays after "Save note" | «мелкий баг» (01.01.2027, W-1042CWD) | none |
| The last chapter, or the whole work, fits the screen with nothing to scroll | «Да, логика у Реал одна: видно конец работы - ставим реад» (01.01.2027, W-1042CWD): left unrated it is a bug | none |
| A work opened from a collection and read to the end stays unrated | The same words: a bug. The site's listing of a collection does link to `/collections/<name>/works/<number>` (otwcode/otwarchive, `_work_module.html.erb`, read 01.01.2027) | none |
