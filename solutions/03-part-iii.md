# Part III. Asynchronous Messaging

[All solutions](README.md) · [Lire en français](../corriges/03-partie-iii.md)

## P021 · Message Queue

### Exercise

**Problem.** Add a method that extends a message’s invisibility during long processing.

**Short answer.** An Extend(id, duration) method that pushes back the invisibility deadline if the message is still held by the same consumer; the consumer calls it periodically during processing.

**Explanation.** Extend asks for the delivery number received in addition to the ID. Without it, a stuck consumer that wakes up would extend a message already redelivered to another. Extend when a third of the time is left, not at the last second, and set a maximum total duration: otherwise a looping job would keep its message hidden forever. SQS offers the same operation with ChangeMessageVisibility.

**Tested code:** [`p021-file-de-messages/solution_test.go`](../en/p021-file-de-messages/solution_test.go)


## P022 · Publish-Subscribe

### Question 1

**Problem.** What is the difference between “order paid” and “send the tickets” as a message?

**Short answer.** “Order paid” describes a fact; each subscriber decides what to do with it. “Send the tickets” is a command addressed to a recipient: the producer depends on it.

**Explanation.** The test: add a subscriber and see who has to change. With a fact, loyalty subscribes and the producer knows nothing about it. With an order, the producer must send a second message. Orders keep their place when a single recipient must act and answer: charging a card, for example. Name facts in the past tense, orders in the imperative.

### Question 2

**Problem.** The CRM is down for a day. What happens to it, and to the other subscribers?

**Short answer.** With a durable queue per subscription, the CRM’s messages pile up and are delivered when it comes back; the other subscribers notice nothing. With an in-memory channel, they are lost.

**Explanation.** Check two settings: the queue's retention (4 days by default on SQS, 14 at most) and the CRM's ability to absorb the backlog. One day at 10 messages per second is 864,000 messages; if it processes 20 per second, it needs a full day to catch up, since new ones keep arriving.

### Exercise

**Problem.** Replace each subscription’s channel with a P021 queue, with acknowledgment and redelivery.

**Short answer.** Each subscription has a P021 queue: publishing writes to each queue; each subscriber receives, processes, acknowledges; without an ack by the deadline, the message becomes visible again.

**Explanation.** Durable copies each event into every subscriber's queue. The test shows the independence: email acknowledges and its queue empties, while the CRM, which died before acknowledging, receives the same event again after the deadline. Direct consequence: each subscriber must be idempotent (P030), because it will sometimes see the same fact twice.

**Tested code:** [`p022-publication-abonnement/solution_test.go`](../en/p022-publication-abonnement/solution_test.go)


## P023 · Competing Consumers

### Exercise

**Problem.** The database only accepts 500 writes per second. How many consumers, at most?

**Short answer.** At most 500 divided by one consumer’s write rate; at 50 writes per second each, 10, and rather 7 to keep a 30% margin.

**Explanation.** The full calculation: if a write takes 20 ms, one consumer makes 50 per second, so 500 / 50 = 10 at most. With a 30% margin, 7. Beyond that, adding consumers does not drain the queue faster: the database slows down, each write takes longer and visibility timeouts expire. To go faster, write in batches before adding consumers.


## P024 · Queue-Based Load Leveling

### Question 1

**Problem.** A spike of 3,000 messages per second lasts 5 minutes, output is 1,000. What depth, and how long to drain?

**Short answer.** The queue grows by 2,000 messages per second for 300 s: 600,000 messages. After the peak, if arrivals drop to zero, it takes 600 s, ten minutes, to drain; longer if normal traffic continues.

**Explanation.** If 400 messages per second keep arriving after the peak, the queue only drains by 600 per second: 1,000 seconds, almost 17 minutes. The last message of the peak also waits about ten minutes. Compare this wait with the promise made to the customer: ten minutes suit an email, not a purchase confirmation.

### Question 2

**Problem.** Why does the waiting room hand out a token rather than let the request through?

**Short answer.** The token holds the place without keeping a connection open, survives a page reload, and makes it possible to announce a wait time.

**Explanation.** A connection held open costs memory and drops at the first network change: the person then loses their place. The token must be signed, carry the number and the event, and expire, otherwise it gets resold or replayed. The page asks "where am I?" every few seconds, a short answer that is easy to cache.

