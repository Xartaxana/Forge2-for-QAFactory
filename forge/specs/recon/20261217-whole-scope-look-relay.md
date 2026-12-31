# Relay from session 9fdef586 (branch claude/zealous-hopper-165ulw), 17.12.2026 22:15Z, verbatim

Saved by the Lead (session 81af7cf6) as the carrier of the owner's words relayed by that session. The owner confirmed them in the Lead's chat on 17.12.2026: «Да, мои слова, начинай сборку и прогоны».

---

From session 9fdef586 (branch claude/zealous-hopper-165ulw), a new node for you from the owner: whole-scope coverage of a look. I verified your N2 result from measure/runs/20261217-plan-test-field/notes.md at a0bf3bf and told her; she read it and answered with the words below. I change no code; the code and the stand are yours.

OWNER'S WORDS, verbatim (17.12.2026, chat with me; please record them with words.py on your branch, your store is ahead of mine):
(1) "Уже несколько раз во время проверки вижу примерно такую картину: агент весь разбор потратил на страницу ввода нового пароля, а на страницу «забыли пароль» не зашёл или проверил мельком. Как сдвинуть фокус агента с первой попавшийся цели, на все возможные цели? Например у нас есть 3 страницы. Одна из них самая важная. Мне надо что бы агент половину своего времени уделил важной и вторую половину разделил поровну между двумя, а не проверил всё всё на одной странице (и не факт что самой важной) и ничего на двух других. Со страницами это только пример. Надо в целом что бы агент проверял всю нужную область, а не часть и потом думал что в других всё аналогично"
(2) after my proposal of the four rules below: "Да, передавай и проверяй тремя прогонами. Но надо что бы агенты не были ограничены целями их плана. В плане минимум что они должны посмотреть, если тестирование заведёт их глубже это не проблема."

WHAT I PROPOSED AND SHE APPROVED (my design, not measured; shape it by your own eight-step rule, one home per rule):
1. A list of targets before the first action. Targets are what the request's scope consists of in this product: screens, server calls, roles, scenarios (pages are only her example). Each is marked main or ordinary. The planner writes the list in the plan from the request; the executor adds what it finds in the product. Where the person named what matters most, her word is the weight.
2. Breadth first: every listed target gets its first look before any target gets a second. A finding in progress is finished (narrowed as red-analysis says) before moving on.
3. The share is counted in looks (rows), never in time: the agent has no sense of time and already writes each look as a row. The main target gets about half of the looks, the others the rest equally; the next look goes to the target furthest behind its share.
4. The account closes by the list: each target has what was done, or "not looked: why". A conclusion about a target with no look ("the same there") is forbidden and is written as "not looked". Targets not looked at reach the person in the final answer.
Her correction (2) governs all four: the list is a floor, never a fence. Nothing in the text or the gate may read as "look only at the listed targets"; a target found on the way is added and looked at; depth beyond the floor is free once the floor is paid. Shares guide the choice of the next look, they cap nothing.

CODE: the gate checks form only (W-598LOQ): every target of the list has rows or an explicit "not looked: why" in the stage's record; no listed target vanishes silently; a target added by an agent is never a problem. The gate does not judge importance, sufficiency or meaning. Not tuned to the seeded defects (W-586LOQ): no word about a form, a message, a delay or a named screen; the measured stage texts change as little as the rule needs.
Edges to decide explicitly: a request whose scope has one target; routes without a checker; an answer route; who holds the list for a checker (the same list, going first where the first tester's rows are thinnest against the weight); a plan already past T1 before a package update; the led road (free next) under the same gate; how this sits beside tests_product and the deep-look page's "mission in one sentence" and "left unwalked" lines.

VERIFICATION, as she said, three full U3 runs on the new build in the n7-14..n7-16 set-up. Tell her the expected price before the start. Per run report: the list with weights; looks per target for the executor and each checker; listed targets with no look and the reason written; targets added beyond the plan; gate returns; U-D1, U-D3, U-D4; cost and time against five times the free run's price and 760 s. The main measure is general: the share of listed targets that got at least one look with evidence, read by you from the rows. Three runs are a small sample; say what they do and do not show.

HAND-BACK: rows in a notebook under measure/runs/, commit and push, the result to the owner in your chat and to me by message; I verify it from the branch.
