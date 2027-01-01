# Background processes: check the work nobody is watching

## Outcome

Each job or worker the story touches is judged by what it left behind (data, status, messages, logs), read with a marker only that run writes. A repeat, a missed run, two runs at once and a stop halfway are each tried or left with the reason, and it is said who learns of a failure. Every result names how the job was started, the worker or test mode and the clock. What could not be run is said as not measured, with why and what would answer it.

## Craft

### What this page covers and where its neighbours begin

- This page is the life of work nobody watches: a scheduled job, queue worker, batch, periodic sync, delayed or long task. A start, never a list: another kind, scheduler or queue gets the same questions under its own name, answered from its documentation for the version in use.
- Neighbours: delivery to the job (twice, out of order, lost, queued in a transaction that rolled back, or saved with nothing queued) is `event-driven`; forcing a collision `concurrency`; duration `performance`; clock changes and time zones `test-design`; moving stored data `data-migrations`.
- Forms and tools named here are defaults and examples: the person's word first, then the project's practice found by you, then this page. A found practice never widens your rights, and it is asked about, with the reason, only where it contradicts testing logic. Without a tool named here the check is still done, by the project's own means or by hand; what no means reaches is said.
- A story that does not touch a background process gets one line, "not applicable: <why>", and no more work.

### Before you check

- First find the settings as deployed: schedule and its zone, what is selected, retries and delays, timeout, the overlap and missed-run rules, the queue. One job's own setting can override the general default.
- List every effect (mail, money, outside calls, writes) and whether a second run repeats it. Is a skipped run or a doubled one worse here? The requirement or the person says.
- Expected results come from the requirement, then the deployed settings, then the framework default, quoted as "framework default, not a stated requirement". If none says, ask (`questions-to-person`) and report what you saw, with no verdict.
- For a quick look, run nothing with effects: read the settings and, where kept, the last runs, log, failed or parked list and next run times.
- Before you run it now, see on the `stand` page's terms that you may, and read what else its selection would catch: a job takes every record that matches. On a shared stand the start waits for the person's word.
- To run it now, use the project's own trigger (for example a one-off run made from a scheduled job's template, or a call that runs it now and leaves the schedule as it is), on your own data: some that must be picked up and some that must not. A run by hand proves the body, never that the schedule fires.
- Read the effects, not "no error": the record, the status row, the test mailbox, the log. Find before the run a marker only this run writes, and see it absent. An unchanged state with no marker may mean the job never ran.
- Name how the job ran. A direct call of the body shows its logic only; a fake queue shows it was queued with these arguments. An inline or eager mode runs it in the caller and can hide argument passing, delays, retries, redelivery, transaction timing and old worker code: check which in the documentation. Only a real worker on a real queue shows those.

### It runs at the wrong time, or not at all

- A person sees a reminder that never came, a stale report, or work redone after the machine was down.
- Let the schedule itself start it at least once where you may, or move a controlled clock to just before the due point (nothing happens) and past it (it runs). Control time as the `test-doubles` page says, never by the machine's clock. A clock stubbed in your test process does not move a separate worker or outside scheduler.
- For a missed run, read the scheduler's rule before you expect anything: they differ. A Kubernetes CronJob with no starting deadline runs once for the most recent miss and never the earlier ones; a systemd timer with `Persistent=true` runs once at activation if a run was missed. Then ask whether one catch-up run covers the whole gap or only the last period.
- For a clock change, take the nights from the `test-design` page and read what this scheduler does with a skipped or repeated hour. That page's "runs once" is the usual expectation for a job set to one local time; where no requirement says it and the scheduler documents otherwise, ask, with what you saw. Even two descriptions of one cron disagree: ask which build runs, and report where it differs from the requirement.
- What hides it: every run triggered by hand; a shortened schedule (a change of settings: restore it and say so); a stand in another zone than production.
- Control: the run's marker appears after the due point and is absent just before it, read the same way both times.

### The work is done twice

- A person sees two mails, two charges, two rows, or a total counted again.
- Run the job twice on the same input and count effects by another read. Expect one unless the requirement says otherwise: a retried job goes by the same rule as a message handled twice on the `event-driven` page. A request id given by the caller goes by the `api-and-contract` page's repeated call.
- Start a run while the previous one still works (`concurrency` says how to force it) and compare with the configured policy: allow, skip or replace are common. Some schedulers allow overlap by default, and an overlap lock can expire while a long run goes on.
- Make one run longer than the queue waits before it hands the job out again: a second worker can take it. The worker's own timeout should be the shorter of the two.
- What hides it: one worker only on the stand; an effect that overwrites itself, so a count of one is all the read can ever show; a second run by hand, which is one order of events and not all of them.
- Control: the same read can show two (a counter, an outbox or a test mailbox that keeps both), shown on two items you made, and the log shows the second run happened.

### It dies halfway

- A person sees half a batch done, a status stuck at "running", or repeats after a restart.
- Stop the run at a point you choose, restart the worker, read the state then and after the job finishes. Expect every item done, none twice and no status left at "running", unless the requirement says otherwise. Say how you stopped it: a thrown error, a polite stop signal and a hard kill differ. Some queues lose a running job when its process dies, or mark it taken before it runs and never rerun it: read which.
- A deploy also cuts a long run: is it queued again, resumed or started over, and what runs twice?
- Code changes while work waits: queue with the old arguments and run with the new code, and the reverse during a rolling release. Workers may keep old code until restarted.
- Arguments are frozen when queued. Change or delete the record before the job runs, and check that values such as dates arrive with the type the job expects.
- What hides it: a kill that landed after the work was done; a test mode with no separate process; a clean restart taken as recovery.
- Control: the log shows the stop, and the state read in between is partial. A run that was already complete tested nothing: "not measured".

