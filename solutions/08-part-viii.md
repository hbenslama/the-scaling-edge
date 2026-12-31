# Part VIII. High Availability and Recovery

[All solutions](README.md) · [Lire en français](../corriges/08-partie-viii.md)

## P071 · Multi-AZ Redundancy

### Exercise

**Problem.** Compute the cost of 4 zones versus 3.

**Short answer.** To survive losing a zone, provision N/(N−1) times the load: 150% with 3 zones, 133% with 4. Four zones cost less overcapacity, but more cross-zone traffic.

**Explanation.** With a load of 9,000 requests per second: 3 zones need 4,500 per zone, so 13,500 in total; 4 zones, 3,000 per zone, so 12,000. The saving is 11% on compute. On the other side: one more copy of the data and billed traffic between zones. For a small load, three zones often stay cheaper. Redo the calculation with your prices.


## P072 · Multi-Region Active-Passive

### Exercise

**Problem.** Write Scena’s failover runbook.

**Short answer.** Trigger; decision; freeze writes; promote the replica; switch DNS; verify with probes; notify; and the return trip, written the same way.

**Explanation.** Each line of the runbook carries an exact command, the expected duration and what proves it succeeded. Example: "3. Freeze writes: flag set orders.readonly=true. 30 s. Proof: POST /orders answers 503." The decision has a name and a deputy. The most forgotten point: preventing the old region from resuming writes on its own when it comes back.


## P073 · Multi-Region Active-Active

### Question 1

**Problem.** Why can a concert’s seats not be written in two regions?

**Short answer.** Two regions would sell the same seat at the same time; the seat must have a single owning region.

**Explanation.** The "seat free?" check is local, in a few milliseconds, while the other region only learns of the sale after 80 ms or more. In the meantime, it sells the same seat. A CRDT saves nothing: it makes both sales converge, it cannot refuse one. So attach each concert to a region, not each buyer.

### Question 2

**Problem.** Three regions at 55% load: what happens when one is lost?

**Short answer.** The two remaining regions carry 1.65 times one region’s load, or 82.5% each: it holds, with no margin. Beyond 66% per region, you saturate.

**Explanation.** The formula: after losing one region out of N, the load becomes N / (N − 1) times the load. To stay under 80% with three regions, aim for 53% in normal times. At 55%, the threshold is slightly exceeded, and client retries come on top. Do not count on autoscaling: during a regional outage, everyone asks for machines at the same time.

### Exercise

**Problem.** Add moving a user back to their original region after the outage.

**Short answer.** Once the region is back and healthy, reassign the user to their home region at their next session, never in the middle of a purchase.

**Explanation.** Homes remembers the original region at evacuation time, which the entry's router erases. The return happens when a session opens, if the region is healthy and no purchase is in progress. A condition before declaring it healthy: its data has caught up with what was written elsewhere. Also spread the returns, otherwise they all arrive within the same minute.

**Tested code:** [`p073-actif-actif/solution_test.go`](../en/p073-actif-actif/solution_test.go)


## P074 · Geode

### Exercise

**Problem.** Classify Scena’s data: geode or home region?

**Short answer.** Geode: catalog, pages, sessions. Pinned to a region: orders, seats, payments, personal data subject to residency.

**Explanation.** Two questions are enough. Can two regions change this data at the same time without a serious conflict? Yes for a concert page or a preference: geode. No for a seat or a payment: home region. Does the law impose a location? If so, home region, whatever the first answer. A session can be in a geode if you accept logging in again after an outage.


## P075 · Tested Backups and Point-in-Time Recovery

### Exercise

**Problem.** Automate a verified weekly restore.

**Short answer.** Scheduled job: restore the latest backup into an empty environment, run check queries, measure the duration, alert on failure.

**Explanation.** Useful control queries: yesterday's number of orders compared with a figure recorded in production, date of the most recent order (it gives the real RPO), sum of one day's amounts. Also record the duration: it is your measured RTO. Then destroy the environment, which contains real personal data. The alert must also fire if the job did not run.


## P076 · Disaster Recovery Driven by RPO and RTO

### Exercise

**Problem.** Set RPO and RTO for Scena’s ten services.

**Short answer.** Payments and seats: RPO near zero, RTO 15 minutes. Accounts: RPO 5 minutes, RTO 1 hour. Search and recommendations: rebuildable, RTO 4 hours.

**Explanation.** Method: for each service, ask the business for the cost of an hour of downtime and that of an hour of lost data, then read the strategy in the entry's table. Check the dependencies: a 15-minute RTO for sales is impossible if accounts, which it needs, are at 1 hour. The slowest service sets the delay of the chain.


## P077 · Cross-Region Replication

### Exercise

**Problem.** Reconcile the orders left in Paris.

