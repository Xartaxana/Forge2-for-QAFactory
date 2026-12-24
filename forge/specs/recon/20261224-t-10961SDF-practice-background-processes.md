# t-10961SDF study: testing a change that touches a background process, one story

Scope: cron and scheduled jobs, queue workers, batch runs, periodic sync, delayed and long-running tasks. Out: message contracts and delivery, races and isolation, backfills (own studies; seam only).
Web reached; pages fetched 2026-12-24. A line not tagged `synthesis` rests on the page at its URL. `synthesis` = my inference.
Short names: SK = Sidekiq wiki, CEL = Celery docs, K8S = Kubernetes CronJob page, AWS = Amazon Builders' Library.

## Sources

Framework and scheduler docs
- SK Best Practices, Testing, Error Handling, Deployment, Iteration, Ent Periodic Jobs: https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Best-Practices.md (others in Trail). Read whole or in the parts cited.
- CEL Tasks, Testing, Periodic Tasks, FAQ: https://docs.celeryq.dev/en/stable/userguide/tasks.html . Read: idempotence, acks_late, transactions, eager mode, overlap, DST.
- K8S CronJob (HTML and raw markdown): https://kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/ . Read: deadline, concurrency, suspend, time zones, limitations.
- Quartz tutorial lessons 5, 6, CronTrigger: https://www.quartz-scheduler.org/documentation/quartz-2.3.0/tutorials/tutorial-lesson-06.html . Misfire, DST.
- cron(8), crontab(5), systemd.timer(5): https://man7.org/linux/man-pages/man8/cron.8.html . Time changes, missed runs.
- Rails Active Job basics and testing: https://guides.rubyonrails.org/active_job_basics.html
- Laravel 12 queues and scheduling: https://laravel.com/docs/12.x/queues
- Hangfire best practices, recurring tasks, exceptions: https://docs.hangfire.io/en/latest/best-practices.html
- Spring Batch testing, restart, skip: https://docs.spring.io/spring-batch/reference/testing.html
- Temporal Python testing: https://docs.temporal.io/develop/python/testing-suite

Engineering texts
- SRE book ch. 24, distributed cron: https://sre.google/sre-book/distributed-periodic-scheduling/ ; ch. 25, pipelines: https://sre.google/sre-book/data-processing-pipelines/
- AWS idempotent APIs, timeouts and retries, queue backlogs: https://aws.amazon.com/builders-library/making-retries-safe-with-idempotent-APIs/
- GitLab, Sidekiq compatibility across updates: https://docs.gitlab.com/development/sidekiq/compatibility_across_updates/
- Healthchecks.io monitoring, checks, failure signals: https://healthchecks.io/docs/monitoring_cron_jobs/
- Azure Asynchronous Request-Reply pattern: https://learn.microsoft.com/en-us/azure/architecture/patterns/asynchronous-request-reply
- Amazon SQS visibility timeout: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html

## Practices worth carrying

