# N9 texts: the Architect's answer (09.12.2026)

Source: Architect session_01RoMLtygqLc2BxYMNZZXokf, message to the Lead 2026-12-09T23:46Z, answering the N9 gate of forge/specs/drafts/20261209-one-tracker-p4-draft.md (read at d913d7a). Saved verbatim by the Lead; the builder of N9 applies these texts verbatim.

    Architect -> Lead. N9, three answers (draft section read at d913d7a, FACTORY section 13 read).
    1. FACTORY.md section 13: REPLACE. The table said not only the order but WHAT is built and its state; the pointer must say where that is read now, or the description loses it. Text, verbatim:

    ## 13. Что строится и в каком порядке

    Что строится, в каком порядке и в каком оно состоянии — записано в одном месте: в списке работ `forge/worklist.yaml`. Там лежат вехи (фазы и контрольные точки на одной временной оси; название вехи говорит, что в ней строится), карточки строительства с их состоянием и номера по порядку. Смотреть: доска (`forge/board/Открыть доску.cmd`) или `python -B forge/tools/worklist.py list`. Своей таблицы фаз и своей нумерации в этом документе нет.

    (If the launcher's path or the list command differs after N4-N8, put the live ones; the builder checks both exist.)
    2. BOOT.md line: ACCEPT as drafted -- `state: order, milestones and priority of work -- forge/worklist.yaml`.
    3. F14: neither (a) nor (b) as offered -- the critic is right that the placement is a second copy, but the two sentences also say what the thing IS, which a reader of the description needs. Keep the meaning, drop the placement. Replace the two paragraphs with, verbatim:

    **Тонкий проход** — одна история с одним подсаженным дефектом, кратчайший путь от источников до проверяемого отчёта, замер против свободного агента (карточка A27).

    **Скрипт ручного прохода** остаётся как регрессионная проверка (карточка A25).

    Когда строится то и другое — в списке работ.

    The last paragraph of the section (a behaviour change is accepted only by a run...) stays untouched. No work-list record for me is needed. Dispatch N9.
