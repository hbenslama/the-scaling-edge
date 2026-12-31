# Part IV. Event-Driven Architecture

[All solutions](README.md) · [Lire en français](../corriges/04-partie-iv.md)

## P031 · Event Notification

### Exercise

**Problem.** What happens if 2,000 subscribers read the same order? Propose a remedy.

**Short answer.** The 2,000 subscribers hit the order API at the same time. Remedy: a cache in front of the API, or move to event-carried state transfer (P032).

**Explanation.** Two simple measures before changing patterns: add the version to the requested address (/orders/81?v=4), which makes the response immutable and therefore easy to cache; and spread the reads with a random delay. If almost every subscriber needs the same content, a bare notification is the wrong choice: put the state in the event.


## P032 · Event-Carried State Transfer

### Exercise

**Problem.** How do you rebuild the copy for a new subscriber?

**Short answer.** Replay it from the event log, if it keeps the history; otherwise, seed it from a snapshot of the source, then plug in the stream from the snapshot’s position.

**Explanation.** The order of operations avoids any gap: 1. subscribe and set the events aside; 2. load the snapshot; 3. apply the events set aside. The version number makes the operation safe: an event already contained in the snapshot is ignored. Taking the snapshot first and subscribing afterwards would lose what changes in between.


## P033 · Event Sourcing

### Question 1

**Problem.** Why must `Apply` contain no business rule?

**Short answer.** Apply replays history: if it made decisions, replaying an old event would give a different result depending on the code version. Decisions are made before writing the event.

**Explanation.** Example: Apply refuses a reservation beyond the capacity. In June, the rule becomes "capacity minus 10 safety seats". Replaying March's sales would refuse ten of them, already sold and paid: the computed state no longer matches reality. Reserve decides, once; Apply adds up, always.

### Question 2

**Problem.** An event was written with the wrong number of seats. How do you correct it without changing the stream?

**Short answer.** Write a correction event (seats corrected) that compensates the first one; the history keeps the error and its correction.

**Explanation.** With the entry's code, a reservation of 40 seats entered instead of 4 is corrected by a "cancelled" event of 36, with the order's reference and a reason. Changing the original event would break the copies already projected and make the explanation disappear. If the mistake affects thousands of events, write a new corrected stream and keep the old one.

### Exercise

**Problem.** Add a snapshot every 100 events and a `Load` that starts from the latest one.

**Short answer.** Save the state and the version every 100 events; Load reads the latest snapshot, then applies only the events that follow.

**Explanation.** With 250 events, the first load reads everything and records snapshots 100 and 200; the second only rereads 50. A snapshot is a cache: you must be able to delete it and get the same state back. If the shape of the state or Apply changes, throw them all away and rebuild. Measure first: reading 250 events takes a few milliseconds, the gain shows on streams of several thousand.

**Tested code:** [`p033-event-sourcing/solution_test.go`](../en/p033-event-sourcing/solution_test.go)


## P034 · CQRS

### Question 1

**Problem.** Why must the question “are there any seats left?” never read the view?

**Short answer.** The view lags behind the write: it may announce a seat already sold. The decision reads the write model, which is consistent.

**Explanation.** The view is there to show "5 seats left", which may be a second out of date without harm. The sale goes through ReserveSeats, which checks and reserves under the same lock. Between two buyers who see the last seat, only one gets it; the other receives ErrSoldOut. The interface must therefore expect this refusal and offer something else.

### Question 2

**Problem.** A projection receives versions 7, 9 then 8 of the same stream. What does this entry’s code do, and why not apply 9 right away?

**Short answer.** It applies 7, holds 9 until it receives 8, then applies 8 and 9. Applying 9 right away would produce a state that never existed.

**Explanation.** In the entry's code, Apply sets nothing aside: it returns ErrGap on version 9, and the projection resumes at the same position, so that 8 and then 9 are read in order. The effect is that of the short solution. Setting aside in memory is a variant, useful when the transport cannot go back.

### Exercise

**Problem.** Add a “sales per hour” view fed by the same events, then write the test that rebuilds it from scratch by replaying the outbox.

**Short answer.** A projection that aggregates sales events by hour; test: empty the view, replay the whole outbox, compare with the expected result.

**Explanation.** HourlySales deduces each sale from the drop in remaining seats, and follows the availability view's rules: a version already seen is ignored, a gap is refused. The test replays everything twice (nothing changes), then rebuilds a new view from position 0 and compares. The time comes from the event: with the projection's time, a rebuild would put every sale in the current hour.

