# Event-driven systems: judge the outcome when messages repeat, swap, stall or get lost

## Outcome

Each story that runs on messages, queues, topics or webhooks has its outcome read in stored state or on screen, not only the sending of an event. Each delivery failure that fits (repeated, swapped, late, lost, unprocessable, replayed, an event that does not match the action) is made and judged against a named source within a bounded wait, or left with why. Counts are compared on both sides. A failure with no trace that it happened is reported as not measured, and a check that needs the person's word stays open with what it needs.

## Craft

### What this page covers and where its neighbours begin

- This page covers delivery between a sender and a receiver: messages lost, repeated, swapped, late, parked or replayed, the state that comes right later, and chains where one event causes the next in another service.
- A message's schema and headers, and the promise for a message given twice, two out of order or a malformed one, are on the `api-and-contract` page: check that the receiver handles it once, keeps the latest and parks the bad one. Making these on a double is on the `test-doubles` page. This page adds what they lack.
- How to wait in test code is on the `test-code` page: wait for an observable event, never sleep. Two handlers working on one record at once: `concurrency`. The life of the handling program, and a retried job: `background-processes`. Attacks on a webhook address: `security`.
- Not covered here: testing the sending side of your own webhooks, and time windows in stream processing; handle them by your own craft and report them under their own names.
- Forms and tools named here are defaults and examples: the person's word first, then the project's practice found by you, then this page. A found practice never widens your rights, and it is asked about, with the reason, only where it contradicts testing logic. Without a tool named here the check is still done, by the project's own means or by hand; what no means reaches is said.
- A story that does not touch messages, queues, events or webhooks gets one line, "not applicable: <why>", and no more work.

### Before you check

- Draw the path first: what action sends which event, through which queue or topic, to which receivers, and what each one changes. Follow your own id through every hop. Why: a flow of notifications may be visible only in the running system, not in any one file of code.
- Find the promises, in this order: the requirement and the project's own (event catalogue, interface description, documented order, retry and dead-letter settings), then the broker's documented guarantee for the settings really in use. A broker or service this page does not name is treated the same way: find its guarantee, name it, ask once where it decides the result.
- Read what the broker promises before you judge. At-most-once may lose and never repeats; at-least-once, set up durably, loses nothing but may repeat; "exactly once" often holds only inside one product or under stated conditions, not for a write to an outside system. Order may hold only within a partition, a message group or an ordering key.
- Find where the state can be read: the stored records, the screen, the receiver's logs, the count of waiting messages and the place for parked ones (often a dead-letter queue: where a message goes after it fails too often). Without that access, ask for it; until then the check is not measured.
- Start with one normal run: do the action once, see the event sent (queue or topic, id, payload) and the receiver's effect, waiting by polling with a deadline, then glance at the parked messages and the receiver's errors. It says nothing about repeats, order or failure. Make those only where the `stand` page lets you break things, on your own data (the `test-data` page).
- A vague wish ("reliable", "real time") with no bound on delivery, order or time is asked once by the `questions-to-person` page, with a candidate. Never read the expected result off what the system does today.

### The event does not match the action

- How it looks: a saved order that no other part hears of, or a notice about an order that was refused or rolled back.
- Make it happen: do an allowed action, then one the product refuses or rolls back; where you can, stop the broker or the relay between the save and the send.
- Judge by: the stored change and the event together. A committed change sends its event; a refused or rolled-back one sends none. An accepted send is not arrival: a message with no route can be dropped silently, unless the broker is set to return it.
- What hides it: looking only at the sender's log or a success answer. An outbox (a table of unsent events that a relay publishes later) can send the same event again after a crash, so also check the repeat below, and that order for one record survives the relay.
- Control for "no event": first show that the same listener receives the event of an allowed action. Then hold it open for a stated window and name it beside the result.

### The same message comes twice

- How it looks: two charges, two emails, stock taken twice.
- Make it happen: send the same message again with the same id. Also send the same fact under a new id: a sender may make two events for one change, and a parked message sent back to its queue can get a new id. Why: a check of ids alone takes the second for new.
- Also make the receiver fail after it did its work and before it acknowledged (told the broker it is done), or let the work outlast the time the broker waits before it delivers again.
- Judge by: the stored effect counted once, through a read of the records, not by "the handler ran".
- What hides it: a sender or broker that drops the injected copy by itself (some first-in first-out queues drop repeats sent within a few minutes), and a memory of seen ids that expires, so a late repeat is new again. Say which repeat you made.
- Control: two receive lines, an attempt count or a redelivery flag show the second delivery happened. No trace of it: not measured.

### Messages come late or out of order

