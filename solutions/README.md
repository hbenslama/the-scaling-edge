# Detailed solutions

The 245 exercises of the book **The Scaling Edge**, each with the problem, the short answer printed in the appendix and an explanation: calculation, example, trap to avoid, check to run. [Lire en français](../corriges/README.md)

92 coding exercises have a Go solution, with its test, in the module's `solution_test.go` file. Four have an SQL solution, tested on PostgreSQL 16.

```bash
cd en/p063-disjoncteur
go test -v -run HalfFailing ./...
```

There is often more than one good answer, especially for architecture questions. If yours differs, compare the reasons rather than the result.

| Part | Solutions |
|---|---|
| [I. Foundations and Decomposition](01-part-i.md) | 23 |
| [II. Traffic Entry and APIs](02-part-ii.md) | 19 |
| [III. Asynchronous Messaging](03-part-iii.md) | 21 |
| [IV. Event-Driven Architecture](04-part-iv.md) | 23 |
| [V. Data at Scale](05-part-v.md) | 17 |
| [VI. Caching and Performance](06-part-vi.md) | 17 |
| [VII. Resilience](07-part-vii.md) | 21 |
| [VIII. High Availability and Recovery](08-part-viii.md) | 17 |
| [IX. Security by Design](09-part-ix.md) | 19 |
| [X. Multi-Tenant SaaS](10-part-x.md) | 17 |
| [XI. Compute, Deployment and Platform](11-part-xi.md) | 17 |
| [XII. Observability and Governance](12-part-xii.md) | 17 |
| [XIII. AI Applications at Scale](13-part-xiii.md) | 17 |
