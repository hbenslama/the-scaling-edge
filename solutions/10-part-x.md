# Part X. Multi-Tenant SaaS

[All solutions](README.md) · [Lire en français](../corriges/10-partie-x.md)

## P091 · Silo Isolation

### Exercise

**Problem.** Compute a silo’s floor price.

**Short answer.** Cost of the dedicated infrastructure, plus operation and support, plus margin; it sets the minimum price of the silo plan.

**Explanation.** Example with the entry's €1,800 a month: half a day of operations a week at €500 a day adds €1,000, so €2,800. With a 40% margin on the selling price, the floor is 2,800 / 0.6 = €4,667 a month. Dividing by 0.6 is not multiplying by 1.4, which would only give a 29% margin. Also ask for a one-year commitment.


## P092 · Pooled Tenancy

### Exercise

**Problem.** Move a client that has grown large into a silo.

**Short answer.** Create the silo, copy its data, synchronize, switch the routing, verify, then delete its data from the pool.

**Explanation.** Detailed order: initial copy with no downtime; change capture (P036) to follow the lag; once it is a few seconds, the customer's writes are paused; check counts and sums; change in the directory (P094); resume. The pause lasts less than a minute. Keep the pool's data read-only for a few days, then delete it and record it.


## P093 · Bridge Model

### Exercise

**Problem.** Add the “files” layer.

**Short answer.** One more isolation level in the matrix, for example a storage prefix per client in the pool, a dedicated bucket for the silo.

**Explanation.** The code adds the layer and the function returning the location. The test goes through every plan in the matrix: a plan added later without a files model makes it fail. An unknown plan gets the most isolated model, as in Resolve. In the pool, the prefix alone protects nothing: the access policy must limit each token to its customer's prefix.

**Tested code:** [`p093-pont/solution_test.go`](../en/p093-pont/solution_test.go)


## P094 · Tenant-Aware Routing

### Exercise

**Problem.** Handle clients’ custom domains.

**Short answer.** A domain-to-client table, a managed certificate per domain, resolution at the entrance before routing.

**Explanation.** Verify demands proof: the owner publishes our token in a DNS record. Without it, someone could declare another person's domain. The table is exact: "lyon.attacker.example" must not give the lyon customer, a frequent mistake when taking the first word of the domain. Check the proof every week: a domain abandoned and then bought by someone else must no longer lead to the customer.

**Tested code:** [`p094-routage-tenant/solution_test.go`](../en/p094-routage-tenant/solution_test.go)


## P095 · Noisy Neighbor Mitigation

### Exercise

**Problem.** Give Pro clients two turns.

**Short answer.** In the fair scheduler, two consecutive turns for Pro clients.

**Explanation.** Weighted keeps the same customer twice in a row if its weight is 2. The test shows the resulting order: a, pro, pro, b. When a Pro customer's queue empties in the middle of its two turns, the remaining turn is lost, not carried over. The weight measures turns, not time: if a Pro export lasts ten times longer, count the seconds used.

**Tested code:** [`p095-voisin-bruyant/solution_test.go`](../en/p095-voisin-bruyant/solution_test.go)


## P096 · Tenant Context and Row-Level Security

### Question 1

**Problem.** Why is `SET app.tenant_id` without `LOCAL` dangerous with a connection pool?

**Short answer.** The setting stays on the connection returned to the pool: the next request from another client runs with the wrong tenant.

**Explanation.** Reproduce it with two requests sharing a connection: the lyon customer's request runs SET and gives the connection back; the next one, which forgets to set its customer, sees lyon's rows. With SET LOCAL or set_config(…, true), the value disappears at the end of the transaction, and the next request sees nothing. Consequence: every query must be in a transaction, even a read.

### Question 2

**Problem.** Does the Redis cache (P051) share the same guarantee? How do you get it?

**Short answer.** No: each key must be prefixed with the tenant, in the code, with a test.

**Explanation.** Put the prefix in a single function, which reads the customer from the context and refuses to invent one if it is missing. Forbid direct access to the Redis client with an architecture test (P004). Redis can also limit a user to a key pattern (ACL ~lyon:*), useful for a few large customers. Think of the other copies: CDN, search index, logs.

### Exercise

**Problem.** Write the cross-access test for every table in the pool.

**Short answer.** For each table, insert rows for two tenants, connect as the first and check that no row of the second is visible.

**Explanation.** The SQL file contains two functions, tested on PostgreSQL 16. unprotected_tables reads the database catalog and names the tables without forced RLS, without a policy or without a mandatory tenant_id: a table created tomorrow will be checked without touching the test. leaking_tables runs with the application's role and counts other customers' rows. It also reports a table with no test row, which would pass for healthy.

**SQL tested on PostgreSQL 16:** [`p096-cross-tenant.sql`](sql/p096-cross-tenant.sql)


## P097 · Service Tiers per Plan

