# Part I. Foundations and Decomposition

[All solutions](README.md) · [Lire en français](../corriges/01-partie-i.md)

## P001 · Horizontal Scaling

### Exercise

**Problem.** With σ = 0.05 and κ = 0, what maximum throughput can you reach, whatever the number of instances? What would it take to double it?

**Short answer.** With κ = 0, the law reduces to Amdahl’s: the gain caps at 1/σ = 20 times one instance’s throughput. To double it, you must halve the serialized share (σ = 0.025), for example by removing the global lock or the shared write.

**Explanation.** The universal law becomes X(N) = N / (1 + 0.05 × (N − 1)). At 20 instances you get 10.3 times the throughput of one; at 100, 16.8; at 1,000, 19.6. The ceiling of 20 is never reached, and half of the gain is already taken at 20 instances. To aim for 40, first find where the 5% sits: a global lock, a database sequence, a log written through a single connection.


## P002 · Stateless Service

### Question 1

**Problem.** Why does session affinity not make a service stateless?

**Short answer.** The session stays attached to one instance: if it dies or is removed, the user loses their state. The state has only been moved into the load balancer, not out of the service.

**Explanation.** The deciding test: kill an instance during a session. If the user has to log in again or loses their cart, the service has state. Affinity adds two more costs: load spreads badly, because old sessions stay on old instances, and every deployment has to wait for sessions to end.

### Question 2

**Problem.** For Scena, what do you put in the cookie, in Redis and in the database?

**Short answer.** Cookie: a short, signed token (identifier, expiry). Redis: the active session, the cart, with a lifetime. Database: everything that must survive, orders, tickets, preferences.

**Explanation.** The rule: ask what losing it costs. Losing the cookie forces a new login: acceptable. Losing Redis empties carts: annoying, but repairable. Losing a paid order is unacceptable, so it goes to the database before any answer to the customer. Put neither prices nor permissions in an unsigned cookie: the client can change it.

### Exercise

**Problem.** Make `Decode` accept the old key for 24 hours after a rotation, and write the test.

**Short answer.** Keep the current key and the old one with its retirement date. Decode first checks with the current key, then with the old one if the time is before retirement. Test: a token signed by the old key passes at H+23, fails at H+25.

**Explanation.** Rotation wraps two Codecs. The old key is only tried when the current signature is invalid: an expired session must not be retried. Signing always uses the new key, so old cookies disappear on their own. The test moves an injected clock to H+23 and then H+25; there is no real waiting.

**Tested code:** [`p002-service-sans-etat/solution_test.go`](../en/p002-service-sans-etat/solution_test.go)


## P003 · Twelve-Factor App

### Exercise

**Problem.** Classify each factor by whether it helps to scale, to deploy or to troubleshoot. Which ones help with all three?

**Short answer.** Scaling: stateless processes, concurrency, port binding. Deploying: codebase, dependencies, build-release-run, parity. Troubleshooting: logs as streams, admin processes. Config and backing services serve all three.

**Explanation.** Example with Scena. Scaling: a stateless process lets you add an instance without moving anything. Deploying: the same build goes from staging to production. Troubleshooting: logs written to standard output are collected even if the instance is gone. Configuration through the environment serves all three, because it makes an instance replaceable, a version promotable and a setting readable.


## P004 · Modular Monolith

### Question 1

**Problem.** Why is one schema per module more effective than a table naming convention?

**Short answer.** The schema is a boundary the database enforces with permissions; a naming convention stops no query from crossing.

**Explanation.** In practice: one schema and one role per module, then GRANT USAGE to the owning role only. A forbidden join fails with "permission denied for schema" at the first test, on the developer's machine. With a table prefix, the same join works and is only seen in code review, if someone notices.

### Question 2

**Problem.** Name three measurable signals that would justify moving a module out into a service.

**Short answer.** Release frequency blocked by another module; a different load profile (ten times the CPU or memory); incident rate caused by the module; a dedicated team waiting on the others.

**Explanation.** Set the threshold before measuring, otherwise every module seems worth extracting. For example: more than two releases a month delayed by another module, ten times the load of the rest, or more than half of the quarter's incidents. One signal is not enough. Start with an optimization inside the monolith and measure again.

### Exercise

**Problem.** Add a list of known exceptions to `Check` and make the test fail only on new violations.

**Short answer.** Load a list of dated exceptions from a versioned file, filter out the violations it lists, and fail the test on any other. An expired exception becomes a violation again.

