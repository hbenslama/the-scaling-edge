# Part VII. Resilience

[All solutions](README.md) · [Lire en français](../corriges/07-partie-vii.md)

## P061 · Timeout

### Exercise

**Problem.** Propagate the deadline in an HTTP header.

**Short answer.** Send the absolute deadline in a header; the next service reads it and sets its context to the minimum of the deadline received and its own timeout.

**Explanation.** Send writes an absolute date; Receive takes the closer of that date and the service's own timeout. A deadline already passed gives 504 without any work: the client is gone. An absolute date assumes synchronized clocks; when in doubt, send the remaining duration instead, as gRPC does with grpc-timeout. Only accept this header from your services, never from the public.

**Tested code:** [`p061-delai-expiration/solution_test.go`](../en/p061-delai-expiration/solution_test.go)


## P062 · Retry with Exponential Backoff and Jitter

### Question 1

**Problem.** Why is exponential backoff without jitter not enough when a thousand clients fail together?

**Short answer.** They all retry at the same instants: 1 s, 2 s, 4 s. Jitter spreads the attempts out.

**Explanation.** Draw it: a thousand clients at 1 s, a thousand at 2 s, a thousand at 4 s, and almost nothing in between. The service that has just recovered takes three blows. With a uniform draw between 0 and the bound (the entry's "full jitter"), the thousand attempts of the second round spread over 2 seconds, so about 500 per second.

### Question 2

**Problem.** What happens to the retry budget if normal traffic drops to zero?

**Short answer.** It also drops to zero, so retries are refused: provide a floor, a few retries allowed per second.

**Explanation.** A precision on the entry's code: its budget is a bucket. Without traffic, it no longer refills, but keeps what it held, at most Max. A quiet service therefore still has a few retries, then nothing until new calls arrive. For a night job making one call a minute, add the floor: one retry allowed every ten seconds, for example.

### Exercise

**Problem.** Honor the `Retry-After` header of a 429 response.

**Short answer.** Read Retry-After (seconds or a date) and wait at least that long, bounded by the request’s deadline.

**Explanation.** RetryAfter reads both allowed forms: a number of seconds or a date. Wait takes the longer of this value and our backoff, and gives up if the wait goes past the deadline: failing right away is better than sleeping for nothing. An unreadable value is ignored. Keep jitter on top of Retry-After, otherwise every client comes back at the same second.

**Tested code:** [`p062-nouvel-essai/solution_test.go`](../en/p062-nouvel-essai/solution_test.go)


## P063 · Circuit Breaker

### Question 1

**Problem.** Why might a consecutive failure counter never open against a dependency that fails one time in two?

**Short answer.** One success out of two resets the counter to zero: it never reaches the threshold, even though half the calls fail.

**Explanation.** Do the math: with a threshold of 5 and a one in two chance of failing, five failures in a row have a one in 32 chance of starting at any given call. If failures alternate exactly, it never happens. Meanwhile, half of the customers see an error. The consecutive counter suits clear outages, not sick dependencies.

### Question 2

**Problem.** What should the Order API return to the client when the circuit to payment is open, and why not a 500 error?

**Short answer.** A degraded response: order recorded, payment to be completed, or a 503 with Retry-After. A 500 error says “bug on our side” and does not tell the client what to do.

**Explanation.** The choice depends on the business. If the seat can be held for 15 minutes, answer 202: "order recorded, payment to follow by email". Otherwise, 503 with Retry-After, and the cart is kept. In both cases, tell the person whether they were charged: it is their first question. A 500 error pushes them to click again, and so to create a duplicate.

### Exercise

**Problem.** Replace the consecutive counter with a failure rate over a 10-second sliding window, with a minimum of 20 calls. Write the test that proves a dependency failing 50% of the time opens the circuit.

**Short answer.** Keep timestamped results for the last 10 seconds; open if there are at least 20 calls and a failure rate above the threshold. Test: 40 calls at 50% failures, the circuit opens.

**Explanation.** Window stores the results in one slot per second and Rated hands the decision to open to that window, keeping the states of the entry's breaker. The test compares both: over 40 calls where every other one fails, the consecutive counter stays closed, the window opens at the 20th call, the first one to reach the minimum. A second test checks that low traffic never opens it, even at 100% failures.

**Tested code:** [`p063-disjoncteur/solution_test.go`](../en/p063-disjoncteur/solution_test.go)


## P064 · Bulkhead

### Question 1

**Problem.** Payment sees 60 calls per second at 300 ms at the 99th percentile. What bulkhead size?

**Short answer.** Little’s law: 60 × 0.3 = 18 concurrent calls at the 99th percentile; with a margin, a bulkhead of 20 to 25.

**Explanation.** Take the 99th percentile, not the average: with an 80 ms average, you would find 5 slots, and the bulkhead would refuse normal payments at the slightest slowdown. Also check the provider's limit and the size of the connection pool: a bulkhead of 25 in front of a pool of 10 protects nothing. Redo the calculation when traffic doubles.

### Question 2

**Problem.** Why does a semaphore require a timeout, and a thread pool not?

**Short answer.** The semaphore does not stop a slow call: without a timeout, the slots stay taken. A thread pool has the same need, but at least it bounds the threads.

**Explanation.** The difference: with a thread pool, the caller can stop waiting and move on, while the pool's thread stays stuck. With a semaphore, the call runs in the caller's goroutine: if it does not finish, neither does the caller. In Go, always pass a context with a deadline to the protected function.

### Exercise

**Problem.** Limit exports to 2 concurrent per organizer and 6 in total, with two nested bulkheads.

**Short answer.** A global semaphore of 6 and a semaphore of 2 per organizer; take the organizer’s first, then the global one, and release in reverse order.

**Explanation.** Exports takes the organizer's bulkhead first, then the shared one. The other way round, an organizer launching ten exports would hold the six shared slots while eight of them wait for their turn. The test fills the six slots, checks that a third export of the same customer and a seventh overall are refused, then that everything is given back.

**Tested code:** [`p064-cloisons-etanches/solution_test.go`](../en/p064-cloisons-etanches/solution_test.go)


## P065 · Fallback and Graceful Degradation

### Exercise

**Problem.** Hide the reviews with a feature flag.

**Short answer.** Read the flag before calling the reviews; if it is off, do not call and render the page without the block.

**Explanation.** In Go: if flags.On("reviews") is false, do not start the reviews goroutine at all; no delay, no error, no alert. The flag combines with the automatic fallback: the fallback reacts to an outage, the flag lets you cut before a peak. Put the missing block in the response ("missing"), so that the page does not show "0 reviews".


## P066 · Health Endpoint Monitoring

### Exercise

**Problem.** Cache the result for 2 seconds.

**Short answer.** Keep the last result and its timestamp; answer from the cache for 2 seconds, which protects the dependencies from polling that is too frequent.

**Explanation.** Cached holds the lock during the check: fifty simultaneous probes trigger only one. The duration adds to the detection time: with a probe every 5 seconds and three failures required, 2 seconds change almost nothing. Do not apply this cache to /healthz: it must answer without consulting anything.

**Tested code:** [`p066-point-de-sante/solution_test.go`](../en/p066-point-de-sante/solution_test.go)


## P067 · Leader Election

### Exercise

**Problem.** Take the lease with a conditional SQL write.

**Short answer.** UPDATE lease SET holder = me, expires = now() + 10 s WHERE name = ’retry’ AND (expires < now() OR holder = me); one row changed means you hold the lease.

**Explanation.** The repository's statement goes further than the short solution's UPDATE: it also creates the row at first startup (INSERT … ON CONFLICT) and increases a token at each change of holder, not at each renewal. One row returned: we are the leader. None: someone else is. Tested on PostgreSQL 16. Every write by the leader must carry this token, which the storage compares with the last one seen.

**SQL tested on PostgreSQL 16:** [`p067-lease.sql`](sql/p067-lease.sql)


## P068 · Compensating Transaction

### Exercise

**Problem.** Record the state to resume after a stop.

**Short answer.** Save the saga’s state after each step; at startup, resume unfinished sagas from their last step.

**Explanation.** Resume records progress after each step. The test stops it at the worst place, between the charge and its record: on restart, the charge is replayed. This is not a flaw in the code but a real limit; it is neutralized with a stable idempotency key, for example "saga-81-charge", sent to the provider. Steps already recorded are not redone.

**Tested code:** [`p068-compensation/solution_test.go`](../en/p068-compensation/solution_test.go)


## P069 · API Idempotency Key

### Exercise

**Problem.** Store the keys in PostgreSQL.

**Short answer.** Table keys(key primary key, fingerprint, status, response, created_at); conditional insert, stored response returned if the key exists, purge after 24 hours.

**Explanation.** The primary key contains the account: two customers can choose the same key without disturbing each other or reading each other's response. Three possible answers when the key exists: 422 if the body differs, 409 if the first call is in progress, otherwise the stored response. The SQL file is tested on PostgreSQL 16. Also plan for a first call that died on the way: a row "in progress" for more than a minute must be taken over.

**SQL tested on PostgreSQL 16:** [`p069-idempotency-keys.sql`](sql/p069-idempotency-keys.sql)


## P070 · Chaos Engineering

### Exercise

**Problem.** Write the experiment “2 s latency on payment”.

**Short answer.** Hypothesis: with 2 s of latency on payment, the order responds in under 3 s and never charges twice. Safeguard: 1% of traffic, automatic stop if errors exceed the threshold.

**Explanation.** The test runs the experiment twice. On a quiet day, 2 more seconds leave the order under 3 seconds: the hypothesis holds. On a busy day, starting with 0.9 seconds of latency, it is refuted. The same failure therefore does not have the same effect at different times: record the load with the result. The fix here is a shorter payment timeout and an order put on hold.

**Tested code:** [`p070-ingenierie-chaos/solution_test.go`](../en/p070-ingenierie-chaos/solution_test.go)


## Summary of part VII

### Question 1

**Problem.** Set a timeout, a bulkhead and a fallback for each of the four dependencies. Which ones are essential?

**Short answer.** Payment: 2 s timeout, bulkhead, no fallback, essential. Delivery estimate: 300 ms, fallback to a fixed estimate. Promotions: 200 ms, fallback with no promotion. Geolocation: 300 ms, fallback to the last position.

**Explanation.** Check that the sum fits: if the calls follow one another, 2 s + 0.3 + 0.2 + 0.3 = 2.8 s in the worst case; with the last three in parallel, 2.3 s. "Essential" means "without it, we refuse the order". Geolocation is not: you can ask for the address. Have the business approve this list.

### Question 2

**Problem.** Where do you place retries, with what budget, and how do you avoid double charges?

**Short answer.** A single level of retries, at the API client, with a budget; payment with an idempotency key per order.

**Explanation.** Why a single level: three levels each making 3 attempts give 27 calls to the payment for one click. Choose the level closest to the dependency or closest to the client, but only one. The key is created before the first attempt, when the order is recorded, and never changes afterwards.

### Question 3

**Problem.** The courier accepts the delivery but payment fails. Write the list of compensations.

**Short answer.** Cancel the courier’s run, release the restaurant’s slot, cancel the order and notify the customer.

**Explanation.** In the reverse order of the steps: tell the courier first, since they are already on their way, then the restaurant, which may have started. If the dish is being prepared, the compensation is no longer technical but commercial: who pays? Decide it in a document before the incident. Another option: authorize the payment before looking for a courier, which removes the case.

### Question 4

**Problem.** Propose three chaos experiments, with hypothesis and guardrail, to run before the next election.

**Short answer.** Latency on promotions, loss of an instance during a peak, payment failing 50% of the time. Written hypothesis, 1% of traffic, automatic stop.

**Explanation.** Full wording of the first one: "With 2 s of latency on promotions for 10 minutes, on 1% of traffic, the order success rate stays above 99.5%. Automatic stop below 98%. Owner: Lea, Tuesday 10 am." Start in staging, then in production at quiet hours. An experiment without a tested automatic stop is not ready.

### Project

**Problem.** Draw the order of protections around each outgoing call.

**Short answer.** Global deadline, bulkhead, circuit breaker, timeout, bounded retry, fallback.

**Explanation.** From the outside to the call, the fallback is outermost, since it catches every failure. The retry surrounds the breaker: this way, each attempt is counted, and an open circuit stops the attempts. The timeout is closest to the call, one per attempt; the overall deadline bounds everything. Never retry on "circuit open" or "bulkhead full".