- How it looks: "shipped" then "paid" leaves the order unpaid; an old address overwrites a new one; a screen shows stale data.
- Make it happen: send the later state first, then the earlier one, on a path that does not promise order. For lateness, pause the receiver or delay a send. Do not sort by a creation time as proof of order: distinct events may share it.
- Judge by: the final stored state against what the requirement says for a late or older message, within a bound. Name the bound and its source (requirement, documented setting, the person's word); with none, ask, and meanwhile report what you saw at what time, unjudged.
- Poll until the state is right or the deadline passes, and show the last state seen on timeout. For "did not happen", hold the condition over a stated window; a marker message sent after it on the same ordered path shows the receiver got that far.
- What hides it: one receiver and one partition keep order by luck; a generous wait turns a slow flow green.
- Control: show the receive order really was reversed (the receive log), and whether both used one key.

### A message is lost

- How it looks: an action that never takes effect, with no error.
- Make it happen: stop the receiver, do the action, start it again; or make it crash after it took the message and before it saved the result.
- Judge by: the effect appears after the restart, and the counts agree: sent equals processed plus parked plus still waiting, for your own ids. A receiver that marks its place before the work is saved can lose on a crash; one that saves first can repeat.
- Chains: check the counts at each hop, since a loss in the middle hides behind a green first step.
- What hides it: an empty parked queue. Some services drop an event after their retries unless a place for parked events is set (one cloud event bus by default retries for 24 hours, then drops).
- For a webhook, also see that the receiver answers success quickly, before slow work.
- Control: show the backlog grew while the receiver was stopped, then drained.

### A message cannot be processed or must be refused

- How it looks: one bad message blocks all behind it, comes back for ever, or vanishes.
- Make it happen: send a message the receiver cannot read or cannot apply (missing field, unknown value, a record that does not exist), then a good one after it. For a webhook, send a wrong signature and an old timestamp.
- Judge by: after the set attempts it sits in the parked place, findable by its own id; the good message behind it was processed; nothing vanished. Both bad webhook calls are refused and change nothing.
- Read the retry rule, then check it: how many attempts, how far apart, what happens at the end. Retries that succeed and retries that run out are two checks. Some services count attempts only approximately, so check the outcome, not an exact number.
- What hides it: you saw one retry and took exhaustion for checked. "The parked queue grew" may be someone else's message.
- Control: the message is found by your id; for a signature, the correctly signed call is accepted by the same means.

### A replay changes the past again

- How it looks: after a replay or a reset, old emails go out again or data returns to an old value.
- Make it happen, on a stand of your own and only with the word below: replay or rewind a small set of your own messages, including ones written before the change under test.
- Judge by: stored state the same as before the replay, no second call to outside systems, and old messages still read by the new code. Replayed events need not arrive in the first order, and a handler that calls an outside service repeats that call unless it guards against it.
- What hides it: a replay with no old-shape or already-handled message in it proves neither.
- Control: the receive log shows the old ids were delivered again.

### Proving the check can see the fault

- A clean answer counts only after the same means, used the same way, has shown this kind of fault where it is known to be: the positive control the `manual-pass` page asks of a claim that nothing changed or leaked. Where no such control can be made, the answer is not measured, and why.
- Each fault above names its own control; run it with the same listener, queue and reads as the check. The quickest first one: a message known to be bad is seen in the place for parked messages.

### What waits for the person's word

- These wait for the person's word, for the stand they name: publishing to a topic, queue or webhook others read; purging or replaying a shared queue; redriving parked messages; resetting offsets; changing retry, dead-letter or compatibility settings; stopping a receiver or broker others use; taking messages off a queue others consume. Until the word comes, or where it cannot be given, the check stays open as not measured, with what it needs, and the rest goes on. Load and active scanning are never run on production or against a side the project does not own, whatever the word.
- Name the broker, the environment and the queue when you ask. Why: every subscriber receives a published message; a purge deletes waiting and in-flight messages for good; a redriven or replayed one reaches receivers again; even reading a queue can hide the message from its owner and count toward its retry limit.
- Where a tool offers a dry run for moving a receiver's position, run that first and show the plan.

### What the result says

- Each item gets one word with its reason: held, broken, not measured (why), or not applicable (why); a result none of these fits is written in plain words and kept. The project's own result words win when it has them.
- Beside each word, write the conditions: broker real (name and settings) or double (which), what was injected (repeat, reorder, stop, bad message, nothing), what was seen and the wait window. A result on a double says nothing about the real redelivery or order.
- Write the limits with it: one repeat after the first finished says nothing about two at once or after the memory of ids expires; one retry says nothing about exhaustion; a quiet queue holds only for the window and listener used.
- Never write "events are never lost", "exactly once" or "order is guaranteed" from one story. Write instead: "These failures were made at these points; the outcome after each: <list>."
- A finding takes the `bug` page's form, with the message ids, the receive times and the stored state as evidence; the report's parts are on the `report` page.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Was each fault that fits (event and action, repeat, order or lateness, loss, unprocessable, replay) made, with a trace that it happened, or left with why?
- Is each outcome read in stored state or on screen, against a requirement, project rule or broker guarantee you can name?
- Does each wait, and each "did not happen", have a window with its source?
- For your own ids, do the counts on the sending and receiving sides agree?
- Does each result say whether the broker was real or a double, and what was injected?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

## Examples

A made-up laundry pickup service: the app sends "pickup requested", a courier service and a billing service receive it. The examples are a start, never a list.

- A repeat. Weak: "Sent the message twice, no error: handled once." Good: "Sent message m-71 twice; the billing log shows two receipts; the stored records hold one charge."
- A new id. "Billing got the parked message back under a new id: still one charge for order o-31, matched by order number."
- A refused action. Weak: "No event after the refused pickup." Good: "The same listener saw the event of an accepted pickup; after the refused one it saw none for 60 seconds, the bound of the project's delivery rule."
- Order. "Cancel delivered before request, in that order in the courier log: the courier job stays open. Requirement: a cancelled pickup is never assigned. Broken."
- A stop. "Courier receiver stopped, 5 pickups requested, backlog 5; restarted: 5 assigned, 0 parked."
- A bad message. Weak: "The parked queue grew by one." Good: "Message m-90, with no address, is in the parked queue after 3 attempts, the project's set number; m-91 behind it was assigned."
- A result line: "Repeated delivery: held; real broker in a throwaway container, standard queue; same message sent twice, two receipts, one charge; window 30 seconds. Order with two courier receivers: not measured (this stand runs one)."