**Short answer.** List the orders written in Paris after the last replicated position, replay them in the backup region with their idempotency key, flag conflicts.

**Explanation.** Reconcile sorts into three: already replicated or redone by the customer with the same key, ignore; seat still free, replay; seat resold in the meantime, conflict for a human. The test contains one example of each and checks that a second pass does nothing. For conflicts, the customer may have paid: the answer is a refund or an upgrade, decided before the incident.

**Tested code:** [`p077-replication-interregion/solution_test.go`](../en/p077-replication-interregion/solution_test.go)


## P078 · Blast Radius Reduction

### Exercise

**Problem.** Split Scena into four cells.

**Short answer.** Four cells by hash of the organizer, a cell reserved for the large ones, releases cell by cell.

**Explanation.** Balance by measured load, not by number of organizers: ten small venues weigh less than one festival. Release first in the quietest cell, wait an hour, then go on. An outage then affects a quarter of the organizers at most. Check that no hidden shared component remains: a shared database, cache, queue or key cancels the split.


## P079 · Static Stability

### Exercise

**Problem.** List Scena’s startup dependencies.

**Short answer.** DNS, database, cache, secrets vault, configuration service. Each must be able to be missing without preventing startup: default values, last known version.

**Explanation.** For each dependency, run the trial in staging: block it, restart an instance, note the result. Many services refuse to start when the configuration store is absent, while the last version on disk would be enough. The database is a special case: the process must start and answer "not ready" (P066), rather than restart in a loop.


## P080 · Shuffle Sharding

### Exercise

**Problem.** Compute the combinations for n = 16, k = 3.

**Short answer.** C(16, 3) = 16 × 15 × 14 / 6 = 560 combinations.

**Explanation.** Interpretation: the probability that another customer receives exactly your three servers is 1 in 560. With 2,800 organizers, about 5 share all three. With 4 fixed groups of 4 servers, a sick customer would affect 700. Going to k = 4 gives 1,820 combinations, but each sick customer then damages a quarter of the fleet.


## Summary of part VIII

### Question 1

**Problem.** Translate “zero loss and zero downtime” into realistic RPO and RTO for bookings, search and reviews.

**Short answer.** Bookings: RPO a few seconds, RTO 15 minutes. Search: RPO one hour, RTO one hour. Reviews: RPO one day, RTO four hours.

**Explanation.** To have these figures accepted, show the price of each level: going from an RPO of a few seconds to zero requires synchronous replication, which slows every booking down and stops it if the other site is absent. "Zero" therefore has a cost even when all is well. Then ask: "how much are you ready to pay per year for these five seconds?"

### Question 2

**Problem.** Which topology for each of these three services? Justify by cost.

**Short answer.** Bookings: active-passive multi-region. Search: multi-AZ, rebuildable index. Reviews: multi-AZ, daily backup.

**Explanation.** Multi-zone covers most failures; the second region covers the loss of a whole region, much rarer. So you only pay for it for bookings, which bring in money. For search, the recovery plan is rebuilding the index: measure it, because a one-hour RTO with a three-hour rebuild does not hold.

### Question 3

**Problem.** An intern deletes the bookings table at 11:42 a.m. Describe the recovery, minute by minute.

**Short answer.** 11:42 a.m. alert; 11:45 a.m. writes frozen; 11:50 a.m. point-in-time restore to just before 11:42 a.m.; 12:20 p.m. verification; 12:30 p.m. replay of the bookings written in between; 12:45 p.m. reopening.

**Explanation.** Two traps. Restore alongside, never over the existing database: it contains the bookings made after 11:42, to be recovered. And replication protected nothing: the deletion reached the replica in under a second. Follow-up: remove the right to drop tables from human accounts in production, not punish the intern.

### Question 4

**Problem.** How do you protect the other clients from the travel agency?

**Short answer.** Limits and quotas per client, a dedicated cell or shuffle sharding.

**Explanation.** In order of effort: 1. a quota per customer at the gateway, one day; 2. a fair queue for long tasks (P095); 3. shuffle sharding, which requires no extra hardware; 4. a dedicated cell, if the agency pays for it. The quota protects against volume, not against a poisoned request that brings a server down: there, only isolation helps.

### Project

**Problem.** Write the year’s recovery drill plan: what, when, with which success criteria.

**Short answer.** Monthly restore, quarterly zone loss, region failover twice a year; criteria: RPO and RTO measured below the targets.

**Explanation.** Example of a year: restore on the first Tuesday of each month; loss of a zone in February, May, August and November; region failover in March and October, outside sales periods. Each drill has a different owner, so as not to depend on anyone. A drill succeeds if the targets are met without outside help; otherwise the gap becomes a dated ticket.
