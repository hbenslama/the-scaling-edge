# Part V. Data at Scale

[All solutions](README.md) · [Lire en français](../corriges/05-partie-v.md)

## P041 · Database per Service

### Exercise

**Problem.** The accounting report joins orders and payments. Propose two solutions.

**Short answer.** Composition through APIs, for a one-off report; or a copy of both databases into a warehouse through change data capture (P036, P049), for a regular report.

**Explanation.** The criterion is volume and frequency. Composing a 200-line report through APIs once a month is simple and always up to date. For 2 million rows every night, the API would be brought to its knees: use the warehouse. In both cases, accounting never reads other services' tables: it reads a contract, the API or the warehouse's schema.


## P042 · Read Replicas

### Exercise

**Problem.** How do you know when the user last wrote, with no server state?

**Short answer.** After each write, return to the client a token carrying the log position; it sends it back on reads, and you read from a replica past that position, otherwise from the primary.

**Explanation.** With PostgreSQL: after the write, read pg_current_wal_lsn() and return it in a signed cookie. On read, compare it with the replica's pg_last_wal_replay_lsn(); if it lags, read from the primary. Sign the token: an invented position would send all the traffic to the primary. Simpler variant: a cookie "wrote at such a time", and reads on the primary for 5 seconds.


## P043 · Sharding

### Question 1

**Problem.** Why 480 rather than 512 logical partitions?

**Short answer.** 480 divides by 2, 3, 4, 5, 6, 8, 10, 12, 15, 16…: distribution stays even with many server counts; 512 only with powers of two.

**Explanation.** With 512 partitions on 6 hosts, you get 85 or 86 partitions each: the gap is small. With 5 hosts, then 10, 480 stays exact (96 then 48). The real constraint is elsewhere: this number is hard to change afterwards, so it must be far above the number of hosts you will ever have, without being so large that each partition becomes tiny.

### Question 2

**Problem.** An end customer wants to see all their tickets, across all organizers. How do you serve them?

**Short answer.** An index table per end customer (P047), or a view fed by events, rather than a query across all partitions.

**Explanation.** Compared cost: a query over 480 partitions waits for the slowest and fails if a single one is down; the index table reads one row, then two or three partitions. In both cases the data arrives with a slight delay: after a purchase, show the order the customer has just placed from the purchase response, without waiting for the index.

### Exercise

**Problem.** Write a router that sends a keyless query to every partition in parallel and merges the results, with an overall timeout.

**Short answer.** One goroutine per partition, a context with a global timeout, a sorted merge of the results; a late partition is reported as missing rather than waited for.

**Explanation.** Scatter gives its goroutines a buffered channel: a slow partition leaves nobody blocked after the response. It returns two lists, the rows and the missing partitions. The caller decides: a search engine shows what it has, an accounting report refuses a partial result. Keep this router for admin screens; on a customer page, its cost follows the number of partitions.

**Tested code:** [`p043-partitionnement-horizontal/solution_test.go`](../en/p043-partitionnement-horizontal/solution_test.go)


## P044 · Vertical and Functional Partitioning

### Exercise

**Problem.** Split Scena’s customers table. Justify your choice.

**Short answer.** Identity and sign-in (frequent reads); profile and preferences; billing data, rare and sensitive, kept apart and encrypted.

**Explanation.** Look at the real queries before cutting: login reads three columns, thousands of times a minute; the profile page reads twenty, rarely. The split also brings a security gain: only the billing service gets the right to read the third table. Keep the same ID everywhere, and a single transaction to create a customer.


## P045 · Polyglot Persistence

### Exercise

**Problem.** Add ranking by number of words found.

**Short answer.** Count, for each document, how many words of the query it contains, and sort by that number, then by date.

**Explanation.** Ranked also changes the selection rule: Search requires every word, Ranked accepts those containing at least one and puts the most complete first. A word repeated in the query counts once. On a tie, the code sorts by ID so that two calls give the same order; replace that criterion with the concert's date if your index keeps it.

**Tested code:** [`p045-persistance-polyglotte/solution_test.go`](../en/p045-persistance-polyglotte/solution_test.go)


## P046 · Materialized View

### Exercise

**Problem.** Add refunds to the view. What happens to idempotency?

**Short answer.** A refund event decrements the total. Idempotency is on the event identifier: a replayed refund must not decrement twice.

**Explanation.** The trap is to use the sale's ID for the refund: it is already in seen, so the refund would be ignored. Two partial refunds of the same order need two IDs. The test replays the first three times and applies the second once. The number of orders does not go down: a refunded order did exist.

**Tested code:** [`p046-vue-materialisee/solution_test.go`](../en/p046-vue-materialisee/solution_test.go)


