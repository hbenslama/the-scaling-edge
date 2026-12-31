# The Scaling Edge : le code compagnon

Le code Go du livre **The Scaling Edge, 130 patterns pour des architectures cloud scalables, sécurisées et sûres**, de Houssem Ben Slama. Un module par pattern, sans dépendance externe, avec ses tests.

*English: this is the Go companion code for **The Scaling Edge: 130 Patterns for Scalable, Secure and Reliable Cloud Architectures**. One module per pattern, no external dependency, with tests. The English version, with comments and messages in English as printed in the English edition, is in the [`en/`](en) folder. Folder names are the same in both versions; the table below links each pattern in both languages.*

- Le livre / the book : [houssembenslama.com/livres](https://www.houssembenslama.com/livres)
- Ebook en français : [Gumroad](https://hbenslama.gumroad.com/l/the-scaling-edge) · English ebook: [Gumroad](https://hbenslama.gumroad.com/l/the-scaling-edge-en)

## Lancer le code · Running the code

Go 1.24 ou plus récent / Go 1.24 or later.

```bash
git clone https://github.com/hbenslama/the-scaling-edge.git
cd the-scaling-edge/p063-disjoncteur      # English: cd the-scaling-edge/en/p063-disjoncteur
go test -v ./...
```

Tous les modules / every module :

```bash
./test.sh
```

Les fichiers `example_test.go` sont les exemples imprimés dans le livre : `go test` vérifie que leur sortie est celle affichée. Le code est volontairement court. Il montre le mécanisme et ne remplace pas une bibliothèque de production.

*The `example_test.go` files are the examples printed in the book: `go test` checks that their output matches. The code is deliberately short. It shows the mechanism and does not replace a production library.*

## Les corrigés · The solutions

Les 245 exercices du livre sont corrigés dans [`corriges/`](corriges/README.md). *The book's 245 exercises are solved in [`solutions/`](solutions/README.md).*

## Les patterns · The patterns

### Chapitre 0 · Chapter 0

| | Français | English |
|---|---|---|
| P000 | [Les lois de l'échelle](p000-lois) | [The Laws of Scale](en/p000-lois) |

### I. Fondations et découpage · Foundations and Decomposition

| | Français | English |
|---|---|---|
| P001 | [Scalabilité horizontale](p001-scalabilite-horizontale) | [Horizontal Scaling](en/p001-scalabilite-horizontale) |
| P002 | [Service sans état](p002-service-sans-etat) | [Stateless Service](en/p002-service-sans-etat) |
| P003 | [Application douze facteurs](p003-douze-facteurs) | [Twelve-Factor App](en/p003-douze-facteurs) |
| P004 | [Monolithe modulaire](p004-monolithe-modulaire) | [Modular Monolith](en/p004-monolithe-modulaire) |
| P005 | [Contexte délimité](p005-contexte-delimite) | [Bounded Context](en/p005-contexte-delimite) |
| P006 | [Découpage par capacité métier](p006-capacite-metier) | [Decompose by Business Capability](en/p006-capacite-metier) |
| P007 | [Figuier étrangleur](p007-figuier-etrangleur) | [Strangler Fig](en/p007-figuier-etrangleur) |
| P008 | [Couche anticorruption](p008-couche-anticorruption) | [Anti-Corruption Layer](en/p008-couche-anticorruption) |
| P009 | [Architecture cellulaire](p009-architecture-cellulaire) | [Cell-Based Architecture](en/p009-architecture-cellulaire) |
| P010 | [Tampons de déploiement](p010-tampons-deploiement) | [Deployment Stamps](en/p010-tampons-deploiement) |

### II. Entrée du trafic et API · Traffic Entry and APIs

| | Français | English |
|---|---|---|
| P011 | [Répartiteur de charge](p011-repartiteur-de-charge) | [Load Balancer](en/p011-repartiteur-de-charge) |
| P012 | [Passerelle d'API](p012-passerelle-api) | [API Gateway](en/p012-passerelle-api) |
| P013 | [Backend pour frontend](p013-backend-pour-frontend) | [Backends for Frontends](en/p013-backend-pour-frontend) |
| P014 | [Agrégation par passerelle](p014-agregation-passerelle) | [Gateway Aggregation](en/p014-agregation-passerelle) |
| P015 | [Délestage par passerelle](p015-delestage-passerelle) | [Gateway Offloading](en/p015-delestage-passerelle) |
| P016 | [Routage par passerelle](p016-routage-passerelle) | [Gateway Routing](en/p016-routage-passerelle) |
| P017 | [Découverte de services](p017-decouverte-services) | [Service Discovery](en/p017-decouverte-services) |
| P018 | [Limitation de débit](p018-limitation-debit) | [Rate Limiting](en/p018-limitation-debit) |
| P019 | [Régulation et délestage](p019-regulation-delestage) | [Throttling and Load Shedding](en/p019-regulation-delestage) |
| P020 | [Contrat d'API d'abord et versionnement](p020-contrat-api) | [API-First Contracts and Versioning](en/p020-contrat-api) |

### III. Messagerie asynchrone · Asynchronous Messaging

| | Français | English |
|---|---|---|
| P021 | [File de messages](p021-file-de-messages) | [Message Queue](en/p021-file-de-messages) |
| P022 | [Publication et abonnement](p022-publication-abonnement) | [Publish-Subscribe](en/p022-publication-abonnement) |
| P023 | [Consommateurs concurrents](p023-consommateurs-concurrents) | [Competing Consumers](en/p023-consommateurs-concurrents) |
| P024 | [Lissage de charge par file](p024-lissage-charge) | [Queue-Based Load Leveling](en/p024-lissage-charge) |
| P025 | [File prioritaire](p025-file-prioritaire) | [Priority Queue](en/p025-file-prioritaire) |
| P026 | [Ticket de vestiaire](p026-ticket-vestiaire) | [Claim Check](en/p026-ticket-vestiaire) |
| P027 | [Tuyaux et filtres](p027-tuyaux-filtres) | [Pipes and Filters](en/p027-tuyaux-filtres) |
| P028 | [Requête et réponse asynchrones](p028-requete-asynchrone) | [Asynchronous Request-Reply](en/p028-requete-asynchrone) |
| P029 | [File des messages en échec](p029-messages-en-echec) | [Dead Letter Queue](en/p029-messages-en-echec) |
| P030 | [Consommateur idempotent](p030-consommateur-idempotent) | [Idempotent Consumer](en/p030-consommateur-idempotent) |

### IV. Architecture événementielle · Event-Driven Architecture

| | Français | English |
|---|---|---|
| P031 | [Notification d'événement](p031-notification-evenement) | [Event Notification](en/p031-notification-evenement) |
| P032 | [État porté par l'événement](p032-etat-porte-evenement) | [Event-Carried State Transfer](en/p032-etat-porte-evenement) |
| P033 | [Event Sourcing](p033-event-sourcing) | [Event Sourcing](en/p033-event-sourcing) |
| P034 | [CQRS](p034-cqrs) | [CQRS](en/p034-cqrs) |
| P035 | [Boîte d'envoi transactionnelle](p035-boite-envoi) | [Transactional Outbox](en/p035-boite-envoi) |
| P036 | [Capture des changements de données](p036-capture-changements) | [Change Data Capture](en/p036-capture-changements) |
| P037 | [Saga orchestrée](p037-saga-orchestree) | [Orchestrated Saga](en/p037-saga-orchestree) |
| P038 | [Saga chorégraphiée](p038-saga-choregraphiee) | [Choreographed Saga](en/p038-saga-choregraphiee) |
| P039 | [Journal d'événements partitionné](p039-journal-partitionne) | [Partitioned Event Log](en/p039-journal-partitionne) |
| P040 | [Registre de schémas et évolution](p040-registre-schemas) | [Schema Registry and Evolution](en/p040-registre-schemas) |

### V. Données à l'échelle · Data at Scale

| | Français | English |
|---|---|---|
| P041 | [Base par service](p041-base-par-service) | [Database per Service](en/p041-base-par-service) |
| P042 | [Réplicas en lecture](p042-replicas-lecture) | [Read Replicas](en/p042-replicas-lecture) |
| P043 | [Partitionnement horizontal](p043-partitionnement-horizontal) | [Sharding](en/p043-partitionnement-horizontal) |
| P044 | [Partitionnement vertical et fonctionnel](p044-partitionnement-vertical) | [Vertical and Functional Partitioning](en/p044-partitionnement-vertical) |
| P045 | [Persistance polyglotte](p045-persistance-polyglotte) | [Polyglot Persistence](en/p045-persistance-polyglotte) |
| P046 | [Vue matérialisée](p046-vue-materialisee) | [Materialized View](en/p046-vue-materialisee) |
| P047 | [Table d'index](p047-table-index) | [Index Table](en/p047-table-index) |
| P048 | [Clé de valet](p048-cle-valet) | [Valet Key](en/p048-cle-valet) |
| P049 | [Séparer transactionnel et analytique](p049-oltp-olap) | [Separating OLTP and OLAP](en/p049-oltp-olap) |
| P050 | [Cohérence à terme et CRDT](p050-crdt) | [Eventual Consistency and CRDTs](en/p050-crdt) |

### VI. Cache et performance · Caching and Performance

| | Français | English |
|---|---|---|
| P051 | [Cache à côté](p051-cache-a-cote) | [Cache-Aside](en/p051-cache-a-cote) |
| P052 | [Lecture et écriture traversantes](p052-lecture-ecriture-traversantes) | [Read-Through and Write-Through](en/p052-lecture-ecriture-traversantes) |
| P053 | [Écriture différée](p053-ecriture-differee) | [Write-Behind](en/p053-ecriture-differee) |
| P054 | [Réseau de diffusion de contenu](p054-reseau-diffusion) | [Content Delivery Network](en/p054-reseau-diffusion) |
| P055 | [Hébergement de contenu statique](p055-contenu-statique) | [Static Content Hosting](en/p055-contenu-statique) |
| P056 | [Invalidation de cache](p056-invalidation-cache) | [Cache Invalidation](en/p056-invalidation-cache) |
| P057 | [Fusion des requêtes](p057-fusion-requetes) | [Request Coalescing](en/p057-fusion-requetes) |
| P058 | [Pagination par curseur](p058-pagination-curseur) | [Cursor Pagination](en/p058-pagination-curseur) |
| P059 | [Regroupement des appels](p059-regroupement-appels) | [Request Batching](en/p059-regroupement-appels) |
| P060 | [Calcul en bordure](p060-calcul-bordure) | [Edge Computing](en/p060-calcul-bordure) |

### VII. Résilience · Resilience

| | Français | English |
|---|---|---|
| P061 | [Délai d'expiration](p061-delai-expiration) | [Timeout](en/p061-delai-expiration) |
| P062 | [Nouvel essai avec recul exponentiel et gigue](p062-nouvel-essai) | [Retry with Exponential Backoff and Jitter](en/p062-nouvel-essai) |
| P063 | [Disjoncteur](p063-disjoncteur) | [Circuit Breaker](en/p063-disjoncteur) |
| P064 | [Cloisons étanches](p064-cloisons-etanches) | [Bulkhead](en/p064-cloisons-etanches) |
| P065 | [Repli et dégradation maîtrisée](p065-repli) | [Fallback and Graceful Degradation](en/p065-repli) |
| P066 | [Point de santé surveillé](p066-point-de-sante) | [Health Endpoint Monitoring](en/p066-point-de-sante) |
| P067 | [Élection de chef](p067-election-chef) | [Leader Election](en/p067-election-chef) |
| P068 | [Transaction de compensation](p068-compensation) | [Compensating Transaction](en/p068-compensation) |
| P069 | [Clé d'idempotence d'API](p069-cle-idempotence) | [API Idempotency Key](en/p069-cle-idempotence) |
| P070 | [Ingénierie du chaos](p070-ingenierie-chaos) | [Chaos Engineering](en/p070-ingenierie-chaos) |

### VIII. Haute disponibilité et reprise · High Availability and Recovery

| | Français | English |
|---|---|---|
| P071 | [Redondance multizone](p071-multizone) | [Multi-AZ Redundancy](en/p071-multizone) |
| P072 | [Actif-passif multirégion](p072-actif-passif) | [Multi-Region Active-Passive](en/p072-actif-passif) |
| P073 | [Actif-actif multirégion](p073-actif-actif) | [Multi-Region Active-Active](en/p073-actif-actif) |
| P074 | [Géode](p074-geode) | [Geode](en/p074-geode) |
| P075 | [Sauvegardes testées et restauration à un instant donné](p075-sauvegardes) | [Tested Backups and Point-in-Time Recovery](en/p075-sauvegardes) |
| P076 | [Stratégie de reprise pilotée par RPO et RTO](p076-rpo-rto) | [Disaster Recovery Driven by RPO and RTO](en/p076-rpo-rto) |
| P077 | [Réplication interrégion](p077-replication-interregion) | [Cross-Region Replication](en/p077-replication-interregion) |
| P078 | [Réduction du rayon d'impact](p078-rayon-impact) | [Blast Radius Reduction](en/p078-rayon-impact) |
| P079 | [Stabilité statique](p079-stabilite-statique) | [Static Stability](en/p079-stabilite-statique) |
| P080 | [Partitionnement aléatoire](p080-partitionnement-aleatoire) | [Shuffle Sharding](en/p080-partitionnement-aleatoire) |

### IX. Sécurité by design · Security by Design

| | Français | English |
|---|---|---|
| P081 | [Zéro confiance](p081-zero-confiance) | [Zero Trust](en/p081-zero-confiance) |
| P082 | [Identité fédérée](p082-identite-federee) | [Federated Identity](en/p082-identite-federee) |
| P083 | [Gardien](p083-gardien) | [Gatekeeper](en/p083-gardien) |
| P084 | [Défense en profondeur](p084-defense-profondeur) | [Defense in Depth](en/p084-defense-profondeur) |
| P085 | [Moindre privilège](p085-moindre-privilege) | [Least Privilege](en/p085-moindre-privilege) |
| P086 | [Gestion et rotation des secrets](p086-secrets) | [Secrets Management and Rotation](en/p086-secrets) |
| P087 | [Chiffrement en transit et au repos](p087-chiffrement) | [Encryption in Transit and at Rest](en/p087-chiffrement) |
| P088 | [Authentification mutuelle entre services](p088-mtls) | [Mutual TLS Between Services](en/p088-mtls) |
| P089 | [Pare-feu applicatif et protection DDoS](p089-waf-ddos) | [Web Application Firewall and DDoS Protection](en/p089-waf-ddos) |
| P090 | [Journal d'audit immuable](p090-journal-audit) | [Immutable Audit Log](en/p090-journal-audit) |

### X. SaaS multi-tenant · Multi-Tenant SaaS

| | Français | English |
|---|---|---|
| P091 | [Isolation en silo](p091-silo) | [Silo Isolation](en/p091-silo) |
| P092 | [Mutualisation en pool](p092-pool) | [Pooled Tenancy](en/p092-pool) |
| P093 | [Modèle pont](p093-pont) | [Bridge Model](en/p093-pont) |
| P094 | [Routage selon le tenant](p094-routage-tenant) | [Tenant-Aware Routing](en/p094-routage-tenant) |
| P095 | [Maîtrise du voisin bruyant](p095-voisin-bruyant) | [Noisy Neighbor Mitigation](en/p095-voisin-bruyant) |
| P096 | [Contexte tenant et sécurité au niveau ligne](p096-securite-ligne) | [Tenant Context and Row-Level Security](en/p096-securite-ligne) |
| P097 | [Niveaux de service par offre](p097-niveaux-offre) | [Service Tiers per Plan](en/p097-niveaux-offre) |
| P098 | [Embarquement automatisé du tenant](p098-embarquement) | [Automated Tenant Onboarding](en/p098-embarquement) |
| P099 | [Drapeaux de fonctionnalité](p099-drapeaux) | [Feature Flags](en/p099-drapeaux) |
| P100 | [Mesure de consommation par tenant](p100-mesure-tenant) | [Per-Tenant Metering](en/p100-mesure-tenant) |

### XI. Calcul, déploiement et plateforme · Compute, Deployment and Platform

| | Français | English |
|---|---|---|
| P101 | [Conteneurs orchestrés](p101-conteneurs) | [Container Orchestration](en/p101-conteneurs) |
| P102 | [Fonctions serverless](p102-serverless) | [Serverless Functions](en/p102-serverless) |
| P103 | [Mise à l'échelle automatique réactive et prédictive](p103-autoscaling) | [Reactive and Predictive Autoscaling](en/p103-autoscaling) |
| P104 | [Side-car](p104-sidecar) | [Sidecar](en/p104-sidecar) |
| P105 | [Ambassadeur](p105-ambassadeur) | [Ambassador](en/p105-ambassadeur) |
| P106 | [Infrastructure décrite en code](p106-iac) | [Infrastructure as Code](en/p106-iac) |
| P107 | [Infrastructure immuable](p107-immuable) | [Immutable Infrastructure](en/p107-immuable) |
| P108 | [Déploiement bleu-vert](p108-bleu-vert) | [Blue-Green Deployment](en/p108-bleu-vert) |
| P109 | [Déploiement canari](p109-canari) | [Canary Release](en/p109-canari) |
| P110 | [GitOps](p110-gitops) | [GitOps](en/p110-gitops) |

### XII. Observabilité et gouvernance · Observability and Governance

| | Français | English |
|---|---|---|
| P111 | [Journaux structurés et corrélés](p111-journaux) | [Structured and Correlated Logs](en/p111-journaux) |
| P112 | [Traçage distribué](p112-tracage) | [Distributed Tracing](en/p112-tracage) |
| P113 | [Métriques RED et USE](p113-red-use) | [RED and USE Metrics](en/p113-red-use) |
| P114 | [Objectifs de niveau de service et budget d'erreur](p114-slo) | [Service Level Objectives and Error Budgets](en/p114-slo) |
| P115 | [Alertes sur symptômes](p115-alertes) | [Symptom-Based Alerting](en/p115-alertes) |
| P116 | [Surveillance synthétique](p116-synthetique) | [Synthetic Monitoring](en/p116-synthetique) |
| P117 | [Runbooks et remédiation automatisée](p117-runbooks) | [Runbooks and Automated Remediation](en/p117-runbooks) |
| P118 | [Magasin de configuration externe](p118-configuration) | [External Configuration Store](en/p118-configuration) |
| P119 | [Architecture pilotée par le coût](p119-cout) | [Cost-Aware Architecture](en/p119-cout) |
| P120 | [Décisions d'architecture et fonctions de conformité](p120-adr-conformite) | [Architecture Decisions and Fitness Functions](en/p120-adr-conformite) |

### XIII. Applications IA à l'échelle · AI Applications at Scale

| | Français | English |
|---|---|---|
| P121 | [Passerelle LLM](p121-passerelle-llm) | [LLM Gateway](en/p121-passerelle-llm) |
| P122 | [Cache sémantique](p122-cache-semantique) | [Semantic Cache](en/p122-cache-semantique) |
| P123 | [Génération augmentée par récupération](p123-rag) | [Retrieval-Augmented Generation](en/p123-rag) |
| P124 | [Recherche hybride vectorielle et lexicale](p124-recherche-hybride) | [Hybrid Vector and Keyword Search](en/p124-recherche-hybride) |
| P125 | [Routage et repli de modèles](p125-routage-modeles) | [Model Routing and Fallback](en/p125-routage-modeles) |
| P126 | [Garde-fous](p126-garde-fous) | [Guardrails](en/p126-garde-fous) |
| P127 | [Orchestration d'agents](p127-agents) | [Agent Orchestration](en/p127-agents) |
| P128 | [Humain dans la boucle](p128-humain-boucle) | [Human in the Loop](en/p128-humain-boucle) |
| P129 | [Évaluation continue et observabilité des LLM](p129-evaluation) | [Continuous Evaluation and LLM Observability](en/p129-evaluation) |
| P130 | [Inférence par lots asynchrone](p130-lots) | [Asynchronous Batch Inference](en/p130-lots) |

## Une erreur ? · Found a mistake?

Ouvrez une issue avec le numéro du pattern (P063, par exemple). *Open an issue with the pattern number.*

## Licence

[MIT](LICENSE). Le texte et les figures du livre ne sont pas couverts par cette licence. *The text and figures of the book are not covered by this license.*
