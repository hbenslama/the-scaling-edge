# Part XIII. AI Applications at Scale

[All solutions](README.md) · [Lire en français](../corriges/13-partie-xiii.md)

## P121 · LLM Gateway

### Exercise

**Problem.** Add a maximum timeout per call and a circuit breaker (P063).

**Short answer.** A context with a timeout per call and a circuit breaker per provider in the gateway.

**Explanation.** Protected wraps a provider without changing the gateway. In the test, a provider that no longer answers is only called three times out of ten; the other requests go straight to the next one. A user's cancellation is not counted as an outage. For a streamed answer, set two timeouts: a short one for the first token, a longer one for the end.

**Tested code:** [`p121-passerelle-llm/solution_test.go`](../en/p121-passerelle-llm/solution_test.go)


## P122 · Semantic Cache

### Exercise

**Problem.** Measure the false positive rate on a hundred annotated pairs.

**Short answer.** Annotate a hundred “same question or not” pairs, measure false positives at the chosen threshold, and adjust the threshold.

**Explanation.** Measure gives two numbers for a threshold: the share of served answers that are wrong and the share of good answers missed. Lowest looks for the lowest threshold that respects your limit. The test's pairs are made up: take fifty close questions with different meanings, for example "cancel my order" and "change my order". With a hundred pairs, zero observed errors still leaves a real rate of about 3% possible.

**Tested code:** [`p122-cache-semantique/solution_test.go`](../en/p122-cache-semantique/solution_test.go)


## P123 · Retrieval-Augmented Generation

### Question 1

**Problem.** Why overlap passages?

**Short answer.** So as not to cut a rule in two: every boundary is covered by two passages.

**Explanation.** Example: "refund within thirty days" at the end of one passage and "except for reduced-price tickets" at the start of the next. Without overlap, the assistant promises a refund the person is not entitled to. 10 to 20% of the size is usually enough; more swells the index and returns the same text twice. Cutting at headings and paragraphs often solves the problem better.

### Question 2

**Problem.** The right rule exists but the assistant answers “I don’t know”: where do you look?

**Short answer.** In the search: splitting, threshold, filter, hybrid search (P124).

**Explanation.** Proceed in order, with this exact question: is the document in the index, and up to date? Which passage contains it, and at what rank does it come out? If it is at rank 14 while you keep 5, the problem is the ranking; if it does not appear, it is the splitting or the vocabulary; if it is in the prompt, it is the instruction. Add the question to the evaluation set (P129).

### Exercise

**Problem.** Add a per-client filter to Search.

**Short answer.** Add the client to each passage’s metadata and filter by client before similarity.

**Explanation.** Tenanted separates passages by customer before any search. The test puts ten closer passages in another customer's set: filtering afterwards would discard all five best results and leave an empty answer; forgetting the filter would leak them. An empty or unknown customer gives nothing, never "everything". The customer comes from the verified token, not from the question or the model.

**Tested code:** [`p123-rag/solution_test.go`](../en/p123-rag/solution_test.go)


## P124 · Hybrid Vector and Keyword Search

### Exercise

**Problem.** Add a reranking of the top ten results.

**Short answer.** A reranking model scores the top ten results against the question, and you sort by that score.

**Explanation.** Rerank only scores the first ten: the model reads each question and document pair, which is too expensive over the whole index. On failure, the merged ranking is returned as is. Reranking does not recover a document missing from the ten: first measure the share of questions whose right answer is among them. If it is low, work on the search before adding this model.

**Tested code:** [`p124-recherche-hybride/solution_test.go`](../en/p124-recherche-hybride/solution_test.go)


## P125 · Model Routing and Fallback

### Exercise

**Problem.** Add routing by context length.

**Short answer.** Pick the chain by prompt size: beyond a threshold, a model with a large context window.

**Explanation.** Fit removes the models that are too small from the chain, keeping room for the answer: a 7,500-token prompt does not fit in an 8,000 window if you expect 1,000 back. If no model fits, it returns an error: silently cutting the text would give a wrong answer without anyone knowing. Count tokens with the provider's tool, not in words.

**Tested code:** [`p125-routage-modeles/solution_test.go`](../en/p125-routage-modeles/solution_test.go)


## P126 · Guardrails

### Exercise

**Problem.** Add detection of phone numbers.

**Short answer.** A regular expression for phone number formats, replaced with [phone].

**Explanation.** The expression covers French and international formats, with spaces, dots or dashes. The test also checks what it must not touch: order number, date, price, ISBN. This is where such expressions fail most. Adapt it to your countries and add to the test each time you see an error. Mask the logs too: the prompt is often copied there in full.

**Tested code:** [`p126-garde-fous/solution_test.go`](../en/p126-garde-fous/solution_test.go)