### Exercise

**Problem.** Add to `Room` a wait estimate based on the rate of the last 5 minutes.

**Short answer.** Count departures over a 5-minute sliding window; estimated wait = position in the queue divided by the measured rate; display a range.

**Explanation.** Meter counts admissions in five one-minute slots and resets them as time goes by. With 500 admissions in five minutes and 200 people ahead, the wait is two minutes. When nothing has been measured, Estimate returns false: show "calculating" rather than zero. On screen, round up: a wait shorter than announced upsets nobody.

**Tested code:** [`p024-lissage-charge/solution_test.go`](../en/p024-lissage-charge/solution_test.go)


## P025 · Priority Queue

### Exercise

**Problem.** Add a “critical” level for password resets.

**Short answer.** A fourth priority queue, served before the others, with a quota so the other levels are not starved.

**Explanation.** The entry's code has two queues; ThreeLevels adds a third in front. A blocked password reset prevents everything else, hence its place. But a queue that always goes first is a risk: an attack on "forgot password" would stop the tickets. Burst therefore limits the critical messages served in a row. The test checks the exact order.

**Tested code:** [`p025-file-prioritaire/solution_test.go`](../en/p025-file-prioritaire/solution_test.go)


## P026 · Claim Check

### Exercise

**Problem.** Choose the object retention period for a queue with 4-day retention.

**Short answer.** Longer than the queue’s retention, for example 7 days: a message replayed on day 4 must still find its object. A lifecycle rule deletes the objects afterward.

**Explanation.** Add up the delays: 4 days of retention, plus the message's life in the dead letter queue (often 14 days), plus the time to fix and replay. So if you use a dead letter queue, 7 days are not enough: take 21 or 30. Storage costs little; a claim ticket that no longer finds its object is lost.


## P027 · Pipes and Filters

### Exercise

**Problem.** Add a watermarking stage without changing the others.

**Short answer.** A new filter that reads the image, applies the watermark and writes the output, inserted into the chain’s list of stages: no other stage changes.

**Explanation.** The test shows that the only line added is the one plugging the stage between resizing and storing. Order matters: applying the watermark before resizing would distort it. Give this stage its own number of workers, based on its duration, otherwise it becomes the bottleneck of the whole pipeline.

**Tested code:** [`p027-tuyaux-filtres/solution_test.go`](../en/p027-tuyaux-filtres/solution_test.go)


## P028 · Asynchronous Request-Reply

### Exercise

**Problem.** Add cancellation of an export in progress.

**Short answer.** A “canceled” status in the status resource; the worker checks the status between two batches and stops cleanly; DELETE on the resource triggers the cancellation.

**Explanation.** Each export gets a cancelable context, checked between two batches: the current batch finishes, so no file is cut in the middle. DELETE answers 202 right away, without waiting for the stop, and has no effect when repeated. Also plan to clean up the partial file, and a "canceled" state distinct from "failed" for display.

**Tested code:** [`p028-requete-asynchrone/solution_test.go`](../en/p028-requete-asynchrone/solution_test.go)


## P029 · Dead Letter Queue

### Exercise

**Problem.** Add jitter to the backoff. Why is it useful?

**Short answer.** Base backoff multiplied by a random factor between 0.5 and 1.5. Without jitter, messages that fail at the same time come back at the same time and recreate the peak.

**Explanation.** Jittered multiplies the backoff by a draw between 0.5 and 1.5. The test makes a thousand messages fail at the same instant: without jitter, they would all come back within the same half second; with it, no half second receives more than 200. The average backoff does not change, only the spread increases.

**Tested code:** [`p029-messages-en-echec/solution_test.go`](../en/p029-messages-en-echec/solution_test.go)


## P030 · Idempotent Consumer

### Question 1

**Problem.** Name three ways the same message can be delivered twice.

**Short answer.** The producer retries after a timeout even though the write had succeeded; the consumer processes and then crashes before the ack; the queue delivers at least once by design.

**Explanation.** Other cases seen in production: a job longer than the visibility timeout, a replay started by hand from the dead letter queue, a consumer restart during a partition rebalance. The practical conclusion: do not try to prevent duplicates, make them harmless.