**Explanation.** NewViolations compares three things: source module, target module, file. The file matters: without it, an exception granted for one file would allow any new violation between the same two modules. The date keeps the debt visible: past the deadline, the test fails again and the team must fix it or extend it explicitly, with a commit that keeps the trail.

**Tested code:** [`p004-monolithe-modulaire/solution_test.go`](../en/p004-monolithe-modulaire/solution_test.go)


## P005 · Bounded Context

### Exercise

**Problem.** List three meanings of the word “customer” at Scena. How many contexts do you deduce?

**Short answer.** The ticket buyer, the organizer who pays the platform, the account holder at support. At least three contexts: Sales, Organizer Billing, Support, each with its own model of “customer.”

**Explanation.** The sign that a split is needed: the same column changes meaning from one screen to the next. The sales customer has an email and tickets; the billing one has a VAT number and a contract; the support one has open cases. A single table would end up with dozens of null columns. The contexts exchange an identifier and events, not the table.


## P006 · Decompose by Business Capability

### Exercise

**Problem.** Run `Couplings` on your repository. Which pair exceeds 30%?

**Short answer.** The answer depends on the repository. A pair above 30% of files changed together signals a misplaced boundary: merge the two modules or move the shared responsibility.

**Explanation.** Run it over six months and leave out commits of more than 30 files (renames, dependency updates), which create false pairs. For a pair above 30%, read five commits at random. If they always concern the same rule, it is in the wrong place: move it into a single module. If they concern a shared contract, version that contract.


## P007 · Strangler Fig

### Question 1

**Problem.** Why migrate reads before writes?

**Short answer.** A wrong read is fixed by switching back; a wrong write corrupts data. Reads let you compare old and new without risk.

**Explanation.** A migrated read can be compared live, then switched off in a second with no consequence. A write forces you to choose which system is authoritative, to copy both ways during the transition and to plan how data goes back. Starting with reads also teaches you the old system's real model, which writes will require.

### Question 2

**Problem.** Billetel sends confirmation emails from a nightly batch. How do you strangle it?

**Short answer.** Have the old system publish an event per confirmed order, then have the new service send the emails; then disable that step of the nightly batch.

**Explanation.** Three steps. 1. The new service sends the email for 1% of orders, and the old job skips them thanks to a mark on the order. 2. Go up to 100%, keeping the nightly job as a safety net: it only sends what has no mark. 3. When it has sent nothing for a month, delete it. The mark prevents the double email.

### Exercise

**Problem.** Add a “shadow” mode to the facade that sends a copy of the reads to the new system and logs differing responses.

**Short answer.** The facade serves the old system, sends a copy of the request to the new one in parallel with a short timeout, compares the responses and logs the differences, without ever serving the new one’s response.

**Explanation.** Shadow answers the client first, then compares in the background. Three traps handled by the code: only reads (GET) are copied, otherwise an order would be placed twice; the copy's context outlives the request but keeps its own timeout; headers and body always come from the old system. In production, copy a share of the traffic and mask the fields that change on every call (date, ID).

**Tested code:** [`p007-figuier-etrangleur/solution_test.go`](../en/p007-figuier-etrangleur/solution_test.go)


## P008 · Anti-Corruption Layer

### Exercise

**Problem.** Billetel adds the status “P” for a ticket awaiting payment. What do you change, and where?

**Short answer.** Only the anti-corruption layer changes: its translation table receives “P” and translates it to Scena’s “awaiting payment.” The Scena domain never sees Billetel’s code.

**Explanation.** Two changes: a Pending constant in Scena's model, if the business needs it, and the "P" line in the statuses table. Without that line, the adapter already returns an explicit error rather than a wrong status: this is what reveals the new state. Add the case to the adapter's test. If Scena does not distinguish waiting, translate "P" to an existing status and note why.


## P009 · Cell-Based Architecture

### Question 1

**Problem.** With 8 cells, what share of organizers does a cell failure affect? And a router defect?

**Short answer.** A cell outage affects 1/8, or 12.5% of organizers. A router defect affects everyone: hence a minimal router, rarely changed, with a static table in cache.

**Explanation.** The number of cells sets the impact: 25% with 4, 12.5% with 8, 6.25% with 16, but each cell adds a fixed cost. The router always affects 100%. Hence its rules: no database call on the request path, a table kept in memory, and a deployment that is separate from and slower than that of the cells.

### Question 2

**Problem.** Why not automatically move the organizers of a sick cell?

