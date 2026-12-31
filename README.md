# The Scaling Edge : le code compagnon

Le code Go du livre **The Scaling Edge, 130 patterns pour des architectures cloud scalables, sécurisées et sûres**, de Houssem Ben Slama. Un module par pattern, sans dépendance externe, avec ses tests.

*English: this is the Go companion code for **The Scaling Edge: 130 Patterns for Scalable, Secure and Reliable Cloud Architectures**. One module per pattern, no external dependency, with tests. Folder names and comments are in French; the table below gives the English name of each pattern.*

- Le livre / the book : [houssembenslama.com/livres](https://www.houssembenslama.com/livres)
- Ebook en français : [Gumroad](https://hbenslama.gumroad.com/l/the-scaling-edge) · English ebook: [Gumroad](https://hbenslama.gumroad.com/l/the-scaling-edge-en)

## Lancer le code · Running the code

Go 1.24 ou plus récent / Go 1.24 or later.

```bash
git clone https://github.com/hbenslama/the-scaling-edge.git
cd the-scaling-edge/p063-disjoncteur
go test -v ./...
```

Tous les modules / every module :

```bash
./test.sh
```

Les fichiers `example_test.go` sont les exemples imprimés dans le livre : `go test` vérifie que leur sortie est celle affichée. Le code est volontairement court. Il montre le mécanisme et ne remplace pas une bibliothèque de production.

*The `example_test.go` files are the examples printed in the book: `go test` checks that their output matches. The code is deliberately short. It shows the mechanism and does not replace a production library.*

## Les patterns · The patterns

### Chapitre 0 · Chapter 0

| | Français | English |
|---|---|---|
| [P000](p000-lois) | Les lois de l'échelle | The Laws of Scale |

### I. Fondations et découpage · Foundations and Decomposition

| | Français | English |
|---|---|---|
| [P001](p001-scalabilite-horizontale) | Scalabilité horizontale | Horizontal Scaling |
| [P002](p002-service-sans-etat) | Service sans état | Stateless Service |
| [P003](p003-douze-facteurs) | Application douze facteurs | Twelve-Factor App |
| [P004](p004-monolithe-modulaire) | Monolithe modulaire | Modular Monolith |
| [P005](p005-contexte-delimite) | Contexte délimité | Bounded Context |
| [P006](p006-capacite-metier) | Découpage par capacité métier | Decompose by Business Capability |
| [P007](p007-figuier-etrangleur) | Figuier étrangleur | Strangler Fig |
| [P008](p008-couche-anticorruption) | Couche anticorruption | Anti-Corruption Layer |
| [P009](p009-architecture-cellulaire) | Architecture cellulaire | Cell-Based Architecture |
| [P010](p010-tampons-deploiement) | Tampons de déploiement | Deployment Stamps |

### II. Entrée du trafic et API · Traffic Entry and APIs

| | Français | English |
|---|---|---|
| [P011](p011-repartiteur-de-charge) | Répartiteur de charge | Load Balancer |
| [P012](p012-passerelle-api) | Passerelle d'API | API Gateway |
| [P013](p013-backend-pour-frontend) | Backend pour frontend | Backends for Frontends |
| [P014](p014-agregation-passerelle) | Agrégation par passerelle | Gateway Aggregation |
| [P015](p015-delestage-passerelle) | Délestage par passerelle | Gateway Offloading |
| [P016](p016-routage-passerelle) | Routage par passerelle | Gateway Routing |
| [P017](p017-decouverte-services) | Découverte de services | Service Discovery |
| [P018](p018-limitation-debit) | Limitation de débit | Rate Limiting |
| [P019](p019-regulation-delestage) | Régulation et délestage | Throttling and Load Shedding |
| [P020](p020-contrat-api) | Contrat d'API d'abord et versionnement | API-First Contracts and Versioning |

### III. Messagerie asynchrone · Asynchronous Messaging

| | Français | English |
|---|---|---|
| [P021](p021-file-de-messages) | File de messages | Message Queue |
| [P022](p022-publication-abonnement) | Publication et abonnement | Publish-Subscribe |
| [P023](p023-consommateurs-concurrents) | Consommateurs concurrents | Competing Consumers |
| [P024](p024-lissage-charge) | Lissage de charge par file | Queue-Based Load Leveling |
| [P025](p025-file-prioritaire) | File prioritaire | Priority Queue |
| [P026](p026-ticket-vestiaire) | Ticket de vestiaire | Claim Check |
| [P027](p027-tuyaux-filtres) | Tuyaux et filtres | Pipes and Filters |
| [P028](p028-requete-asynchrone) | Requête et réponse asynchrones | Asynchronous Request-Reply |
| [P029](p029-messages-en-echec) | File des messages en échec | Dead Letter Queue |
| [P030](p030-consommateur-idempotent) | Consommateur idempotent | Idempotent Consumer |

### IV. Architecture événementielle · Event-Driven Architecture

| | Français | English |
|---|---|---|
| [P031](p031-notification-evenement) | Notification d'événement | Event Notification |
| [P032](p032-etat-porte-evenement) | État porté par l'événement | Event-Carried State Transfer |
| [P033](p033-event-sourcing) | Event Sourcing | Event Sourcing |
| [P034](p034-cqrs) | CQRS | CQRS |
| [P035](p035-boite-envoi) | Boîte d'envoi transactionnelle | Transactional Outbox |
| [P036](p036-capture-changements) | Capture des changements de données | Change Data Capture |
| [P037](p037-saga-orchestree) | Saga orchestrée | Orchestrated Saga |
| [P038](p038-saga-choregraphiee) | Saga chorégraphiée | Choreographed Saga |
| [P039](p039-journal-partitionne) | Journal d'événements partitionné | Partitioned Event Log |
| [P040](p040-registre-schemas) | Registre de schémas et évolution | Schema Registry and Evolution |

### V. Données à l'échelle · Data at Scale

| | Français | English |
|---|---|---|
| [P041](p041-base-par-service) | Base par service | Database per Service |
| [P042](p042-replicas-lecture) | Réplicas en lecture | Read Replicas |
| [P043](p043-partitionnement-horizontal) | Partitionnement horizontal | Sharding |
| [P044](p044-partitionnement-vertical) | Partitionnement vertical et fonctionnel | Vertical and Functional Partitioning |
| [P045](p045-persistance-polyglotte) | Persistance polyglotte | Polyglot Persistence |
| [P046](p046-vue-materialisee) | Vue matérialisée | Materialized View |
| [P047](p047-table-index) | Table d'index | Index Table |
| [P048](p048-cle-valet) | Clé de valet | Valet Key |
| [P049](p049-oltp-olap) | Séparer transactionnel et analytique | Separating OLTP and OLAP |
| [P050](p050-crdt) | Cohérence à terme et CRDT | Eventual Consistency and CRDTs |

### VI. Cache et performance · Caching and Performance

| | Français | English |
|---|---|---|
| [P051](p051-cache-a-cote) | Cache à côté | Cache-Aside |
| [P052](p052-lecture-ecriture-traversantes) | Lecture et écriture traversantes | Read-Through and Write-Through |
| [P053](p053-ecriture-differee) | Écriture différée | Write-Behind |
| [P054](p054-reseau-diffusion) | Réseau de diffusion de contenu | Content Delivery Network |
| [P055](p055-contenu-statique) | Hébergement de contenu statique | Static Content Hosting |
| [P056](p056-invalidation-cache) | Invalidation de cache | Cache Invalidation |
| [P057](p057-fusion-requetes) | Fusion des requêtes | Request Coalescing |
| [P058](p058-pagination-curseur) | Pagination par curseur | Cursor Pagination |
| [P059](p059-regroupement-appels) | Regroupement des appels | Request Batching |
| [P060](p060-calcul-bordure) | Calcul en bordure | Edge Computing |

### VII. Résilience · Resilience

| | Français | English |
|---|---|---|
| [P061](p061-delai-expiration) | Délai d'expiration | Timeout |
| [P062](p062-nouvel-essai) | Nouvel essai avec recul exponentiel et gigue | Retry with Exponential Backoff and Jitter |
| [P063](p063-disjoncteur) | Disjoncteur | Circuit Breaker |
| [P064](p064-cloisons-etanches) | Cloisons étanches | Bulkhead |
| [P065](p065-repli) | Repli et dégradation maîtrisée | Fallback and Graceful Degradation |
| [P066](p066-point-de-sante) | Point de santé surveillé | Health Endpoint Monitoring |
| [P067](p067-election-chef) | Élection de chef | Leader Election |
| [P068](p068-compensation) | Transaction de compensation | Compensating Transaction |
| [P069](p069-cle-idempotence) | Clé d'idempotence d'API | API Idempotency Key |
| [P070](p070-ingenierie-chaos) | Ingénierie du chaos | Chaos Engineering |

### VIII. Haute disponibilité et reprise · High Availability and Recovery

| | Français | English |
|---|---|---|
| [P071](p071-multizone) | Redondance multizone | Multi-AZ Redundancy |
| [P072](p072-actif-passif) | Actif-passif multirégion | Multi-Region Active-Passive |
| [P073](p073-actif-actif) | Actif-actif multirégion | Multi-Region Active-Active |
| [P074](p074-geode) | Géode | Geode |
| [P075](p075-sauvegardes) | Sauvegardes testées et restauration à un instant donné | Tested Backups and Point-in-Time Recovery |
| [P076](p076-rpo-rto) | Stratégie de reprise pilotée par RPO et RTO | Disaster Recovery Driven by RPO and RTO |
| [P077](p077-replication-interregion) | Réplication interrégion | Cross-Region Replication |
| [P078](p078-rayon-impact) | Réduction du rayon d'impact | Blast Radius Reduction |
| [P079](p079-stabilite-statique) | Stabilité statique | Static Stability |
| [P080](p080-partitionnement-aleatoire) | Partitionnement aléatoire | Shuffle Sharding |

### IX. Sécurité by design · Security by Design

| | Français | English |
|---|---|---|
| [P081](p081-zero-confiance) | Zéro confiance | Zero Trust |
| [P082](p082-identite-federee) | Identité fédérée | Federated Identity |
| [P083](p083-gardien) | Gardien | Gatekeeper |
| [P084](p084-defense-profondeur) | Défense en profondeur | Defense in Depth |
| [P085](p085-moindre-privilege) | Moindre privilège | Least Privilege |
| [P086](p086-secrets) | Gestion et rotation des secrets | Secrets Management and Rotation |
| [P087](p087-chiffrement) | Chiffrement en transit et au repos | Encryption in Transit and at Rest |
| [P088](p088-mtls) | Authentification mutuelle entre services | Mutual TLS Between Services |
| [P089](p089-waf-ddos) | Pare-feu applicatif et protection DDoS | Web Application Firewall and DDoS Protection |
| [P090](p090-journal-audit) | Journal d'audit immuable | Immutable Audit Log |

### X. SaaS multi-tenant · Multi-Tenant SaaS

| | Français | English |
|---|---|---|
| [P091](p091-silo) | Isolation en silo | Silo Isolation |
| [P092](p092-pool) | Mutualisation en pool | Pooled Tenancy |
| [P093](p093-pont) | Modèle pont | Bridge Model |
| [P094](p094-routage-tenant) | Routage selon le tenant | Tenant-Aware Routing |
| [P095](p095-voisin-bruyant) | Maîtrise du voisin bruyant | Noisy Neighbor Mitigation |
| [P096](p096-securite-ligne) | Contexte tenant et sécurité au niveau ligne | Tenant Context and Row-Level Security |
| [P097](p097-niveaux-offre) | Niveaux de service par offre | Service Tiers per Plan |
| [P098](p098-embarquement) | Embarquement automatisé du tenant | Automated Tenant Onboarding |
| [P099](p099-drapeaux) | Drapeaux de fonctionnalité | Feature Flags |
| [P100](p100-mesure-tenant) | Mesure de consommation par tenant | Per-Tenant Metering |

### XI. Calcul, déploiement et plateforme · Compute, Deployment and Platform

| | Français | English |
|---|---|---|
| [P101](p101-conteneurs) | Conteneurs orchestrés | Container Orchestration |
| [P102](p102-serverless) | Fonctions serverless | Serverless Functions |
| [P103](p103-autoscaling) | Mise à l'échelle automatique réactive et prédictive | Reactive and Predictive Autoscaling |
| [P104](p104-sidecar) | Side-car | Sidecar |
| [P105](p105-ambassadeur) | Ambassadeur | Ambassador |
| [P106](p106-iac) | Infrastructure décrite en code | Infrastructure as Code |
| [P107](p107-immuable) | Infrastructure immuable | Immutable Infrastructure |
| [P108](p108-bleu-vert) | Déploiement bleu-vert | Blue-Green Deployment |
| [P109](p109-canari) | Déploiement canari | Canary Release |
| [P110](p110-gitops) | GitOps | GitOps |

### XII. Observabilité et gouvernance · Observability and Governance

| | Français | English |
|---|---|---|
| [P111](p111-journaux) | Journaux structurés et corrélés | Structured and Correlated Logs |
| [P112](p112-tracage) | Traçage distribué | Distributed Tracing |
| [P113](p113-red-use) | Métriques RED et USE | RED and USE Metrics |
| [P114](p114-slo) | Objectifs de niveau de service et budget d'erreur | Service Level Objectives and Error Budgets |
| [P115](p115-alertes) | Alertes sur symptômes | Symptom-Based Alerting |
| [P116](p116-synthetique) | Surveillance synthétique | Synthetic Monitoring |
| [P117](p117-runbooks) | Runbooks et remédiation automatisée | Runbooks and Automated Remediation |
| [P118](p118-configuration) | Magasin de configuration externe | External Configuration Store |
| [P119](p119-cout) | Architecture pilotée par le coût | Cost-Aware Architecture |
| [P120](p120-adr-conformite) | Décisions d'architecture et fonctions de conformité | Architecture Decisions and Fitness Functions |

### XIII. Applications IA à l'échelle · AI Applications at Scale

| | Français | English |
|---|---|---|
| [P121](p121-passerelle-llm) | Passerelle LLM | LLM Gateway |
| [P122](p122-cache-semantique) | Cache sémantique | Semantic Cache |
| [P123](p123-rag) | Génération augmentée par récupération | Retrieval-Augmented Generation |
| [P124](p124-recherche-hybride) | Recherche hybride vectorielle et lexicale | Hybrid Vector and Keyword Search |
| [P125](p125-routage-modeles) | Routage et repli de modèles | Model Routing and Fallback |
| [P126](p126-garde-fous) | Garde-fous | Guardrails |
| [P127](p127-agents) | Orchestration d'agents | Agent Orchestration |
| [P128](p128-humain-boucle) | Humain dans la boucle | Human in the Loop |
| [P129](p129-evaluation) | Évaluation continue et observabilité des LLM | Continuous Evaluation and LLM Observability |
| [P130](p130-lots) | Inférence par lots asynchrone | Asynchronous Batch Inference |

## Une erreur ? · Found a mistake?

Ouvrez une issue avec le numéro du pattern (P063, par exemple). *Open an issue with the pattern number.*

## Licence

[MIT](LICENSE). Le texte et les figures du livre ne sont pas couverts par cette licence. *The text and figures of the book are not covered by this license.*