**Tested code:** [`p034-cqrs/solution_test.go`](../en/p034-cqrs/solution_test.go)


## P035 · Transactional Outbox

### Question 1

**Problem.** Why is “publish then write” not a solution?

**Short answer.** If the write fails after publication, subscribers react to a fact that does not exist.

**Explanation.** The concrete case: "order paid" is published, then the database refuses the write. The customer receives tickets for an order that does not exist, and nobody can refund it. The reverse order, write then publish, loses the event if the process stops in between. Neither sequence works: a single write is needed, hence the outbox.

### Question 2

**Problem.** Two relays run with `SKIP LOCKED`. Is the order of a single order’s events guaranteed?

**Short answer.** No, unless the relays split the orders by key (one order to a single relay) or the consumers reorder by version number.

**Explanation.** How the problem unfolds: relay A takes row 1 ("paid"), relay B skips that locked row and takes row 2 ("refunded"). If B is faster, "refunded" leaves first. Common remedy: a column shard = hash(order) % N, with each relay reading only its own values. Otherwise, a single relay is often enough: measure before adding more.

### Exercise

**Problem.** Replace the simulation with PostgreSQL and this entry’s table, then kill the relay at random during a load test. Count the losses and the duplicates.

**Short answer.** The test must find zero losses and a few duplicates, which the idempotent consumer (P030) absorbs.

**Explanation.** The repository's test keeps the entry's simulated database, but kills the relay at the dangerous moment: after the broker has received the event, before the mark. Over 500 orders, it counts zero loss and exactly one duplicate per kill. With PostgreSQL, the same experiment is done by running kill -9 on the relay process; the queries to use are those printed in the entry (FOR UPDATE SKIP LOCKED).

**Tested code:** [`p035-boite-envoi/solution_test.go`](../en/p035-boite-envoi/solution_test.go)


## P036 · Change Data Capture

### Exercise

**Problem.** Translate a row change into a business event, without exposing the schema.

**Short answer.** The CDC consumer reads the row’s before and after, derives the business fact (“order canceled” when the status changes to C) and publishes that named event, with no internal column.

**Explanation.** A small translation function: table "tickets", status column going from A to C, gives "ticket.cancelled" with the number and the date. Other changes (update date, technical column) give no event. If the before image is not available, you do not know what changed: enable it in the database (REPLICA IDENTITY FULL on PostgreSQL). Version the event, not the table.


## P037 · Orchestrated Saga

### Question 1

**Problem.** What is the pivot step of a purchase at Scena, and why?

**Short answer.** Debiting the payment: before it, everything is simply canceled; after it, you move forward (issue the tickets) rather than compensate.

**Explanation.** To find the pivot, ask: from which step does cancellation become visible to the customer? Releasing a seat is not visible; refunding a charge appears on a statement and may cost fees. After the pivot, steps must therefore be replayable until they succeed: issuing a ticket can wait, but not fail for good.

### Question 2

**Problem.** The orchestrator fails after the charge and before ticket issuance. What happens on restart?

**Short answer.** It rereads the saga’s persisted state, sees the pivot step done, and resumes ticket issuance, which is idempotent.

**Explanation.** Three things are needed for this to work: state written before and after each step, a search for unfinished sagas at startup, and issuing identified by the order. One doubt remains: stopped between the charge and the state write, the orchestrator will replay the charge. Hence the idempotency key sent to the provider (P069), as shown in P068's solution.

### Exercise

**Problem.** Write the ticket exchange saga (give back a seat, take another, adjust the payment) with its compensations.

**Short answer.** Steps: reserve the new seat, release the old one, adjust the payment (charge or refund), issue the new ticket. Compensations: release the new seat; take back the old one if it is free; refund the adjustment.

**Explanation.** The code gives the old seat back last, after the payment, whereas the short solution lists it second. The reason: as long as the payment can fail, the customer must keep their seat; giving it back earlier requires a compensation that can itself fail if someone took it. The test checks both outcomes: card declined, nothing moved; card accepted, the exchange is complete.

**Tested code:** [`p037-saga-orchestree/solution_test.go`](../en/p037-saga-orchestree/solution_test.go)


## P038 · Choreographed Saga

### Exercise

**Problem.** Add loyalty to the flow. How many services do you touch?

