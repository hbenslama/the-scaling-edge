# Part VI. Caching and Performance

[All solutions](README.md) · [Lire en français](../corriges/06-partie-vi.md)

## P051 · Cache-Aside

### Question 1

**Problem.** Why is deletion idempotent, and updating not?

**Short answer.** Deleting twice leaves the same state; updating twice out of order can leave the old value.

**Explanation.** The scenario: two writes, 90 then 80 seats. The database ends at 80. If the cache updates arrive as 80 then 90, the cache shows 90 until it expires. With two deletions, the order does not matter: the next read reloads 80. Replaying a deletion after a failure is therefore always safe.

### Question 2

**Problem.** The cache goes down at 6 p.m. What happens to the database, and how do you protect it?

**Short answer.** All reads fall on the database, which saturates. Protection: timeout and circuit breaker toward the database, request coalescing (P057), load shedding, a short local cache.

**Explanation.** Put figures on it before the incident: with a 95% hit rate and 20,000 reads per second, the database receives 1,000. Without the cache, 20,000, twenty times more. So decide in advance how many it can take, and refuse the rest by load shedding (P019). On restart, the cache is empty: bring traffic back in steps. Test it on a quiet morning by really cutting the cache.

### Exercise

**Problem.** Add a lease token to the code: only the reader that received it can store the value.

**Short answer.** The read that misses gets a token; a write invalidates the token; on store, the value is accepted only if the token is still valid.

**Explanation.** The test replays the race: a slow reader reads "412 seats", a write changes it to "sold out" and clears the lease, then the reader tries to store its old value. Set refuses, because its token is no longer the lease's. With Redis, the check and the write must form a single operation, hence a small Lua script. Without a lease, the old value would stay displayed until expiry.

**Tested code:** [`p051-cache-a-cote/solution_test.go`](../en/p051-cache-a-cote/solution_test.go)


## P052 · Read-Through and Write-Through

### Exercise

**Problem.** Add a lifetime to the entries.

**Short answer.** An expiry date per entry; a read after expiry reloads from the source.

**Explanation.** TTL wraps the entry's cache and remembers when each key was loaded. On expiry, the entry is removed, and the next read goes through the loader. Add some randomness to the duration (P051) so that keys created together do not expire together. Expiry is a safety net: it also corrects writes made directly in the database, which the cache does not see.

**Tested code:** [`p052-lecture-ecriture-traversantes/solution_test.go`](../en/p052-lecture-ecriture-traversantes/solution_test.go)


## P053 · Write-Behind

### Exercise

**Problem.** Add the timer and a clean shutdown.

**Short answer.** A timer flushes the buffer at a fixed interval; on shutdown, block writes, flush the buffer, then exit.

**Explanation.** Run receives the ticker as a parameter, which makes the test exact, with no waiting. On shutdown, the order is essential: close the HTTP server first, wait for requests in progress, then cancel the counter's context. The other way round, views would arrive after the last flush. A brutal stop (kill -9, crash) loses at most one interval: acceptable for views, not for sales.

**Tested code:** [`p053-ecriture-differee/solution_test.go`](../en/p053-ecriture-differee/solution_test.go)


## P054 · Content Delivery Network

### Exercise

**Problem.** Add `stale-while-revalidate`.

**Short answer.** The Cache-Control header stale-while-revalidate=60: the CDN serves the old version while it reloads in the background.

**Explanation.** SWR distinguishes three ages: fresh, served as is; stale but tolerable, served right away with a single background reload; too old, wait for the origin. In HTTP, the directive reads s-maxage=60, stale-while-revalidate=60. Consequence to accept: after a change, at least one person still sees the old page. For an urgent fix, purge (P056).

**Tested code:** [`p054-reseau-diffusion/solution_test.go`](../en/p054-reseau-diffusion/solution_test.go)


## P055 · Static Content Hosting

### Exercise

**Problem.** Write the manifest from original name to hashed name.

**Short answer.** A JSON file that maps each original name to its fingerprinted name, generated at build time and read by the pages.

**Explanation.** Manifest computes each file's name and produces JSON with sorted keys: two identical builds give the same file. Asset fails on a missing name, instead of publishing a broken link. When going live, upload the fingerprinted files first, then the pages that refer to them, and keep the old ones for a few days for tabs already open.

**Tested code:** [`p055-contenu-statique/solution_test.go`](../en/p055-contenu-statique/solution_test.go)


## P056 · Cache Invalidation

### Exercise

**Problem.** Propagate the deletion all the way to the CDN.

**Short answer.** The invalidation event also triggers a purge call to the CDN’s API, by path or by tag.

**Explanation.** Chain clears the application cache, then calls the CDN purge. The other way round, the CDN would immediately reload the old value still sitting behind it. If the purge fails, the error surfaces and the event is not acknowledged: it will be redelivered, safely since both deletions are idempotent. Keep a short duration at the CDN, as a safety net.

