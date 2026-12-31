# Corrigés détaillés

Les 245 exercices du livre **The Scaling Edge**, avec pour chacun l'énoncé, la réponse courte imprimée en annexe et une explication : calcul, exemple, piège à éviter, vérification à faire. [Read in English](../solutions/README.md)

92 exercices de code ont leur solution en Go, avec son test, dans le fichier `corrige_test.go` du module. Quatre ont une solution SQL, testée sur PostgreSQL 16.

```bash
cd p063-disjoncteur
go test -v -run HalfFailing ./...
```

Il n'y a souvent pas une seule bonne réponse, surtout pour les questions d'architecture. Si la vôtre diffère, comparez les raisons plutôt que le résultat.

| Partie | Corrigés |
|---|---|
| [I. Fondations et découpage](01-partie-i.md) | 23 |
| [II. Entrée du trafic et API](02-partie-ii.md) | 19 |
| [III. Messagerie asynchrone](03-partie-iii.md) | 21 |
| [IV. Architecture événementielle](04-partie-iv.md) | 23 |
| [V. Données à l'échelle](05-partie-v.md) | 17 |
| [VI. Cache et performance](06-partie-vi.md) | 17 |
| [VII. Résilience](07-partie-vii.md) | 21 |
| [VIII. Haute disponibilité et reprise](08-partie-viii.md) | 17 |
| [IX. Sécurité by design](09-partie-ix.md) | 19 |
| [X. SaaS multi-tenant](10-partie-x.md) | 17 |
| [XI. Calcul, déploiement et plateforme](11-partie-xi.md) | 17 |
| [XII. Observabilité et gouvernance](12-partie-xii.md) | 17 |
| [XIII. Applications IA à l'échelle](13-partie-xiii.md) | 17 |
