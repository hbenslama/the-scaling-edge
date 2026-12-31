# Part II. Traffic Entry and APIs

[All solutions](README.md) · [Lire en français](../corriges/02-partie-ii.md)

## P011 · Load Balancer

### Exercise

**Problem.** Why does round robin overload a slow instance? Simulate it with the code.

**Short answer.** Round robin gives each instance the same share without looking at its queue: the slow instance piles up. The simulation shows its queue growing; least connections or power of two choices fixes it.

**Explanation.** The simulation gives 25 requests per tick to an instance that only serves 4: its queue gains 21 requests per tick, so 2,100 after 100 ticks, while the other three stay empty. With two different choices, the slow queue stabilizes, because it is only picked when it is the shortest. If the draw can name the same instance twice, the slow instance still receives a little more than it serves.

**Tested code:** [`p011-repartiteur-de-charge/solution_test.go`](../en/p011-repartiteur-de-charge/solution_test.go)


## P012 · API Gateway

### Question 1

**Problem.** Why should the gateway not decide whether a customer can refund an order?

**Short answer.** It is a business rule that depends on the order’s state: it belongs to the Order service. The gateway checks identity and generic rights, not business logic.

**Explanation.** Put the rule in the gateway and it will have to read the order, therefore know its schema; every change of refund policy will require deploying the gateway, shared by every team. The split is clear: the gateway answers "who is this, may they call this route?", the service answers "is this order refundable today?".

### Question 2

**Problem.** What happens if a service stays reachable without going through the gateway?

**Short answer.** The gateway’s protections (authentication, limits, log) are bypassed. Services accept only traffic from the gateway: private network, mTLS or a token signed by it.

**Explanation.** Test it: from a machine on the network, call the service without going through the gateway, with another customer's X-User-Id header. If the answer comes back, any compromised workstation becomes any customer. A private network alone is not enough: add mTLS (P088), so that the service only accepts the gateway's certificate.

### Exercise

**Problem.** Add to `Gateway` a per-client quota of requests per minute, with a 429 response.

**Short answer.** A counter per client and per minute; beyond the quota, a 429 response with the Retry-After header. Test: 61 requests in one minute, the 61st gets a 429.

**Explanation.** Quota sits behind authentication: it counts per verified identity, not per address. The counter resets every minute, and Retry-After gives the seconds left. Known limit: around a change of minute, a client can send twice its quota (P018, question 2). With several gateway instances, the counter must live in Redis, otherwise the quota is multiplied by their number.

**Tested code:** [`p012-passerelle-api/solution_test.go`](../en/p012-passerelle-api/solution_test.go)


## P013 · Backends for Frontends

### Exercise

**Problem.** Write the web BFF’s concert card. What changes?

**Short answer.** The web BFF returns more detail (full program, seating plan), larger images and share links; the mobile BFF, a compact version. The domain does not change.

**Explanation.** Page reuses the same services as the mobile card. Three differences: the full description, the exact number of seats instead of a badge, and a price in cents that the browser formats per locale. Suggestions stay optional in both cases. If you find yourself copying a business rule from one BFF to the other, it belongs in the service.

**Tested code:** [`p013-backend-pour-frontend/solution_test.go`](../en/p013-backend-pour-frontend/solution_test.go)


## P014 · Gateway Aggregation

### Exercise

**Problem.** Add a per-part timeout, shorter than the budget, for loyalty.

**Short answer.** A context with its own timeout (for example 150 ms out of a 400 ms budget) on the loyalty call; when it expires, the response goes out without that block, marked missing.

**Explanation.** Within wraps the part without touching Aggregate: the derived context expires at the earlier of the two timeouts. The response leaves with "loyalty" in missing, and the app knows it must hide the block rather than show zero points. Choose the timeout from the service's measured 99th percentile, not at random.

**Tested code:** [`p014-agregation-passerelle/solution_test.go`](../en/p014-agregation-passerelle/solution_test.go)


## P015 · Gateway Offloading

### Exercise

**Problem.** Why the order IP filter, then token, then compression? What does the reverse order cost?

**Short answer.** From cheapest to most expensive: rejecting a banned IP costs nothing, checking a token costs a signature, compressing costs CPU. The reverse order pays for compression on rejected requests.

**Explanation.** Orders of magnitude: comparing an address takes less than a microsecond, checking an Ed25519 signature a few tens, compressing 100 KB several hundred. Under attack, 100,000 requests per second rejected at the first step cost almost nothing; compressed first, they keep dozens of cores busy. Measure your own values with go test -bench before quoting a figure.


## P016 · Gateway Routing

### Exercise

**Problem.** Fix the prefix pitfall: `/api/orders` must only capture `/api/orders` and `/api/orders/…`.

**Short answer.** Match the exact path or the prefix followed by a slash: /api/orders or /api/orders/…, and reject /api/ordersX.

**Explanation.** hasPathPrefix removes the prefix and then requires the end of the string or a slash. The trap has a security consequence: if /api/orders is public and /api/orders-export restricted, a plain HasPrefix sends the export to the wrong rule. In the entry's router, replace strings.HasPrefix with this function, without forgetting the root "/", which the test covers.

**Tested code:** [`p016-routage-passerelle/solution_test.go`](../en/p016-routage-passerelle/solution_test.go)


## P017 · Service Discovery

### Exercise

**Problem.** Limit the client cache lifetime to 5 minutes. Why?

**Short answer.** A short lifetime limits the period during which a client calls a removed instance; combine it with a retry to another instance.

**Explanation.** Bounded keeps the date of each answer and refuses to serve a list older than five minutes. It is a trade-off: too short, and a registry outage stops everything; too long, and the client calls addresses reassigned to another service. Five minutes cover a registry restart. Beyond that, a clear error is better than a call to the wrong recipient.