### Question 2

**Problem.** Why must the record be in the same transaction as the effect?

**Short answer.** Otherwise, the effect can be applied without the record (duplicate on the next delivery) or the record written without the effect (lost message).

**Explanation.** Take the crash at the worst moment, between the two writes. Trace written first, then crash: the message comes back, is ignored, and the card is never debited. Effect first, then crash: the card is debited twice. With a single transaction, there is no in-between. If the effect is an external call, you need an idempotency key on the recipient's side (P069).

### Exercise

**Problem.** Replace the in-memory storage of `Store` with PostgreSQL using `ON CONFLICT DO NOTHING`, and write the concurrency test.

**Short answer.** Table processed(id primary key); in the effect’s transaction, INSERT … ON CONFLICT DO NOTHING; if no row is inserted, do not apply. Test: 20 goroutines deliver the same message, a single effect.

**Explanation.** The debit function groups the trace and the effect. INSERT … ON CONFLICT DO NOTHING makes concurrent transactions on the same key wait: when the first one commits, the others see the duplicate. On PostgreSQL 16, 20 connections deliver the same message: a single debit, balance from 10,000 to 6,050. If the debit is refused (insufficient balance), the trace is rolled back with it and the message can be replayed.

**SQL tested on PostgreSQL 16:** [`p030-idempotence.sql`](sql/p030-idempotence.sql)


## Summary of part III

### Question 1

**Problem.** Which calls move out of the purchase request, and in what form: queue, topic, asynchronous request?

**Short answer.** Ticket issuance: work queue. SMS and analytics tool: publish on a topic. Partner agency: asynchronous request with a claim check (P028), since it answers in 20 seconds.

**Explanation.** The question for each call: does the buyer need the result to leave the page? The payment, yes: it stays in the request. The ticket, the SMS, analytics and the agency, no. After the change, the response only depends on the database and the payment. Measure before and after: that figure justifies the work.

### Question 2

**Problem.** Explain the duplicate text messages and propose the fix, with the chosen ID.

**Short answer.** The SMS service received the same message twice (retry without idempotency). Key: the order identifier plus the message type, kept in the record table.

**Explanation.** Why the message type is in the key: the same order sends a confirmation SMS, then perhaps a reminder. With the order ID alone, the reminder would be taken for a duplicate and dropped. Do not use the queue's message ID: a producer that retries creates a new one, and the protection becomes useless.

### Question 3

**Problem.** What happened to the 2,000 tickets? Design the dead letter queue and the replay tool.

**Short answer.** They failed with no dead-letter queue, so they were lost. A dead-letter queue with the reason, an alert on its depth, a batch replay tool that reinjects after the fix.

**Explanation.** For the 2,000 lost ones: compare paid orders with issued tickets, and reissue the difference, with an idempotency key so as not to double those already sent. For the future, the replay tool must filter by reason, process ten messages first, then the rest, and record who replayed what. The alert fires on the first message, not the hundredth.

### Question 4

**Problem.** The agency only handles 50 requests per second. How long to drain a spike of 600 bookings per second lasting 2 minutes?

**Short answer.** The queue receives 550 more messages per second for 120 s: 66,000 waiting. At 50 per second, about 22 minutes to drain after the peak.

**Explanation.** The last buyer of the peak therefore waits about 22 minutes, 24 from the start of the peak. Three levers: tell the buyer that the agency will confirm by email, group the bookings if the agency's API accepts batches, or negotiate a higher limit for openings. Speeding up the output without its agreement would only bring the agency down.

### Project

**Problem.** Draw the complete purchase flow with patterns P021 to P030, then list the metrics and alerts for each queue.

**Short answer.** Purchase, outbox, “order paid” topic, ticket, SMS, analytics and agency queues. Per queue: depth, age of the oldest message, rate, failure rate, dead-letter queue size; alerts on age and on the dead-letter queue.

**Explanation.** For each queue, write the alert in time, not in number: "oldest message > 5 minutes" keeps its meaning at 10 or 1,000 messages per second. Set it from the promise: 1 minute for the ticket, 10 for the SMS, 1 hour for analytics. The final test: cut the agency for ten minutes; buyers must notice nothing.