**Short answer.** Just one: the loyalty service subscribes to “order paid.” No other service changes.

**Explanation.** The test calls Wire without touching it, then adds one line: the loyalty subscription. The order whose card is declined earns no points, with no condition to write. The downside: nobody sees the whole flow in a single file anymore. Keep the list of each event's subscribers up to date (P040) and follow one ID through the logs (P111).

**Tested code:** [`p038-saga-choregraphiee/solution_test.go`](../en/p038-saga-choregraphiee/solution_test.go)


## P039 · Partitioned Event Log

### Exercise

**Problem.** You go from 12 to 24 partitions. What happens to the order of order 81’s events?

**Short answer.** The modulo hash changes: order 81 may move to another partition. New events may be read before old ones left on the old partition: drain the consumers before the change, or reorder by version.

**Explanation.** The test counts over 1,000 orders: about half change partition, always from p to p + 12, since h mod 24 is h mod 12 or h mod 12 + 12. Safe procedure: stop the producers, let the consumers finish, increase, restart. If stopping is impossible, create a new topic with 24 partitions and switch the readers when the old one is empty.

**Tested code:** [`p039-journal-partitionne/solution_test.go`](../en/p039-journal-partitionne/solution_test.go)


## P040 · Schema Registry and Evolution

### Exercise

**Problem.** Write the check for “forward” mode.

**Short answer.** Backward mode: the new schema reads data written with the old one. Decode an old message with the new schema and check that every added field has a default value.

**Explanation.** Mind the two directions, easy to confuse. "Backward": the new reader reads old messages; this is what the entry checks and what the short solution describes. "Forward": the old reader reads new messages. The code shows that it is the same check with the roles swapped: adding a field is always allowed, removing a field without a default never is. To change both sides in any order, require both.

**Tested code:** [`p040-registre-schemas/solution_test.go`](../en/p040-registre-schemas/solution_test.go)


## Summary of part IV

### Question 1

**Problem.** Write the package saga: steps, compensations, pivot step. Orchestrated or choreographed?

**Short answer.** Reserve the ticket, reserve the lodging, reserve the shuttle, pay (pivot), confirm. Compensations: release each reservation. Orchestrated: three partners and a pivot step call for an owner.

**Explanation.** Recommended order: from the scarcest to the easiest to replace, so accommodation first, then the ticket, then the shuttle. Each reservation carries an expiry at the partner's: if the orchestrator disappears, nothing stays blocked. After the payment, a refused confirmation does not compensate itself: plan a replacement and a person to handle the case.

### Question 2

**Problem.** Where do you apply Event Sourcing, and where do you refuse it?

**Short answer.** On the package, whose history the auditors want. Not on the catalog or the profiles, where a current state is enough.

**Explanation.** The question to ask: will someone ask "how did we get here?". For a package that is changed, refunded, disputed, yes. For a hotel photo, no. The cost to accept: event versions, projections to rebuild, personal data to erase in an append-only log (encrypt it with one key per person, which you destroy).

### Question 3

**Problem.** How do you publish package events without losing any during a deployment?

**Short answer.** Transactional outbox and relay: the event lives in the database until it is published, deployment or not.

**Explanation.** Deployment is precisely the common case of loss: the process receives the stop between the write and the publication. With the outbox, the row waits for the next relay. To check: monitor the age of the oldest unpublished row, and raise an alert beyond one minute; a relay that stopped silently is the typical failure of this pattern.

### Question 4

**Problem.** Which partition key and which retention allow a two-year replay?

**Short answer.** Key: the package identifier, for ordering per package. Retention: at least two years, or replayable object archiving.

**Explanation.** Estimate the size before choosing: 100 events per package, 1 KB each, 500,000 packages a year give 50 GB a year, 100 GB for two years, which is little. At this volume, keeping two years in the log is the simplest. Object archiving becomes interesting from a few terabytes, at the cost of a slower replay.

### Project

**Problem.** Write the schemas of the five package events and their first compatible evolution.

**Short answer.** Created, ticket reserved, lodging reserved, paid, canceled; first evolution: an optional field with a default value, compatible both ways.

**Explanation.** Fields common to all five: event ID, package ID, version in the stream, date. Example of an evolution: "paid" receives currency, with EUR as the default. Check it with Backward (entry) and Forward (P040's solution) in continuous integration. An incompatible evolution, such as an amount going from number to object, requires a new event type, published alongside the old one.
