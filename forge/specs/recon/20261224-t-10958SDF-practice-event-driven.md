# t-10958SDF practice study: event-driven systems, one change or story

Scope: messages, queues, topics, streams, webhooks, publish/subscribe. What a tester does
for ONE story. Races/isolation, scheduled jobs and worker retries, data migrations: other
studies, seam only. The web was reachable; pages fetched 2026-12-24. Lines tagged
`synthesis` are inference, not a source claim. URL keys [..] are listed under Trail.

## Sources

Read as text of the fetched page (long pages: by search for the relevant passages).

- [outbox] "Pattern: Transactional outbox", C. Richardson, pattern text. Read all.
- [idem] "Pattern: Idempotent Consumer", same author. Read all.
- [fowler-ev] "What do you mean by Event-Driven?", M. Fowler, article. Read all.
- [fowler-nd] "Eradicating Non-Determinism in Tests", M. Fowler, article. Async section.
- [kafka-sem] Confluent "Kafka Message Delivery Guarantees", vendor doc. Read all.
- [kafka-design] Apache Kafka 4.1 design, project doc. Passages on partitions.
- [schema] Confluent Schema Registry evolution and compatibility, vendor doc. Passages.
- [kafka-tools] Confluent Kafka command tools, vendor doc. Offset reset, delete-records.
- [streams-test] Confluent "Test Kafka Streams", vendor doc. Passages.
- [sqs-alo] [sqs-vis] [sqs-dlq] [sqs-redrive] [sqs-purge] [sqs-fifo] AWS SQS guide and API.
- [eb-retry] [eb-replay] AWS EventBridge retry, archive and replay. Read all.
- [ps-once] [ps-order] [ps-dlt] [ps-seek] Google Pub/Sub docs. Passages.
- [rabbit] RabbitMQ Reliability Guide 4.4, vendor doc. Read all.
- [stripe] Stripe webhooks doc, vendor doc. Passages: retries, order, duplicates, signature.
- [pact-msg] Pact JS "Event Driven Systems" (messages), tool doc. Consumer part.
- [cloudevents] CloudEvents spec (CNCF). The `id` and `source` attributes.
- [asyncapi] AsyncAPI document introduction. Short page.
- [dlc] [imc] Enterprise Integration Patterns: Dead Letter Channel, Invalid Message Channel.
- [await] Awaitility "Timeouts and durations", tool doc. Read.
- [tc-kafka] Testcontainers Kafka module, tool doc. Read all.

## Practices worth carrying

Producer
1. Check the state change and its event as one unit, both ways: committed change -> event
   sent; rolled back or refused change -> no event. Sending inside the transaction or after
   commit without an outbox can lose or invent events. [outbox]
2. Where an outbox is used, expect the relay to publish the same message again (crash after
   publish, before marking it sent); order for one aggregate must survive the relay. [outbox]
3. Check the event reached a queue at all: an unrouted message can be dropped silently by
   design in pub/sub; RabbitMQ `mandatory` returns it, publisher confirms show the broker
   took it. [rabbit]
4. Check each event's identity: CloudEvents requires `source`+`id` unique per distinct
   event, a re-sent one MAY keep it, consumers MAY treat equal pairs as duplicates.
   [cloudevents]

Consumer
5. Deliver the same message twice and compare the outcome with once. At-least-once brokers
   do this [sqs-alo][rabbit]; a usual mechanism is a processed-ID record written in the same
   transaction as the effect. [idem]
6. Test the failure between the effect and the acknowledgement: acknowledge only after the
   work is recorded [rabbit]; position saved first loses messages on a crash, saved after
   repeats them. [kafka-sem]
7. Deliver out of order (a later state before an earlier one) unless order is promised.
   Stripe promises none and says not to order or deduplicate by `created` time (seconds,
   shared by distinct events). [stripe]
8. Check duplicates that are NOT the same message ID: one business fact may arrive as two
   Event objects (compare object id plus type) [stripe]; a redriven SQS dead letter gets a
   new messageID [sqs-redrive], so ID-only dedup treats it as new (synthesis).
9. Send a message the consumer cannot process: it is parked (invalid-message or dead-letter
   channel) after the set attempts, later messages still flow, nothing vanishes.
   [imc][dlc][sqs-dlq] RabbitMQ: reject/nack without requeue, dead-letter if configured.
   [rabbit]
10. Read the retry rule, then check it: EventBridge defaults to 24 h / 185 attempts with
    backoff and jitter and then DROPS the event unless a DLQ is set [eb-retry]; SQS
    redelivers when the visibility timeout (default 30 s) passes undeleted [sqs-vis];
    Pub/Sub's attempt count and dead-letter forwarding are approximate, best effort [ps-dlt].