**Tested code:** [`p056-invalidation-cache/solution_test.go`](../en/p056-invalidation-cache/solution_test.go)


## P057 · Request Coalescing

### Exercise

**Problem.** Add early refresh.

**Short answer.** Before expiry, one request in a hundred triggers a background reload; the others get the current value.

**Explanation.** Early replaces the short solution's "one request in a hundred" with a probability that rises as expiry approaches and with the loading time. For a 200 ms load, almost no reader reloads 5 seconds before the deadline, fewer than 1% at one second, more than a third at 200 ms. Combine it with Group.Do: if two readers are drawn together, only one loads.

**Tested code:** [`p057-fusion-requetes/solution_test.go`](../en/p057-fusion-requetes/solution_test.go)


## P058 · Cursor Pagination

### Exercise

**Problem.** Add the previous page.

**Short answer.** A second cursor, that of the first item, and a query with the reverse comparison and reverse order, then put back in order.

**Explanation.** Before starts from the first row displayed and takes the n rows that precede it. In SQL, both the comparison and the sort are reversed so that the database stops after n rows, then the result is turned back around. The same index serves both directions. Before the first page, the list is empty: that is the signal to hide the "previous" button.

**Tested code:** [`p058-pagination-curseur/solution_test.go`](../en/p058-pagination-curseur/solution_test.go)


## P059 · Request Batching

### Exercise

**Problem.** Split the batches by 100.

**Short answer.** Loop over the identifiers in chunks of 100 and send one query per chunk.

**Explanation.** Chunked wraps the loading function without changing the Loader: 250 keys give three queries of 100, 100 and 50. Why a limit: a very long list slows query planning down and may exceed the number of parameters allowed. The chunks can run in parallel, but bound that parallelism (P064), otherwise a single page uses every connection.

**Tested code:** [`p059-regroupement-appels/solution_test.go`](../en/p059-regroupement-appels/solution_test.go)


## P060 · Edge Computing

### Exercise

**Problem.** Check the token’s signature at the edge.

**Short answer.** The edge function checks the token’s signature and expiry with a public key, and answers 401 without contacting the origin.

**Explanation.** Guard checks the signature, then the expiry, and only knows the public key: a compromised point of presence cannot be used to forge tokens. The test changes the date by hand and presents a token signed with another key, both refused without touching the origin. The origin must verify too (P084): someone may call it without going through the edge.

**Tested code:** [`p060-calcul-bordure/solution_test.go`](../en/p060-calcul-bordure/solution_test.go)


## Summary of part VI

### Question 1

**Problem.** Which responses do you cache, where, and for how long? Which never?

**Short answer.** Cached: movie pages, posters, showtimes (CDN, a few minutes), seating plan (seconds). Never: the cart, the booking, the payment.

**Explanation.** Set each duration with the question "what happens if it is wrong for that long?". A poster: nothing, one year with a fingerprint. A showtime: a late spectator, so one minute, and a purge on change. A seating plan: a seat already taken, the purchase will refuse it, a few seconds are enough. A cart in a shared cache: someone else's cart.

### Question 2

**Problem.** What happens at 10:00:30 a.m., when the film page expires? How do you avoid it?

**Short answer.** All requests miss together and hit the database. Request coalescing, early refresh and a lifetime with randomness.

**Explanation.** Figures to understand: 5,000 reads per second and a 200 ms database query, so 1,000 identical queries launched before the first answer arrives. Coalescing per instance brings them down to one per server; a shared lock, to one overall. Before 10 am, load the page in advance: the opening is planned, and so is the first expiry.

### Question 3

**Problem.** A showtime changes. How do you let every cache know in under five seconds?

**Short answer.** A “showtime changed” event invalidates the application cache and purges the CDN by tag.

**Explanation.** The five-second budget: event capture 1 s, application clearing 0.1 s, CDN purge 1 to 2 s depending on the provider. The browser remains, which you cannot purge: give it a very short duration or the obligation to revalidate. Measure with a probe that changes a test showing and times the arrival of the new value.

### Question 4

**Problem.** Which decisions do you move to the edge?

**Short answer.** Token check, redirection by country, waiting room for the premiere.

**Explanation.** A decision goes to the edge if it fits in the request, reads no database and can be made again elsewhere. The waiting room gains the most: it stops the crowd before your servers. Seat selection does not go there: it requires a consistent reservation. Also plan how to debug: edge logs with the same request ID as the origin.

### Project

**Problem.** Draw the path of a request for the film page, from the browser to the database, with each cache and its lifetime.

**Short answer.** Browser (short cache), CDN (page 60 s, posters one year with fingerprint), gateway, application cache (30 s, coalescing), database.

**Explanation.** Add the durations: 60 s at the CDN plus 30 s in the application, the page may be 90 seconds late, plus the browser cache. Write this total on the diagram. Then check with the Age and X-Cache headers on a real page. If someone sees a wrong price, you will know which stage holds it and how to clear it.