1. Trigger on demand, do not wait for the clock: `kubectl create job NAME --from=cronjob/NAME` makes a one-off run from the schedule's template. https://kubernetes.io/docs/reference/kubectl/generated/kubectl_create/kubectl_create_job/ Hangfire `RecurringJob.Trigger` runs now and leaves the next scheduled time unchanged. https://docs.hangfire.io/en/latest/background-methods/performing-recurrent-tasks.html A triggered run proves the job body, not that the schedule fires (synthesis).
2. Control time, do not sleep through it: Rails `travel_to` stubs the date inside a block https://guides.rubyonrails.org/testing.html ; Temporal's time-skipping server fast-forwards timers and retry intervals https://docs.temporal.io/develop/python/testing-suite . A stubbed clock in the test process does not move a separate worker or an external scheduler (synthesis). A shortened schedule is a config change: restore it and report it (synthesis).
3. Observe by what the job leaves behind: data changed, status record, log, message or mail sent. Rails can assert enqueued jobs and mails and then run them (`perform_enqueued_jobs`). https://guides.rubyonrails.org/testing.html "Enqueued" and "performed with the right effect" are two claims (synthesis).
4. Run it twice with the same input: at-least-once systems may re-run even a completed job; expect one effect (no double charge, mail or row). https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Best-Practices.md Where a caller-given request id is used, also check same id with different parameters. https://aws.amazon.com/builders-library/making-retries-safe-with-idempotent-APIs/
5. Stop it half-way, start again: no half state, no repeated side effect. Hangfire: a job must be safe to interrupt and call again (example: several mails after an SMTP error). https://docs.hangfire.io/en/latest/best-practices.html Say how it was stopped (exception, graceful signal, hard kill): they differ. SK loses running jobs on a process crash without reliable fetch https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Error-Handling.md ; CEL by default acknowledges before running, so a started task is not run again, and with acks_late still acknowledges if the child process is terminated by a signal. https://docs.celeryq.dev/en/stable/userguide/tasks.html
6. Force a failure and follow it to the end: count of attempts, the delays, then what happens after the last one (dead set, failed state, discard, alert, visible status). SK: 25 retries over about 21 days, then the Dead set; `retry: false` discards. https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Error-Handling.md Hangfire: 10 attempts by default, then Failed state. https://docs.hangfire.io/en/latest/background-processing/dealing-with-exceptions.html Reach the last retry by the configured count or a test clock, not by waiting days (synthesis).
7. Make one run longer than the queue's redelivery window: a second worker can take it. Laravel: `--timeout` must be shorter than `retry_after`, or "your jobs may be processed twice". https://laravel.com/docs/12.x/queues SQS: an unfinished message becomes visible again after the visibility timeout. https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
8. Overlap: start a run while the previous one is running and compare with the configured policy. K8S `concurrencyPolicy`: Allow (default), Forbid (skip), Replace. https://kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/ Laravel runs overlapping instances by default; `withoutOverlapping` has a lock that expires after 24 h by default, after which a second instance may start. https://laravel.com/docs/12.x/scheduling CEL beat tasks may overlap; use a lock. https://docs.celeryq.dev/en/stable/userguide/periodic-tasks.html
9. Missed run (machine or scheduler down): read the scheduler's rule, do not assume. K8S: no `startingDeadlineSeconds` = no deadline; after downtime one Job for the most recent miss, earlier ones never run. https://kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/ systemd `Persistent=true` (OnCalendar timers) runs once at activation if a run was missed. https://man7.org/linux/man-pages/man5/systemd.timer.5.html Sidekiq Enterprise has no backfill; its advice: process the last N hours, not only the last one. https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Ent-Periodic-Jobs.md Quartz CronTrigger default misfire = fire once now. https://www.quartz-scheduler.org/documentation/quartz-2.3.0/tutorials/tutorial-lesson-06.html
10. Time zone and DST: name the zone the schedule is read in, check the skipped and the repeated local hour. Rules differ by scheduler. crontab(5): skipped times do not run, repeated run twice https://man7.org/linux/man-pages/man5/crontab.5.html ; cron(8): for changes under 3 h, fixed-time jobs skipped by a forward jump run at once and a repeat is avoided https://man7.org/linux/man-pages/man8/cron.8.html (sources disagree: ask which cron build). Laravel: may run twice or not at all. https://laravel.com/docs/12.x/scheduling CEL `timedelta` keeps elapsed time, not local time; default zone UTC. https://docs.celeryq.dev/en/stable/userguide/periodic-tasks.html
11. Batch shapes: none, one, many, over one chunk, one bad item in the middle; check the others go on and the bad one is reported (set of shapes: synthesis). Spring Batch skip has a limit: with limit 10 the eleventh skip fails the step. https://docs.spring.io/spring-batch/reference/step/chunk-oriented-processing/configuring-skip.html
12. Long run cut by a deploy: SK gets a timeout (default 25 s) and pushes unfinished jobs back to be rerun https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Deployment.md ; an iterable job resumes from a saved cursor, and after a process crash some items may be processed again. https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Iteration.md
13. Code change between enqueue and run: enqueue with the old shape, run with the new code, and the reverse during a rolling deploy; adding or removing an argument can fail jobs. https://docs.gitlab.com/development/sidekiq/compatibility_across_updates/ Workers keep old code until restarted. https://laravel.com/docs/12.x/queues
14. Arguments are data frozen at enqueue: pass ids, not objects; SK arguments go through JSON, so symbols and dates do not survive the round trip. https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Best-Practices.md Delete or change the record before the job runs (Rails raises DeserializationError for a deleted record). https://guides.rubyonrails.org/active_job_basics.html
15. Enqueue inside a transaction: the job may run before the commit is visible, or be enqueued although it rolled back; check both. https://guides.rubyonrails.org/active_job_basics.html https://docs.celeryq.dev/en/stable/userguide/tasks.html
16. What the user sees: pending, running, succeeded, failed, canceled are told apart; a stale run can be told from a live one (last-updated time). https://learn.microsoft.com/en-us/azure/architecture/patterns/asynchronous-request-reply Also check: the screen after a final failure is not "in progress" forever (synthesis).
17. Silence must be noticed: a heartbeat check with a period and grace time alerts when the ping does not come; a start signal also catches a run that never finishes; `/fail` or a non-zero exit status signals failure. https://healthchecks.io/docs/configuring_checks/ https://healthchecks.io/docs/signaling_failures/
18. Backlog: for a queue, the age of the waiting message shows lateness; an alarm on the dead-letter queue alone arrives too late. https://aws.amazon.com/builders-library/avoiding-insurmountable-queue-backlogs/ Ask whether late work is still useful or harmful (synthesis).