## P127 · Agent Orchestration

### Exercise

**Problem.** Add a cost budget in euros to the supervisor.

**Short answer.** Add up the cost of each step and stop beyond the budget in euros.

**Explanation.** Costed wraps an agent and reserves its estimated price before the call: the third call is refused, not billed. The supervisor does not change. Note that it retries a failing step: the second attempt is counted too, which is right, since it is paid for. After the call, replace the estimate with the actual cost. Also set a daily budget, across all plans.

**Tested code:** [`p127-agents/solution_test.go`](../en/p127-agents/solution_test.go)


## P128 · Human in the Loop

### Exercise

**Problem.** Add a grouped approval for ten similar actions.

**Short answer.** Group actions of the same type and risk into a single decision, with the details of each.

**Explanation.** ApproveGroup checks every action before executing a single one, and refuses a batch mixing different kinds: the test slips an account deletion among refunds. Each action keeps its own trail. The limit of ten is not technical: beyond it, people approve without reading. Show the amounts and the total, and highlight the action that differs from the others.

**Tested code:** [`p128-humain-boucle/solution_test.go`](../en/p128-humain-boucle/solution_test.go)


## P129 · Continuous Evaluation and LLM Observability

### Exercise

**Problem.** Add three cases drawn from this month’s complaints.

**Short answer.** Three of the month’s complaints become cases, with expected facts and forbidden claims; a critical case if it is about a refund.

**Explanation.** The test follows the right order: it first shows that the old version fails on the three complaints, then that the new one succeeds. A case that already passed before the fix protects nothing. The refund case is critical, because the answer commits the company. Remove names and numbers before storing a complaint in the repository, and keep the link to the original case.

**Tested code:** [`p129-evaluation/solution_test.go`](../en/p129-evaluation/solution_test.go)


## P130 · Asynchronous Batch Inference

### Exercise

**Problem.** Add a cost limit per batch.

**Short answer.** Add up the estimated cost of each batch and do not submit beyond the limit.

**Explanation.** Capped refuses the batch before sending, and its items come back in the failed list: nothing is lost. The test shows the useful next step: by splitting again, only the oversized item is left to look at. Beware of Process's retries: a batch refused for its cost will be refused again on the next round. Add a limit for the whole job, because twenty allowed batches can be expensive.

**Tested code:** [`p130-lots/solution_test.go`](../en/p130-lots/solution_test.go)


## Summary of part XIII

### Question 1

**Problem.** Draw a question’s path: gateway, cache, search, model, guards. Which checks do you place on output?

**Short answer.** Gateway, cache, hybrid search with a filter, model, output guard: domains, amounts, personal data.

**Explanation.** On the drawing, give each step its timeout and what happens if it fails. Cache down: carry on. Search down: the assistant says it cannot answer and offers a human; it never answers without a passage. Guard down: block. The cache comes after identifying the customer, so as not to serve someone else's answer.

### Question 2

**Problem.** Why hybrid search for order numbers?

**Short answer.** Order numbers are exact terms that vector search misses; keyword search finds them.

**Explanation.** P124's example shows it: vector search ranks order SC-48213 last, lexical search first, and merging moves it up. But for a full number, do better: recognize its format with a regular expression and call the order API directly. The result is exact, up to date, and checks that the order really belongs to the person.

### Question 3

**Problem.** The goodwill gesture: from what amount is human approval needed, and by whom?

**Short answer.** Above an amount set by policy, for example €50, approval by a customer service manager.

**Explanation.** Set the threshold with data: if 80% of today's gestures are under €30, a threshold of 30 lets the assistant handle most of them and keeps human attention for the rest. Add a cap per customer and per month: otherwise ten gestures of €29 would go through unchecked. The person approving sees the conversation, the customer's history and the rule applied.

### Question 4

**Problem.** Which ten cases do you put first in the evaluation set, and which are critical?

**Short answer.** Delivery times, returns, dimensions, order tracking, goodwill gesture; the return and gesture cases are critical.

**Explanation.** Recommended split of the ten: five frequent questions, two traps (a promise the assistant must not make, an off-topic question), two cases with a recent rule, one injection attempt. Use customers' real wording, mistakes included. Have the expected answer written by customer service, not by the technical team. Ten good cases rerun at every change are worth more than two hundred never rerun.

### Project

**Problem.** Organize the monthly catalog translation in batches.

**Short answer.** Batches of 1,000 pages on the batch queue, retry of failures only, cost per batch tracked.

**Explanation.** Only send the entries changed since the previous month, spotted by the hash of their text: the bill drops accordingly. Each line's ID contains the entry, the language and the hash, which makes a retry free of duplicates. Check a sample of 50 entries before publishing, and verify by program that dimensions and prices are identical in both languages.