## P047 · Index Table

### Exercise

**Problem.** Handle a customer changing their e-mail.

**Short answer.** In the same transaction, delete the old email’s entry and create the new one’s; a periodic check repairs any gaps.

**Explanation.** Rename merges when the new address already has orders, ignores a change of case and has no effect when replayed. Before calling it, the address must be verified with a link sent to the new mailbox; otherwise anyone can collect someone else's tickets. A better index key avoids the problem: a stable customer ID, with email as a mere attribute.

**Tested code:** [`p047-table-index/solution_test.go`](../en/p047-table-index/solution_test.go)


## P048 · Valet Key

### Exercise

**Problem.** Add a signed maximum size.

**Short answer.** Add the maximum size to the URL’s signed parameters; the storage refuses a larger upload.

**Explanation.** The size is part of the signature: changing it in the URL invalidates everything. CheckUpload checks the signature first, then the date, then the size, and refuses an upload with no announced size. On the provider side: S3 allows it with a POST policy (content-length-range), not with a simple signed PUT URL; check what your storage actually enforces.

**Tested code:** [`p048-cle-valet/solution_test.go`](../en/p048-cle-valet/solution_test.go)


## P049 · Separating OLTP and OLAP

### Exercise

**Problem.** Add revenue by month. Which column must be copied?

**Short answer.** The order month, computed and copied into the warehouse at load time, to group without recomputing.

**Explanation.** The month depends on the time zone: a sale on January 31 at 23:30 UTC is in February in Paris, and the test checks it. So set the report's time zone once, at load time, rather than in every query. The column only holds a few distinct values and compresses very well. In a real warehouse, it also serves as the partition key, which avoids reading the other months.

**Tested code:** [`p049-oltp-olap/solution_test.go`](../en/p049-oltp-olap/solution_test.go)


## P050 · Eventual Consistency and CRDTs

### Exercise

**Problem.** Write an OR-Set.

**Short answer.** Each add carries a unique tag; a remove deletes the tags it has seen; merging takes the union of adds and removes. An add concurrent with a remove survives.

**Explanation.** ORSet keeps the added tags and the removed tags. Montreal only removes the tag it has seen; Paris's simultaneous add carries another one, so it survives. The merge is a union: replaying it or changing the order modifies nothing. The price: removed tags pile up. They must be cleaned once every region has received them.

**Tested code:** [`p050-crdt/solution_test.go`](../en/p050-crdt/solution_test.go)


## Summary of part V

### Question 1

**Problem.** Which partition key for tickets, and which index table for search by e-mail?

**Short answer.** Partition by museum for tickets; an email-to-tickets index table for searching by visitor.

**Explanation.** Check the balance: if one museum makes 40% of the entries, it will fill a partition on its own. Then keep a placement table (P043) to give it its own host. The email index contains personal data: store a hash of the address rather than the address, and apply the same retention as for the tickets.

### Question 2

**Problem.** Which stores do you add, and which do you refuse? Justify each technology.

**Short answer.** Add: a search engine for exhibitions, object storage and CDN for audio guides. Refuse: a graph database with no need for traversals.

**Explanation.** Before each addition, try what the database already does: PostgreSQL's full-text search is often enough up to a few hundred thousand documents. Each extra store needs backup, monitoring, updates and synchronization. Write down the threshold that triggers the addition, for example "search above 200 ms at the 95th percentile".

### Question 3

**Problem.** Materialized view or warehouse for management’s dashboard? What lag do you accept?

**Short answer.** A materialized view fed by events for refresh by the minute; a one- to two-minute lag is acceptable for management.

**Explanation.** The distinction: the materialized view answers known questions quickly; the warehouse answers new questions, more slowly. Management wants a fixed dashboard, so a view. Show "up to date at 2:32 pm": an announced delay raises no question, a discovered one casts doubt on every figure.

### Question 4

**Problem.** Which data can Singapore write on its own, and which stays in one region?

**Short answer.** Singapore alone writes what belongs to it: its tickets, its museums. Staying in one region: the global catalog and accounting.

**Explanation.** The rule: a piece of data is written in one region, its owner's, and read everywhere. For a visitor account common to both regions, choose a home region. Also check the applicable law: data residency may forbid copying personal data, even read-only, from one region to the other.

### Project

**Problem.** Draw the target data architecture and the order of migrations.

**Short answer.** Search first, then audio guides to object storage, then partition by museum, then the warehouse, then Singapore; each step with a rollback.

**Explanation.** Why this order: search and audio guides can move without touching sales, relieve the database at once and train the team. Partitioning by museum comes next, because it is the riskiest. For each step, write three lines: what proves it succeeded, how to go back, and until which date the old system is kept.
