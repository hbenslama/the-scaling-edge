# Part XI. Compute, Deployment and Platform

[All solutions](README.md) · [Lire en français](../corriges/11-partie-xi.md)

## P101 · Container Orchestration

### Exercise

**Problem.** Spread the replicas across three zones.

**Short answer.** A zone spread rule (topologySpreadConstraints) with a maximum skew of 1.

**Explanation.** The code places each replica in the least filled zone. The test shows the choice to make when a zone is full: here, place elsewhere (whenUnsatisfiable: ScheduleAnyway). With DoNotSchedule, the replica would stay pending: balance is guaranteed, capacity is not. Kubernetes only balances at placement time; after a zone is lost and comes back, a redeployment is needed to restore the balance.

**Tested code:** [`p101-conteneurs/solution_test.go`](../en/p101-conteneurs/solution_test.go)


## P102 · Serverless Functions

### Exercise

**Problem.** Redo the calculation with 1 GB and 50 ms.

**Short answer.** 1 GB and 50 ms give 0.05 GB-s per request: $0.20 + $0.83 = $1.03 per million requests. Break-even with two $60 servers moves to about 58 million requests a month.

**Explanation.** Calculation: 1 GB × 0.05 s = 0.05 GB-seconds per request, × 1 million = 50,000 GB-s, × $0.0000166667 = $0.83. Plus $0.20 of requests: $1.03. Then 60 / 1.03 = 58 million. Compared with the entry (break-even at 32 million), halving the duration almost doubled the threshold. Optimizing execution time is therefore the first lever. These prices are assumptions: replace them.


## P103 · Reactive and Predictive Autoscaling

### Question 1

**Problem.** 40 instances at 85% CPU, target 60%: how many do you need?

**Short answer.** 40 × 0.85 / 0.6 = 56.7, rounded up to 57 instances.

**Explanation.** Check: 57 instances carry the same load (40 × 85% = 34 full instances), so 34 / 57 = 59.6%, below the target. Always round up. This formula assumes that the load spreads and that CPU is really the limit: if the API waits for the database, going to 57 instances adds connections and makes the problem worse.

### Question 2

**Problem.** Why can an upstream outage cause saturation when the service comes back?

**Short answer.** The outage lowers traffic; autoscaling removes instances; on return, the queue and the retries land on reduced capacity.

**Explanation.** Countermeasures: a minimum computed from the hour's usual traffic, not from the moment; a slow scale-down, over 10 to 15 minutes; and the rule "do not scale down if the error rate is abnormal". On the client side, jitter and the retry budget (P062) spread the return. Replay the incident: cut the upstream for 20 minutes in staging and watch the recovery.

### Exercise

**Problem.** Add a queue length metric to the decisions.

**Short answer.** Add a queue-based calculation: instances = waiting messages / (rate per instance × target delay), and take the maximum with the CPU recommendation.

**Explanation.** The test shows why CPU is not enough: consumers waiting on a third party are at 20% CPU with 9,000 messages behind. Take the maximum of the two signals, bounded by a ceiling that protects the database. Use the age of the oldest message rather than the count if jobs have very different durations.

**Tested code:** [`p103-autoscaling/solution_test.go`](../en/p103-autoscaling/solution_test.go)


## P104 · Sidecar

### Exercise

**Problem.** Add a per-path latency metric to the sidecar.

**Short answer.** Measure the duration of each request and add it to a histogram per path.

**Explanation.** Latency puts durations into buckets, which makes it possible to add up the measurements of several instances; an average or a 99th percentile computed locally does not add up. The important point is template: 500 different tickets make a single series, /tickets/{id}. Without it, each ID creates a series and the monitoring bill explodes.

**Tested code:** [`p104-sidecar/solution_test.go`](../en/p104-sidecar/solution_test.go)


## P105 · Ambassador

### Exercise

**Problem.** Add a circuit breaker (P063) per replica.

**Short answer.** A circuit breaker per replica: an open replica is skipped by round robin.

**Explanation.** Pick skips the replicas set aside, Report counts three failures in a row before setting one aside for ten seconds. In the test, the sick replica only receives 3 calls out of 90. When all are set aside, the failure is immediate. Beware of a shared cause: if every replica fails because of a database, setting them all aside does not help; some proxies keep half in service for this reason.

**Tested code:** [`p105-ambassadeur/solution_test.go`](../en/p105-ambassadeur/solution_test.go)


## P106 · Infrastructure as Code

### Exercise

**Problem.** Add a protection that blocks any database deletion.

**Short answer.** Reject a plan that contains a database deletion, unless there is a written exception.

**Explanation.** Protect reads the plan and refuses any "delete db/…" line without a named waiver. The frequent case is not an intended deletion but a rename: the tool sees it as a deletion followed by a creation. Add two independent protections: deletion_protection at the provider and prevent_destroy in the code. The pipeline rule alone can be bypassed by a manual apply.