**Short answer.** Moving copies state and load to a healthy cell that may fail in turn; the outage spreads. Moves are made by hand, once the cause is understood.

**Explanation.** If the cause is an organizer whose requests bring their cell down, moving them carries the outage around. If it is the hardware, the sick cell's data may not be readable, and the copy will fail. The right automatic reaction is elsewhere: stop placing newcomers there and repair the cell in place.

### Exercise

**Problem.** Implement a dedicated cell: an organizer reserved to one cell, which `Route` gives to nobody else.

**Short answer.** Add a table of fixed assignments checked before hashing, and exclude the dedicated cell from the set of cells offered to others. Test: 10,000 organizers, none lands in the dedicated cell except its owner.

**Explanation.** The code keeps two structures: the Pins table of reservations, and the entry's router, which simply does not know the reserved cells. There is no condition to forget: what the shared router ignores, it cannot assign. The test places 10,000 organizers and checks that the reserved cell receives only one.

**Tested code:** [`p009-architecture-cellulaire/solution_test.go`](../en/p009-architecture-cellulaire/solution_test.go)


## P010 · Deployment Stamps

### Exercise

**Problem.** Cell or stamp? Classify three of Scena’s needs and justify.

**Short answer.** Cell: isolate large organizers (limited outage). Stamp: Switzerland or a client that requires its data apart (regulatory requirement). Neither: internal support, which stays shared.

**Explanation.** The question that separates them: "why one more copy?". To limit an outage or absorb growth: a cell, which you fill and the customer knows nothing about. To honor a contract, a law or a region: a stamp, which the customer knows about and pays for. If the answer is "for an internal team", an access right is enough.


## Summary of part I

### Question 1

**Problem.** Which symptoms from the matrix do you recognize? Rank them by cost to the business.

**Short answer.** Everyone slowed down when large festivals open (noisy neighbor, highest cost), Swiss residency requirement (loss of the contract), attempted rewrite (project risk), monolith without boundaries (delivery speed).

**Explanation.** To rank them, put a yearly figure on each symptom: sales lost at opening (abandoned carts × average price), Swiss contract (annual amount), delivery delays (team days lost). The ranking changes from one company to the next. The point of the exercise is to have a figure in front of each line, even a rough one, before choosing a pattern.

### Question 2

**Problem.** The team proposes rewriting the whole platform in one year. What do you answer, and what plan do you propose instead?

**Short answer.** Refuse the big-bang rewrite: propose a modular monolith, then extract the modules that suffer through a strangler fig, starting with sales, with a measurement before and after each step.

**Explanation.** Three arguments for the team: for a year the old system keeps changing and the target moves away; no value is delivered before the end; the single switch concentrates all the risk on one day. Counter-proposal: tested boundaries in the first quarter, sales extracted in the second behind a facade, then a decision at each step based on measurements.

### Question 3

**Problem.** Choose a partition key for cells. What happens to cross-cutting reports?

**Short answer.** The festival identifier. Cross-cutting reports no longer read the cells: they read a warehouse fed by change data capture (P036, P049).

**Explanation.** Check three properties: the key is present in almost every request, it never changes, and the biggest festival fits into one cell. End customers cross cells: keep their account in a shared service. A cross-cell report accepts a delay of a few minutes; tell management before building it.

### Question 4

**Problem.** Does the Swiss festival justify a stamp? On what commercial terms?

**Short answer.** Yes, if the contract covers the cost of a dedicated environment and its operation: floor price, commitment period, and the same code deployed everywhere.

**Explanation.** Calculation to present: monthly cost of a complete environment, plus operations time (updates, monitoring, on-call), plus the margin. If the festival pays less, offer encryption with a key they hold, in a compliant region, before a stamp. Refuse any separate code branch: it is what costs the most after two years.

### Project

**Problem.** Write three architecture decisions (context, options, choice, consequence) that sequence this part’s patterns for Festivalia over eighteen months.

**Short answer.** Three ADRs: 1. modular monolith and tested boundaries (months 1 to 6); 2. cells per festival to isolate openings (months 6 to 12); 3. Swiss stamp for the clients who pay for it (months 12 to 18). Each with rejected options and consequences.

**Explanation.** Example of a complete ADR. Context: the opening of a big festival slows the others down. Options: a bigger database, rate limiting, cells. Choice: one cell per festival. Consequences: a router to maintain, a warehouse for reports, a fixed cost per cell. Reversal criterion: if fewer than 5% of slowdowns come from big festivals, we give up. The reversal criterion is what is most often missing.