## The four depths

One story, e.g. "a nightly job mails a reminder for unpaid invoices".

Quick look (read and look, run nothing with effects)
- Find the job's config: schedule and zone, retry count, timeout, overlap and missed-run policy, queue (synthesis, from practices 6-10).
- List its side effects (mail, money, outside calls, writes) and whether a second run repeats them (synthesis from https://sre.google/sre-book/distributed-periodic-scheduling/ , which splits safe-to-repeat jobs from a newsletter that is not).
- Read the last runs' status, log and dead or failed list, where the project has them: SK Retries and Dead tabs https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Error-Handling.md ; `queue:failed` https://laravel.com/docs/12.x/queues ; `schedule:list` shows next run times https://laravel.com/docs/12.x/scheduling .

Manual check (real worker, stand, own data)
- Make own data that must and must not be picked up; trigger once (practice 1); read the effects; trigger again, expect no new effect; make one item fail; read the status the user sees (synthesis from practices 1, 3, 4, 11, 16).
- Where allowed: stop the worker mid-run, restart, read the state (practice 5; synthesis).

Written test cases (someone else can run them)
- One case per rule: selected / not selected; second run; crash and rerun; each retry and the final failure; overlap; missed run; DST hour; empty, one, bad item; old-shape arguments; alert on absence. Each names how to trigger, how time is set, where the result is read, and what marker shows it ran (synthesis). SRE: whether a skip or a double is worse depends on the job, so the case states which the job must avoid. https://sre.google/sre-book/distributed-periodic-scheduling/

Autotests, and what each test mode hides
- Body called directly (SK `HardWorker.new.perform`): logic only. https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Testing.md
- Fake queue (SK fake, Laravel `Queue::fake()`, Rails `assert_enqueued_with`): proves it was pushed with these arguments, not that it works. https://laravel.com/docs/12.x/queues
- Inline or eager: runs at once in the caller. CEL: eager is "not suitable for unit tests", "only testing an emulation", with "many discrepancies". https://docs.celeryq.dev/en/stable/userguide/testing.html SK inline and fake run no server middleware by default. https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Testing.md Also hidden: serialisation in some modes, delays, retries, redelivery, transaction visibility, stale worker code (synthesis; check per framework).
- Real worker against a real broker: CEL pytest `celery_worker` fixture runs a worker thread https://docs.celeryq.dev/en/stable/userguide/testing.html ; SK `disable!` pushes to Redis https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Testing.md .
- Batch: launch the whole job against seeded tables and assert the rows (Spring `JobOperatorTestUtils`). https://docs.spring.io/spring-batch/reference/testing.html
- Durable timers: time skipping. https://docs.temporal.io/develop/python/testing-suite
- Name the mode in each result (synthesis).

## Where the expected behaviour comes from

1. The requirement or story: what the job does, how late is too late, whether a skip or a double is worse (synthesis; the skip-or-double question is raised in https://sre.google/sre-book/distributed-periodic-scheduling/ ).
2. The project's job configuration as deployed: schedule, zone, retries, timeout, overlap and missed-run settings. A per-job option overrides the class default (SK periodic options do). https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Ent-Periodic-Jobs.md
3. The framework's documented default, for the version in use, quoted as "framework default, not a stated requirement" (label: synthesis).
4. Neither says: ask the person; meanwhile report what was observed, not pass/fail (synthesis).
Note: SRE prefers skipping a launch over risking a double one for their cron service; that is their choice, not a norm for the project. https://sre.google/sre-book/distributed-periodic-scheduling/

## Positive control

All lines `synthesis` unless a URL is given.
- The job really ran: a marker it alone writes (run id, log line, status row, a changed field on own data) absent before and present after; an unchanged state with no such marker proves nothing.
- The right worker ran the new code: the marker carries the build, or the worker was restarted (stale code: https://laravel.com/docs/12.x/queues ).
- "No duplicate" means something only if the same read would show two (a counter or outbox that can hold two rows).
- The crash was really injected: the log shows the stop, and the state read in between is partial. A kill that landed after completion tests nothing.
- The injected failure was reached: the attempt count went up.
- The alert can fire: withhold one heartbeat on a test check and see the alert. https://healthchecks.io/docs/configuring_checks/
- The controlled clock reaches the job: move it to just before the due point (nothing happens), then past it (it does).

## Limits that need the person's word

All `synthesis` (these are agent safety boundaries; sources give the hazard).
- Triggering a job that sends mail or messages, charges or refunds money, or calls an outside system, unless sinks or sandboxes are shown to be in place. Hazard: a double newsletter may be impossible to undo. https://sre.google/sre-book/distributed-periodic-scheduling/
- Changing the machine clock, the schedule, retry or overlap settings, or suspending a schedule on a shared stand. Hazard: K8S starts a missed Job at once on unsuspend with no deadline. https://kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/
- Running a batch whose selection covers shared data, or emptying, retrying or deleting queued, retry or dead jobs that are not yours.
- Killing or restarting workers others use.
- Load: a huge batch on a shared stand.

## False conclusions to avoid

- "The job always runs": one story cannot show it. K8S itself: in certain circumstances two Jobs or none may be created. https://kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/
- "Never runs twice": SK makes no exactly-once guarantee. https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Best-Practices.md A second run by hand is one order of events, not all of them (synthesis).
- "Recovers from any crash": say which point and which kind of stop were tried (synthesis; kinds differ, https://docs.celeryq.dev/en/stable/userguide/tasks.html ).
- "Green in inline or eager mode = works on a worker": no. https://docs.celeryq.dev/en/stable/userguide/testing.html
- "Triggered by hand and passed = the schedule works" (synthesis).
- "No error seen = it ran" (synthesis).
- "Retries configured = failure is handled": check what follows the last retry and whether someone learns of it (synthesis).
- Honest line (synthesis): `held / broken / not measured (why) / not applicable (why)` + mode (real worker | test mode: which) + clock (real | controlled: how) + trigger (schedule | by hand) + marker read. Example: "Second run sends no second mail: held; real worker, real clock, triggered by hand; DST: not measured, the stand's clock is shared."

## Overlap with shipped pages (factory/craft; point at them, do not restate)

- test-doubles.md: "Control time through the project's own clock hook or a clock passed into the code, never by changing the machine's time."
- test-doubles.md: "the same message delivered twice, messages out of order", "a crash between the write and its acknowledgement"; "Assert the product's outcome".
- test-code.md: "Wait for an observable event, never for time: no sleep"; "Assert the returned value or the changed state."
- manual-pass.md: "A claim that something did not change or leak needs, in order: a read of the state before, the action, proof the operation completed, a read after, and a separate positive control".
- test-data.md: "A check creates and verifies its own deterministic data and cleans it up."; "Never delete broadly (a whole table, \"recent\" rows) on a shared stand."
- stand.md: "Checks that share a mutable resource (an account, a data set, a results folder) without proven isolation get one `check_group`"; "Tell the stand from the product by a second route"; missing rights go to the person ("The person owns what is beyond your rights or access").
- red-analysis.md: "Test a suspected race by moving the timing on purpose"; "Size the number of runs to the failure rate".
- New here (not found by a term grep of the six pages; synthesis): schedules, missed runs, overlap policy, retries to exhaustion, dead jobs, heartbeat, in-flight arguments across a deploy, test-mode naming for queues.

## Trail

Queries: none; no WebSearch. Pages were taken from the seed list and known doc URLs, fetched with `curl -sL`, converted to text, read by targeted grep and sections.

Fetched (HTTP 200):
- https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Best-Practices.md
- https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Testing.md
- https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Error-Handling.md
- https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Deployment.md
- https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Iteration.md
- https://raw.githubusercontent.com/wiki/sidekiq/sidekiq/Ent-Periodic-Jobs.md
- https://docs.celeryq.dev/en/stable/userguide/tasks.html
- https://docs.celeryq.dev/en/stable/userguide/testing.html
- https://docs.celeryq.dev/en/stable/userguide/periodic-tasks.html
- https://docs.celeryq.dev/en/stable/faq.html
- https://kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/
- https://raw.githubusercontent.com/kubernetes/website/main/content/en/docs/concepts/workloads/controllers/cron-jobs.md
- https://kubernetes.io/docs/reference/kubectl/generated/kubectl_create/kubectl_create_job/
- https://www.quartz-scheduler.org/documentation/quartz-2.3.0/tutorials/tutorial-lesson-05.html
- https://www.quartz-scheduler.org/documentation/quartz-2.3.0/tutorials/tutorial-lesson-06.html
- https://www.quartz-scheduler.org/documentation/quartz-2.3.0/tutorials/crontrigger.html
- https://man7.org/linux/man-pages/man5/crontab.5.html
- https://man7.org/linux/man-pages/man8/cron.8.html
- https://man7.org/linux/man-pages/man5/systemd.timer.5.html
- https://sre.google/sre-book/distributed-periodic-scheduling/
- https://sre.google/sre-book/data-processing-pipelines/
- https://aws.amazon.com/builders-library/making-retries-safe-with-idempotent-APIs/
- https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/ (redirects to builder.aws.com)
- https://aws.amazon.com/builders-library/avoiding-insurmountable-queue-backlogs/ (redirects to builder.aws.com)
- https://docs.temporal.io/develop/python/testing-suite
- https://docs.spring.io/spring-batch/reference/testing.html
- https://docs.spring.io/spring-batch/reference/step/chunk-oriented-processing/restart.html
- https://docs.spring.io/spring-batch/reference/step/chunk-oriented-processing/configuring-skip.html
- https://guides.rubyonrails.org/active_job_basics.html
- https://guides.rubyonrails.org/testing.html
- https://docs.hangfire.io/en/latest/best-practices.html
- https://docs.hangfire.io/en/latest/background-methods/performing-recurrent-tasks.html
- https://docs.hangfire.io/en/latest/background-processing/dealing-with-exceptions.html
- https://laravel.com/docs/12.x/queues
- https://laravel.com/docs/12.x/scheduling
- https://healthchecks.io/docs/monitoring_cron_jobs/
- https://healthchecks.io/docs/configuring_checks/
- https://healthchecks.io/docs/signaling_failures/
- https://docs.gitlab.com/development/sidekiq/compatibility_across_updates/
- https://learn.microsoft.com/en-us/azure/architecture/patterns/asynchronous-request-reply
- https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html

Refused or failed: none.
Second verification of a documented default: K8S missed-run rule (after downtime or unsuspend, only the most recent missed schedule starts, earlier ones do not) read in the rendered page and again in the repository markdown (raw.githubusercontent.com URL above). Same project, two renderings.

## Not done

- No talks or practitioner blogs on testing jobs beyond the vendor and SRE texts.
- No web search: newer or dissenting texts may be missed.
- Long pages read in the cited parts only, not whole.
- Cloud schedulers (EventBridge, Cloud Scheduler), Django, Go and Node queue libraries not read.
- No source fetched for the empty / one / huge batch set, or for graceful-shutdown testing as a method; tagged synthesis or framework behaviour only.
- Nothing run against a live framework; all behaviour is as documented.