**Tested code:** [`p017-decouverte-services/solution_test.go`](../en/p017-decouverte-services/solution_test.go)


## P018 · Rate Limiting

### Question 1

**Problem.** With a rate of 5 per second and a burst of 10, how many requests can a client send within 2 seconds after an hour of inactivity?

**Short answer.** The bucket is full: 10 tokens at once, then 5 per second, or 20 requests in 2 seconds.

**Explanation.** In detail: the bucket is capped at 10, so an hour of inactivity does not give 18,000 tokens. At t = 0, the client spends 10. Over the next 2 seconds, 5 tokens per second arrive, so 10 more. Total: 20. After that, the rate is 5 per second, whatever the client does.

### Question 2

**Problem.** Why does the fixed window let through twice the allowed rate?

**Short answer.** A client can send its whole quota at the end of one window and the whole next one at the start of the following: twice the rate in an instant.

**Explanation.** With 100 requests per minute: 100 sent at 12:00:59, then 100 at 12:01:00. Each window is respected, but the server received 200 requests in one second. The token bucket does not have this flaw, because it refills continuously. Neither does the sliding window, at the cost of two counters instead of one.

### Exercise

**Problem.** Implement Stripe’s concurrent requests limiter for `/reports`.

**Short answer.** A semaphore per client on /reports, for example 2 concurrent requests; beyond that, an immediate 429. The token is returned at the end of the request, in a defer.

**Explanation.** The token bucket limits a rate; this limiter bounds what is in progress, which suits long reports: two 4-minute requests are enough to occupy connections. The slot is given back in a defer, so even if the handler panics, and the entry is removed at zero so that the table does not grow forever. The test also checks that another client is not blocked.

**Tested code:** [`p018-limitation-debit/solution_test.go`](../en/p018-limitation-debit/solution_test.go)


## P019 · Throttling and Load Shedding

### Exercise

**Problem.** Rank five of Scena’s requests by priority and justify.

**Short answer.** 1. Paying for a cart in progress. 2. Seat reservation. 3. Concert page. 4. Search. 5. Recommendations. Keep what brings revenue and what is already committed; cut the accessory first.

**Explanation.** The sorting rule: a request goes first if its failure costs money or cancels work already done. Cutting a payment loses a customer who had reached the end; cutting search makes someone wait who has not started anything. Have the business approve the order before the incident, and carry it in a header set by the gateway, not by the client.


## P020 · API-First Contracts and Versioning

### Exercise

**Problem.** Write the module for the break “currency becomes required.”

**Short answer.** A version module that, for old clients, injects the organizer’s default currency on the way in and removes the field on the way out if needed; new clients get the validation error.

**Explanation.** Upgrade handles the input, unlike Render, which handles the output. A client pinned before the break gets the default currency; a recent client gets an error naming the field and the date. A currency already sent is never replaced. The default must be the organizer's, not "EUR" for everyone: otherwise a Canadian seller charges in the wrong currency.

**Tested code:** [`p020-contrat-api/solution_test.go`](../en/p020-contrat-api/solution_test.go)


## Summary of part II

### Question 1

**Problem.** Draw the traffic entry: which patterns from this part do you place, and in what order does a request go through them?

**Short answer.** WAF and CDN, load balancer, gateway (authentication, per-agency limits, routing, versions), a mobile BFF to aggregate the six calls, then the services.

**Explanation.** For each stage, note what it rejects: the WAF, known attacks; the CDN, reads already cached; the gateway, calls without a token or beyond the quota; the BFF, nothing, it assembles. If a stage neither rejects nor lightens anything, remove it: each one adds latency and a possible failure.

### Question 2

**Problem.** Propose plans for the agencies: rate, burst, daily quota. How do you justify them commercially?

**Short answer.** Three plans: discovery (5 req/s, burst 10, 10,000/day), pro (20 req/s, burst 50), premium by contract. Justified by the infrastructure cost per call and the value of the plan sold.

**Explanation.** Start from real usage: take the 95th percentile of today's agencies for the pro plan, so that nobody is throttled on day one. Show the limits in the response (quota headers) and warn at 80%. The sales argument is not the restriction, it is the guarantee: a neighboring agency cannot slow yours down.

### Question 3

**Problem.** A major festival opens in a month. What do you reserve, and what do you reject first?

**Short answer.** Reserve capacity and quotas for purchases; warn the agencies; refuse first the per-second availability polling (short cache or webhook), then search, never payment.

**Explanation.** Calendar: at D−30, a load test at twice the expected peak; at D−15, offer a webhook to agencies polling every second; at D−7, freeze releases on sales; at D−1, scale instances up in advance. Also write down who decides to cut search, and from which measurement, so as not to debate it during the opening.

### Question 4

**Problem.** How do you publish the category renaming without breaking the agencies or the mobile app?

**Short answer.** Publish the new version alongside the old; a compatibility module translates the old categories; announce a retirement date; measure who still calls the old version before cutting it off.

**Explanation.** The mobile app is the hard case: an installed version does not update itself. So keep the translation as long as old versions call, and measure it per version, not overall. For agencies: an announcement, Deprecation and Sunset headers, a personal reminder to those still calling, then two one-hour trial shutdowns before the final date.

### Project

**Problem.** Write the routing table, the limits and the version list of the Festivalia API, then the tests that check them.

**Short answer.** A routing table by prefix and version, limits per plan, a list of versions with retirement dates; routing tests, a 429 test beyond the burst, a category translation test.

**Explanation.** Write the table as data and the tests as a table: path, version, plan, expected response. Three cases not to forget: /v1/categoriesX must not follow /v1/categories (P016); the request beyond the burst gets 429 with Retry-After (P018); a client pinned to the old version gets the old names (P020). The solutions of these three entries combine as they are.