**Tested code:** [`p106-iac/solution_test.go`](../en/p106-iac/solution_test.go)


## P107 · Immutable Infrastructure

### Exercise

**Problem.** Limit Roll to one instance out of service at a time.

**Short answer.** A batch of one instance at a time: launch the new one, wait for health, retire the old one.

**Explanation.** Roll already takes the batch size. Capacity replays the plan and shows what you pay: with a batch of 1, four instances stay in service and only one is added; with a batch of 4, the service holds too, but four more machines are needed. Since the new one is launched before the old one leaves, no instance is missing. If room is limited, reverse the order, and capacity drops by one.

**Tested code:** [`p107-immuable/solution_test.go`](../en/p107-immuable/solution_test.go)


## P108 · Blue-Green Deployment

### Exercise

**Problem.** Add a partial switch at 10%, then 100%.

**Short answer.** A weight per environment in the router, 10% then 100%.

**Explanation.** Weighted chooses from the user's hash: the same person stays in the same environment throughout the trial. The test checks two identical passes at 10%, then 100%, then back to 0. At 10%, both versions write to the database at the same time: the schema must suit both. At this point it is already a canary (P109); add a judge to it.

**Tested code:** [`p108-bleu-vert/solution_test.go`](../en/p108-bleu-vert/solution_test.go)


## P109 · Canary Release

### Exercise

**Problem.** Add a minimum step duration of 30 minutes.

**Short answer.** A minimum duration per step: do not judge before 30 minutes.

**Explanation.** Step distinguishes three verdicts. A failure stops right away, even after five minutes; a good result waits thirty minutes; a sample too small waits, even after two hours. The minimum duration is there to see what takes time to appear: a memory leak, a cold cache, a job launched every quarter of an hour. Set a maximum duration, otherwise a step without traffic lasts forever.

**Tested code:** [`p109-canari/solution_test.go`](../en/p109-canari/solution_test.go)


## P110 · GitOps

### Exercise

**Problem.** Add an alert if syncing is suspended for more than an hour.

**Short answer.** Alert if syncing has been suspended for more than an hour.

**Explanation.** SuspendedTooLong lists each application with how long it has been suspended. In the meantime, a merged fix does not reach production and nobody sees it. The message must name who suspended it and why: require a reason when switching off. With Argo CD, the same alert is written from the sync state exported in the metrics.

**Tested code:** [`p110-gitops/solution_test.go`](../en/p110-gitops/solution_test.go)


## Summary of part XI

### Question 1

**Problem.** Which metric and which target do you choose for the API’s autoscaling? What do you forecast?

**Short answer.** Requests per instance, target at 60%. Forecast of peak hours, minimum per zone.

**Explanation.** Why not CPU: an API waiting for a bank or a database has low CPU and waiting customers. First measure how many requests per second one instance holds within the latency objective, 200 for example, then aim for 120. The forecast comes from the history of the same hour in past weeks, plus known events: payday, tax deadline.

### Question 2

**Problem.** The invoices: functions, containers or servers? Justify with a calculation.

**Short answer.** Invoices are only used one night a month: functions, or containers as a scheduled job, rather than two servers paid for all year.

**Explanation.** Example calculation: 200,000 invoices, 2 seconds and 1 GB each, so 400,000 GB-seconds, about $6.70 a month at the entry's price. Two permanent servers cost $60. Scheduled containers suit better if an invoice exceeds a function's maximum duration or needs a heavy library. Check the database: a thousand functions in parallel open a thousand connections.

### Question 3

**Problem.** In what order do you introduce infrastructure as code, immutable images and GitOps?

**Short answer.** Infrastructure as code, then immutable images, then GitOps.

**Explanation.** Each step makes the next one possible: without described infrastructure, you do not know what to rebuild; without immutable images, GitOps would synchronize servers modified by hand. A step is done when: 1. a complete environment can be recreated with one command; 2. nobody connects over SSH anymore; 3. a change made by hand disappears on its own. Allow a quarter per step.

### Question 4

**Problem.** Blue-green or canary for the API? What do you do about migrations?

**Short answer.** Canary, with multi-step compatible migrations.

**Explanation.** Example of renaming a column: add the new one; write to both; copy the old content; read the new one; stop writing the old one; drop it. One release per step, each reversible. Blue-green requires the same discipline, because rolling back must work after the switch. It remains preferable if traffic is too low to judge a canary.

### Project

**Problem.** Write the canary’s stop thresholds and the emergency path through the repository.

**Short answer.** Stop if errors exceed those of the version in service by 0.5 points or if p99 rises by 20%. Emergency path: fast-track merge in the repository, review afterward.

**Explanation.** With the entry's numbers: version in service at 0.3% errors, stop above 0.8%; p99 at 200 ms, stop above 240 ms; at least 500 requests before judging. Emergency path: an "urgent" label on the merge request, a single reviewer, fast tests only, a five-minute canary. The canary stays: a fix made under pressure is the riskiest one.