11. Stop the consumer, publish, restart: the backlog is processed. Slow consumer: processing
    past the ack deadline or visibility timeout means a second delivery while the first may
    still run. [sqs-vis] (the stop/restart drill is synthesis)
12. Webhook receiver: bad signature and stale timestamp refused (Stripe libraries: 5 min
    tolerance; verification needs the raw body; a retry carries a new signature and time);
    2xx returned quickly, before slow work. [stripe]

Contract
13. Compare the event schema before and after under the registry's mode. Confluent default is
    BACKWARD (checked against the last version only; *_TRANSITIVE: all). Rollout order
    follows: BACKWARD -> consumers first; FORWARD -> producers first; FULL -> either; NONE
    -> no check at all. [schema]
14. Verify a message contract from both sides: the consumer's handler takes the expected
    message, the producer generates it; the broker is out of this test. [pact-msg] Where the
    project describes events in AsyncAPI, that document is the sender/receiver contract.
    [asyncapi]

Waiting, replay
15. Never a bare sleep: callback, or poll with a short interval and a generous deadline, and
    fail as a test timeout saying so. [fowler-nd] Name the wait and print the last state on
    timeout. [await]
16. "Did NOT happen" needs a stated window: hold the condition over a period and fail at
    once if it breaks (Awaitility `during` + fail-fast). [await] It proves only that window;
    send a marker message after it on the same ordered path and wait for the marker's effect
    to know the consumer got that far (synthesis).
17. Replay and reprocessing: replayed events are not necessarily in the original order
    (EventBridge replays by event time in one-minute intervals; marks them `replay-name`)
    [eb-replay]; handlers calling outside systems make replay hazardous [fowler-ev]; a new
    consumer must read old messages under the new schema if it rewinds. [schema]

## Delivery semantics: what is and is not promised

- At-most-once: may be lost, never redelivered. At-least-once: not lost, may repeat.
  Exactly-once: once even under failure; many claims of it ignore failed producers or
  consumers outside the system. [kafka-sem]
- Kafka: default at-least-once; idempotent producer stops duplicates from its own resends;
  exactly-once is for read-process-write between Kafka topics (transactions; consumers need
  read_committed, the default read_uncommitted shows aborted data). Writing to an external
  system needs its own coordination. These statements assume a lossless broker. [kafka-sem]
  Order is per partition, not per topic. [kafka-design]
- SQS standard: at-least-once; a visibility timeout does not guarantee a single delivery.
  [sqs-vis] FIFO: order within a message group [sqs-vis]; duplicate SENDS are suppressed
  only within a 5-minute deduplication interval [sqs-fifo]; a DLQ on a FIFO queue can break
  exact order [sqs-dlq].
- Pub/Sub exactly-once (verified twice: page text by curl and again by a second fetch):
  "only with pull subscriptions"; "only applies when subscribers connect to the service in
  the same region"; publish-side duplicates can still arrive as multiple copies. [ps-once]
- Pub/Sub ordering: opt-in, per ordering key, same publish region; a redelivered message
  brings the later ones of its key again; a dead-letter topic may break order. [ps-order]
- RabbitMQ: acks/confirms give at-least-once; without them at-most-once. The `redelivered`
  flag unset means not seen before; set means maybe seen. [rabbit]

## The four depths (one story)

All four are synthesis in their grouping; the actions carry their sources.

- A quick look: trigger the story once on the normal path; see the event published (topic,
  key, id, payload against schema) and the consumer's visible effect, waiting by poll with a
  deadline [fowler-nd]; glance at DLQ depth and consumer errors [dlc][sqs-dlq]. Says
  nothing about duplicates, order, failure or load. (synthesis)
- A manual check: the quick look plus, on a stand the tester may disturb: publish the same
  message twice [idem]; two messages in reverse order [stripe]; one malformed message and
  follow it to the dead-letter route [imc]; stop the consumer, act, restart [sqs-vis];
  rejected business action -> no event [outbox]. Webhooks: forward to a local endpoint and
  trigger sandbox events (e.g. Stripe CLI), resend one, send a bad signature. [stripe]
- Written test cases: per event, rows of precondition (broker or double, offsets/queue
  empty or filtered by own id), injected input, expected outcome with its source, deadline,
  and where to look. Rows: happy, refused action, duplicate (same id; same fact under a new
  id), out of order, poison, retry then success, retries exhausted, consumer down, old
  schema message to new consumer and new to old [schema]. (synthesis)
- Autotests: consumer handler and producer message contract tests with no broker [pact-msg];
  stream topologies with TopologyTestDriver (no running broker; wall-clock time advanced by
  hand, stream time by piping records) [streams-test]; integration against a real broker in
  a throwaway container [tc-kafka]; registry compatibility check in CI [schema]; waits by
  condition, absence by a held window [await]. A double of the broker cannot show its real
  redelivery or ordering behaviour (synthesis).

