# Part XII. Observability and Governance

[All solutions](README.md) · [Lire en français](../corriges/12-partie-xii.md)

## P111 · Structured and Correlated Logs

### Exercise

**Problem.** Propagate the ID in a queue’s messages.

**Short answer.** Put the ID in the message attributes and put it back into the context on the consumer side.

**Explanation.** Publish copies the context's ID into the attributes; Consume puts it back before calling the business code. The consumer's log thus carries the same request_id as the purchase three minutes earlier. Keep it out of the body: the body is a versioned contract (P040). An old message, with no attribute, gets a new ID rather than an error.

**Tested code:** [`p111-journaux/solution_test.go`](../en/p111-journaux/solution_test.go)


## P112 · Distributed Tracing

### Exercise

**Problem.** Propagate traceparent in a queue message.

**Short answer.** Put traceparent in the message attributes; the consumer creates a span linked to the parent.

**Explanation.** StartConsumer takes the trace ID and uses the producer's span as parent. A missing or damaged header starts a new trace: monitoring must never make a job fail. If a batch groups a hundred messages, it cannot have a hundred parents: OpenTelemetry provides span links for this case. Also measure the wait in the queue, often longer than the processing.

**Tested code:** [`p112-tracage/solution_test.go`](../en/p112-tracage/solution_test.go)


## P113 · RED and USE Metrics

### Exercise

**Problem.** Add a counter per status code.

**Short answer.** A counter per status code, labeled by path.

**Explanation.** Codes counts by route and by code, and ErrRate only keeps 5xx. In the test, 10% of responses are not 200, but only 1% is a service failure: mixing the two would raise an alert for every bot looking for pages. Still watch for a jump in 4xx: a badly released app suddenly sends 400s.

**Tested code:** [`p113-red-use/solution_test.go`](../en/p113-red-use/solution_test.go)


## P114 · Service Level Objectives and Error Budgets

### Question 1

**Problem.** SLO 99.5% over 30 days, 4 million requests: how many failures are allowed?

**Short answer.** 0.5% of 4 million: 20,000 failures.

**Explanation.** In time, 0.5% of 30 days is 3 h 36 min of total outage. The 20,000 failures are spent all at once or drop by drop: at 4 million requests a month, 1.5 per second on average, a complete outage uses about 5,550 failures an hour. With a 99.9% SLO, only 4,000 would remain, so 43 minutes.

### Question 2

**Problem.** Why alert on two windows rather than one?

**Short answer.** The long window proves the problem is significant; the short one checks it is still happening, which avoids paging for an incident already over.

**Explanation.** With the classic values: 1 hour and 5 minutes, at 14.4 times the allowed speed. The one-hour window alone would keep ringing for nearly an hour after the repair. The 5-minute window alone would ring for a 30-second restart. Together, the alert fires fast on a real problem and goes off within minutes of the fix.

### Exercise

**Problem.** Write the SLI and SLO of the show search page.

**Short answer.** SLI: searches that answer without error in under 500 ms, over valid searches. SLO: 99% over 30 days.

**Explanation.** Specify three points, otherwise the figure is debatable. Where to measure: at the load balancer, to count application outages too. What "valid" means: exclude 4xx and known bots. What about a search with no result: it is a technical success, to be tracked separately. Start from the current measurement: a 99% objective when you are at 96% is ignored within the first week.


## P115 · Symptom-Based Alerting

### Exercise

**Problem.** Classify your team’s ten most frequent alerts.

**Short answer.** Classify each alert: did it require immediate action? Keep symptoms as pages, turn causes into tickets.

**Explanation.** Make a table: alert, count over the month, action taken, decision. Three possible decisions: keep as a page, turn into a ticket, delete. Example: "CPU > 80%", 41 times, no action: deleted; "certificate expires in 20 days", once: ticket; "failed purchases > 2%", twice, action: kept. An alert with no action three times in a row changes category automatically.


## P116 · Synthetic Monitoring

### Exercise

**Problem.** Add a login step with a test account.

**Short answer.** A sign-in step with a flagged test account, whose password is in the vault.

**Explanation.** Login reads the password from the vault at run time; the HTTP client keeps the cookie, so the next steps are logged in. The error message gives the HTTP code, never the password, and the test checks it. Mark the test account to exclude it from statistics and emails. If login requires a second factor, do not open a wide exception: limit it to this account and these addresses.

**Tested code:** [`p116-synthetique/solution_test.go`](../en/p116-synthetique/solution_test.go)


## P117 · Runbooks and Automated Remediation

### Exercise

**Problem.** Add a limit of three fixes per day.