### Exercise

**Problem.** Add a 10% margin for peaks.

**Short answer.** Size the plan’s limits at the peak multiplied by 1.1.

**Explanation.** WithMargin separates two thresholds: at 1,200 requests, the call goes through but is flagged; at 1,320, it is refused. The flag serves twice: a warning header to the customer and a list for the sales team. Do not publish the margin, otherwise it becomes the new limit. For small limits, rounding matters: 1 concurrent export becomes 2, which is double; then apply the exact limit.

**Tested code:** [`p097-niveaux-offre/solution_test.go`](../en/p097-niveaux-offre/solution_test.go)


## P098 · Automated Tenant Onboarding

### Exercise

**Problem.** Add the complete deletion of a client.

**Short answer.** A deletion saga: data, files, accounts, billing entries, with a certificate of deletion.

**Explanation.** Offboard reuses the creation's step journal: after a failure, you run it again without deleting twice. The certificate is only issued after rereading every store; in the test, the forgotten backup blocks it. Order: cut the accesses first, the data next. Backups and invoices follow legal durations: tell the customer what remains, where and until when.

**Tested code:** [`p098-embarquement/solution_test.go`](../en/p098-embarquement/solution_test.go)


## P099 · Feature Flags

### Exercise

**Problem.** Write the test that fails when a flag is past its date.

**Short answer.** Read every flag and its removal date; the test fails if a flag is past its date.

**Explanation.** Expired reports a flag the day after its date, and also a flag with no date: the most common omission. The message contains the owner, so you know whom to ask. In your repository, pass time.Now() and make the build fail. So as not to block an urgent fix, warn for two weeks first. An emergency stop flag is permanent: put it in another list.

**Tested code:** [`p099-drapeaux/solution_test.go`](../en/p099-drapeaux/solution_test.go)


## P100 · Per-Tenant Metering

### Exercise

**Problem.** Allocate storage as well as compute.

**Short answer.** Measure the volume stored per client and multiply it by the price per gigabyte-month.

**Explanation.** Shares applies its own metric to each bill. In the test, the archive only represents 10% of compute but 99% of storage: its cost goes from €100 to €2,080, and it becomes the most expensive customer. Measure storage every day and average over the month: a reading at the end of the month misses what was added and then deleted.

**Tested code:** [`p100-mesure-tenant/solution_test.go`](../en/p100-mesure-tenant/solution_test.go)


## Summary of part X

### Question 1

**Problem.** Propose the isolation matrix (P093) for the free, school and education authority plans.

**Short answer.** Free: pool. School: pool with quotas. Education authority: silo through the bridge model.

**Explanation.** Justify each cell with a risk and a price. Free: everything shared, otherwise the plan loses money. School: shared, with limits and its own encryption key if requested. Education authority: shared compute, separate database, because a public tender often requires separating the data, rarely the servers. Reread the tender before offering a full silo.

### Question 2

**Problem.** How do you add `tenant_id` and RLS to the older tables without downtime?

**Short answer.** Add the column with a default value, backfill in batches, add the constraints, enable RLS table by table.

**Explanation.** Steps on PostgreSQL: ADD COLUMN with no value (instant); the code writes tenant_id for new rows; backfill in batches of 5,000 with pauses; a CHECK … NOT VALID constraint then VALIDATE, which avoids a long lock; NOT NULL; CREATE INDEX CONCURRENTLY; RLS enabled in staging, then table by table. Do not use a real default value: a misfiled row would become invisible to its school.

### Question 3

**Problem.** What do you do with the end-of-term exports?

**Short answer.** Route them through a queue with a quota per school, at night if possible.

**Explanation.** The peak is predictable, take advantage of it: offer exports two weeks earlier, compute those of the largest schools at night, and show the expected delivery time. Read from a replica (P042) so as not to slow down grade entry, which happens on the same days. A fair queue (P095) prevents a school of 3,000 students from going before thirty small ones.

### Question 4

**Problem.** Which metrics do you measure to decide the price of the free plan?

**Short answer.** Cost per free school, conversion to the paid plan, usage.

**Explanation.** Starting formula: monthly cost per free school × average time before conversion / conversion rate = acquisition cost of a paying school. At €0.40 a month, 10 months and 5%, you get €80. Compare it with the cost of your other channels. If the free plan costs more, reduce a limit that paying schools use a lot and free ones little.

### Project

**Problem.** Write a school’s onboarding flow, step by step, with its compensations.

**Short answer.** Create the tenant, the database or schema, the admin account, the configuration, the welcome email; compensate each step on failure.

**Explanation.** Write it as P098's list of steps, each replayable. The welcome email comes last: sent too early, it leads to an empty account. On failure, resume before compensating; only undo everything if the school gives up or after 24 hours. Measure two durations: until the account is ready, and until the first grade is entered, the only one that matters to the school.