## Where the expected behaviour comes from

1. The project's own: event catalogue or AsyncAPI file [asyncapi], schema registry and its
   compatibility mode [schema], documented order, delivery, retry and dead-letter settings,
   the requirement (what a duplicate or late event must do). (order of precedence: synthesis)
2. Then the broker's documented guarantee for the configuration actually in use: queue type
   (SQS standard/FIFO), subscription type and region (Pub/Sub), ack and confirm settings
   (RabbitMQ), isolation level (Kafka). [sqs-vis][ps-once][rabbit][kafka-sem]
3. Know which pattern the event is: notification (little data, consumer calls back),
   state transfer (consumer keeps a copy), event sourcing (log is the truth): each asks a
   different check: the call-back, the copy's freshness, the rebuild. [fowler-ev] (the three
   checks: synthesis). A notification flow may be visible only in a running system, not in
   any one code file. [fowler-ev]
4. Vague wish ("reliable", "real time") with no delivery, order or time bound: ask once;
   never read the expected result off what the system does today. (synthesis)

## Positive control (all synthesis unless keyed)

- Duplicate check: show the second delivery happened (two receive log lines, attempt count,
  RabbitMQ `redelivered` flag [rabbit]) before reporting "handled once". No trace of the
  second = not measured. A publisher-side dedup (SQS FIFO [sqs-fifo], idempotent producer
  [kafka-sem]) can swallow the injected copy.
- Out of order: show the consume order was really reversed; same partition/key or not.
- Consumer stopped: show the backlog grew while stopped, then drained.
- "No event sent": first show the same listener receives an event for an allowed action.
- Dead letter: the message is found in the DLQ by its own id, not just "DLQ grew".
- Schema check: feed one knowingly incompatible change and see the check refuse it; with
  mode NONE it never refuses [schema].
- Signature check: the correctly signed request passes and the tampered one fails [stripe].

## Limits that need the person's word

All need the person's yes, naming broker, environment and queue (the rule is synthesis; the
reason for each is sourced):

- Publishing test messages into a shared or production topic or webhook: every subscriber
  receives them. (synthesis)
- Purging a queue: deletes available and in-flight messages, which cannot be retrieved;
  takes up to 60 s. [sqs-purge] Likewise deleting records from a topic. [kafka-tools]
- Replaying or redriving: events reach their consumers again [eb-replay]; redriven SQS
  messages are new messages mixed with live ones [sqs-redrive]; Pub/Sub seek replays
  acknowledged messages or purges a backlog [ps-seek].
- Resetting consumer offsets: needs the group's instances inactive; `--dry-run` is the
  default and shows the plan, `--execute` moves them. [kafka-tools] Dry run first.
- Changing a registry compatibility mode, retry or dead-letter policy; stopping a consumer
  or broker others use; taking messages off a queue others consume (also reading: an SQS
  receive hides the message and counts toward the DLQ limit [sqs-vis][sqs-dlq]).

## False conclusions to avoid (synthesis, on the sourced limits above)

- "No message is ever lost": one run saw some messages arrive. Lossless claims depend on
  durable/replicated queues, confirms and settings [rabbit][kafka-sem].
- "Exactly once": one delivery seen once. Only "a duplicate injected at X had no second
  effect".
- "Order holds": a low-volume run on one consumer and one partition is ordered by luck.
- "Idempotent": one duplicate after the first finished; not concurrent ones, not after the
  dedup record expires, not a redriven new id.
- "Nothing was published/processed": only within the window and listener used.
- "Works with the broker": it ran against a double or a topology driver.
- "Retries work": one retry seen; exhaustion and dead-letter route are separate checks.
- "Compatible": registry said yes for the last version (non-transitive) and shape only, not
  meaning.
- "Healthy" because the DLQ is empty: without a DLQ some services drop the event [eb-retry].

Honest report line: `<check>: held | broken | not measured (why) | not applicable (why);
broker: real <name, config> | double <which>; injected: <duplicate | reorder | stop | poison
| none>; observed: <evidence>; window: <deadline>`.
Example: "Duplicate delivery: held; real RabbitMQ in a container; same message published
twice, both receipts logged, one row. Order under several consumers: not measured (one
consumer on this stand)."

## Overlap with shipped pages (factory/craft; point, do not repeat)

- api-and-contract: "Messages and events: the message's schema and headers are checked like
  a body; a consumer given the same message twice, or two messages out of order ... a
  malformed message goes where the project parks such messages". Also compatible/breaking
  rules, "Contracts between services" (Pact, consumer-driven), AsyncAPI as the project's
  description.
- test-doubles: "the same database or broker in a throwaway container"; "For messages: the
  same message delivered twice, messages out of order (shipped before paid), a crash between
  the write and its acknowledgement. Assert the product's outcome"; time: "never mix a real
  sleep with a controlled clock"; "what was substituted is not tested".