### It fails, and nobody learns

- A person sees nothing: that is the fault, found days later.
- Force one item to fail and follow it to the end: attempts, delays, and what follows the last one (parked list, failed state, discard, alert). Reach it by a small configured count or a controlled clock, not by waiting days. For a message, see the `event-driven` page.
- Ask who learns of it and read that place. See whether the waiting person's screen tells pending, running, succeeded, failed and canceled apart, and a stale run from a live one; a state it lacks is a question unless the requirement asks for it.
- A job that never starts raises no error. Where the project watches for a regular signal, withhold one on a test entry and see the alert, also for a run that never ends.
- After a stop, read the backlog: the age of the oldest waiting job, and whether late work is still useful or now harmful. An alarm on the parked list alone comes late.
- What hides it: retries never run out in the check; a dashboard that shows only runs that happened.
- Control: the attempt count went up, and the job you made fail is seen as failed where the result is read.

### It takes the wrong things, or chokes on one

- A person sees the wrong one reminded, one left out, or one bad record holding up the rest.
- Make data on each side of the selection rule, then run on none, one, many, more than one chunk, and one bad item in the middle. A start, never a list. The others go on and the bad one is reported, unless the requirement says the whole run stops.
- A batch may have a limit of bad items it skips, past which the whole step fails: find it and try one over.
- What hides it: a stand with only tidy data; a count of processed items that includes the skipped ones.
- Control: on your own data move the left-out item across the rule and see the same query now show it taken; and see the bad item reported by its id.

### Proving the check can see the fault

- A clean answer counts only after the same means, used the same way, has shown this kind of fault where it is known to be: the positive control the `manual-pass` page asks of a claim that nothing changed or leaked. Where no such control can be made, the answer is not measured, and why.
- Here the plainest one is a job made to fail, seen as failed where you read results. Each fault above has its own control.
- The marker must come from the code under test: it carries the build, or the worker was restarted.

### What waits for the person's word

- These wait for the person's word, for the stand they name: starting, stopping or rescheduling a job on a shared stand; moving its clock. Until the word comes, or where it cannot be given, the check stays open as not measured, with what it needs, and the rest goes on. Load and active scanning are never run on production or against a side the project does not own, whatever the word.
- Ask too before a job that sends messages, moves money or calls outside, unless you saw a test sink or sandbox catch it; before a batch that selects shared data; and before you change retry or overlap settings, suspend a schedule (resuming can start a missed job at once), restart workers others use, or empty, retry or delete jobs that are not yours.
- A huge batch on a shared stand is load. Remove your jobs and data as `test-data` says.

### What the result says

- Each item gets one word with its reason: held, broken, not measured (why), or not applicable (why); a result none of these fits is written in plain words and kept. The project's own result words win when it has them.
- Beside it: real worker or test mode; real or controlled clock; schedule or by hand; marker read; for a stop, point and kind.
- Say the limits too: your runs do not show that the schedule keeps firing, that no other order doubles the work, or that another kind of stop recovers. A scheduler's own promise may be weaker than "exactly once": read it.
- Never conclude "the job is reliable". Write instead: "These runs, this interruption, this repeat: <outcome of each>." Report by the `report` page; write a fault by the `bug` page, with the run id.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Is each result read from what the job left, with a marker that shows this run happened and with this code?
- Were a repeat, a missed run, an overlap and a stop halfway each tried, or left with the reason?
- Did you make one failure, follow it past the last retry, and say who learns of it, and of a run that never starts?
- Does each result name the worker or test mode, the clock, how it was started and, for a stop, its kind?
- Did you start, stop, reschedule or move the clock of a shared job only with the person's word?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (the note alone sends nothing back); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for whoever judges the plan; on test-code and on the case author's page, each self-check line is a criterion for the critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- a job is judged by what it left behind, read with a marker that only that run writes; a pass concluded from no error, from a queued job or from a test mode reported as a real worker is a finding
- a repeat, a missed run, an overlap of runs and a stop halfway are each tried or left with the reason; one of them absent without a reason, or a run by hand reported as proof that the schedule fires, is a finding
- a failure is made and followed past the last retry, and the work says who learns of it and of a run that never starts; retries taken from the settings as proof that a failure is handled is a finding
- a job or clock on a shared stand is started, stopped, rescheduled or moved only by the person's word, and a check left without that word is told as not measured with what it needs; an act on a shared job with no recorded word is a finding

## Examples

The product is invented: a vegetable box delivery service where a nightly job mails a reminder for unpaid orders. The examples are a start, never a list.

- What ran. Weak: "Triggered the job, no errors." Good: "Made one unpaid and one paid order, saw no reminder record for either, triggered the job: the unpaid order has a reminder record with this run's id and one mail in the test mailbox; the paid one has neither."
- A stop. Weak: "It recovers." Good: "Hard kill after 3 of 10 mails, seen in the log; after restart the first 3 customers got a second mail. Broken."
- A failure. "One order with an address the mail sandbox refuses: the other nine are mailed; after the set number of attempts this one sits in the failed list. Nothing alerts anyone and the order page still says 'reminder pending'. Asked: who should learn of it?"
- The schedule. Weak: "Run now passed, so it runs nightly." Good: "Run now held for the job's body. The nightly start: not measured, the stand's scheduler is switched off; it needs one night on a stand where it runs."
- A result line: "Second run sends no second mail: held; real worker, real clock, started by hand, marker: the reminder record with its run id. Clock change nights: not measured, moving the shared stand's clock needs the person's word."