**Short answer.** Count the day’s fixes; beyond three, escalate.

**Explanation.** Daily only counts actions really attempted: a negative diagnosis does not use the quota. The counter starts again the next day. The limit adds information that the delay between two actions does not give: a problem fixed four times in a day is not fixed. The escalation must therefore cite the three previous runs. Keep the counter in a database if several instances run the runbook.

**Tested code:** [`p117-runbooks/solution_test.go`](../en/p117-runbooks/solution_test.go)


## P118 · External Configuration Store

### Exercise

**Problem.** Add an automatic return to the previous version if errors rise.

**Short answer.** If the error rate rises after a version, reapply the previous one automatically.

**Explanation.** Guarded compares the error rate with the one recorded at the time of the change, for ten minutes. If it rises, it goes back to the last healthy version and remembers the bad one: without this memory, the next read of the store would put it back. A rise may have another cause; the rollback is then harmless and without effect. Always tell the author of the change.

**Tested code:** [`p118-configuration/solution_test.go`](../en/p118-configuration/solution_test.go)


## P119 · Cost-Aware Architecture

### Exercise

**Problem.** Compute the cost per active client of your service.

**Short answer.** The month’s bill divided by the number of active clients that month.

**Explanation.** Define "active" before calculating: at least one order in the month, for example. With the entry's €28,700 and 52,000 active customers, you get €0.55 per customer. Follow the curve, not the value: if the number of customers rises and this cost rises too, the architecture does not scale. Separate the fixed part from the variable part before predicting.


## P120 · Architecture Decisions and Fitness Functions

### Exercise

**Problem.** Write a fitness function on image size.

**Short answer.** A test that reads the size of the images and fails above a threshold written in an ADR.

**Explanation.** CheckImages compares each image with the limit written in the ADR and accepts a waiver by name, with its own limit. The message cites the ADR: the person blocked knows where to read the reason. In continuous integration, the size comes from "docker image inspect". A useful limit can be defended: here, the startup time of a new instance during a peak, which must be measured.

**Tested code:** [`p120-adr-conformite/solution_test.go`](../en/p120-adr-conformite/solution_test.go)


## Summary of part XII

### Question 1

**Problem.** Write the SLI and SLO of the “place an order” journey. Which budget policy do you propose?

**Short answer.** SLI: orders succeeding in under 2 s, over valid orders. SLO: 99.5% over 30 days. Policy: freeze non-urgent releases when the budget is exhausted.

**Explanation.** Write the policy before the first breach, signed by engineering and product. Budget 50% used: weekly review. At 100%: only fixes and reliability work ship, until back within the objective. Exception: a named decision, one per quarter at most. Without product's signature, the freeze will be lifted at the first request.

### Question 2

**Problem.** Among the 120 alerts, which ones do you keep as pages? Give the sorting rule.

**Short answer.** Keep the customer’s symptoms (SLO, errors, latency, probe); causes become tickets.

**Explanation.** Expected result: from 120 alerts to about ten that page. For each alert kept, require a link to its runbook and an owner. Do the sorting in one meeting, then really delete the rest; an alert "temporarily" disabled comes back. Then follow one figure: the number of pages per week and the share that required an action. Aim for more than half.

### Question 3

**Problem.** Which unit cost do you track, and what are the first three actions to explain the increase?

**Short answer.** Cost per order. Actions: tag resources, shut down unneeded environments, reduce logs.

**Explanation.** Start with the untagged part: in the entry, it is 18% of the bill, and nobody can explain it. Example of analysis: usage +6%, cost +38%; if the cost per order had been stable, the rise would be 6%. The remaining 32 points come from a decision, not from growth. Look for the date when the curve changes and that day's releases.

### Question 4

**Problem.** Which three decisions do you write as ADRs first, and which one becomes a test?

**Short answer.** Language and service boundaries, database, hosting. The dependency rule becomes a test.

**Explanation.** Choose the decisions that are costly to undo, not the most recent. For the one that becomes a test, take a binary rule: "the domain does not import the infrastructure" can be checked in a second; "the code is simple" cannot. An ADR fits on one page and contains the rejected options, because the question "why not X?" will come back in a year, asked by someone else.

### Project

**Problem.** Design the synthetic journey and its quorum of regions.

**Short answer.** Journey: search, cart, test order. Three regions, quorum of two.

**Explanation.** The test order must be marked from end to end: paid with a test card, excluded from revenue, canceled automatically, and above all never prepared in the kitchen or the warehouse. Frequency: every minute for search and cart, every ten for the order. The quorum of two regions out of three rules out failures of the probe's own network.