- test-code: "Wait for an observable event, never for time: no sleep"; topics in the test
  body are a listed anti-pattern, a "queue client" surface object is named; "Assert a call
  when the call is the requirement (a message sent, a cache hit)".
- test-data: "A check creates and verifies its own deterministic data and cleans it up";
  its example of a named loader that "skips the loan-opened event" (direct writes publish
  nothing).
- stand: "A stand is unsafe to break until the project marks it safe ... A destructive check
  runs only on a stand so marked".
- red-analysis: intermittent failures ("The failure is intermittent; its cause is not"),
  testing a suspected race by moving timing, rerun series.
- New relative to these (by grep and reading api-and-contract and test-doubles whole):
  publish-with-state-change (outbox, no event on refusal), routing, delivery semantics,
  retry/dead-letter settings, consumer down or slow, webhooks signature, replay/offset
  limits, absence with a window. (synthesis)

## Trail

Queries (2): "microservices.io transactional outbox idempotent consumer pattern";
"Confluent Kafka message delivery semantics at-least-once exactly-once idempotent producer".
Other URLs came from the task's seed list or known doc paths, then fetched.

Fetched:
- [outbox] https://microservices.io/patterns/data/transactional-outbox.html
- [idem] https://microservices.io/patterns/communication-style/idempotent-consumer.html
- [fowler-ev] https://martinfowler.com/articles/201701-event-driven.html
- [fowler-nd] https://martinfowler.com/articles/nonDeterminism.html
- [kafka-sem] https://docs.confluent.io/kafka/design/delivery-semantics.html
- [kafka-design] https://kafka.apache.org/41/design/design/
- [schema] https://docs.confluent.io/platform/current/schema-registry/fundamentals/schema-evolution.html
- [kafka-tools] https://docs.confluent.io/kafka/operations-tools/kafka-tools.html
- [streams-test] https://docs.confluent.io/platform/current/streams/developer-guide/test-streams.html
- [sqs-alo] https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/standard-queues-at-least-once-delivery.html
- [sqs-vis] https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
- [sqs-dlq] https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html
- [sqs-redrive] https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-configure-dead-letter-queue-redrive.html
- [sqs-purge] https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_PurgeQueue.html
- [sqs-fifo] https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
- [eb-retry] https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rule-retry-policy.html
- [eb-replay] https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-archive.html
- [ps-once] https://docs.cloud.google.com/pubsub/docs/exactly-once-delivery
- [ps-order] https://docs.cloud.google.com/pubsub/docs/ordering
- [ps-dlt] https://docs.cloud.google.com/pubsub/docs/dead-letter-topics
- [ps-seek] https://docs.cloud.google.com/pubsub/docs/replay-overview
- [rabbit] https://www.rabbitmq.com/docs/reliability
- [stripe] https://docs.stripe.com/webhooks
- [pact-msg] https://docs.pact.io/implementation_guides/javascript/docs/messages
- [cloudevents] https://raw.githubusercontent.com/cloudevents/spec/main/cloudevents/spec.md
- [asyncapi] https://www.asyncapi.com/docs/concepts/asyncapi-document
- [dlc] https://www.enterpriseintegrationpatterns.com/patterns/messaging/DeadLetterChannel.html
- [imc] https://www.enterpriseintegrationpatterns.com/patterns/messaging/InvalidMessageChannel.html
- [await] https://www.awaitility.org/docs/usage/timeouts/
- [tc-kafka] https://java.testcontainers.org/modules/kafka/
Also fetched, not cited: docs.pact.io/getting_started/how_pact_works; EIP IdempotentReceiver;
docs.confluent.io/kafka/design/consumer-design.html.

Refused or failed:
- https://github.com/awaitility/awaitility/wiki/Usage : HTTP 403; replaced by [await].
- raw.githubusercontent.com/wiki/awaitility/awaitility/Usage.md : "page has moved"; same.
- https://kafka.apache.org/documentation/ : near-empty body; replaced by [kafka-design].
- Two guessed SQS URLs (sqs-dead-letter-queue-redrive.html, using-purge-queue.html):
  redirected to the guide root; replaced by [sqs-redrive], [sqs-purge].

## Not done

- No source fetched on webhooks from the SENDER side (testing one's own webhook emitter),
  nor on stream windowing/late data beyond [streams-test].
- Azure Service Bus, NATS, MQTT, Kinesis docs not read; Kafka consumer-group rebalance not
  studied (seam with concurrency).
- No source found or sought that states the four depths, or the person's-word rule as such.
- Kafka dead-letter handling read only as the Connect mention in [dlc].
- Seams left to siblings: concurrent duplicates and races, job retries, event schema
  migration of stored events.
