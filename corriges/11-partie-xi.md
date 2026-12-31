# Partie XI. Calcul, déploiement et plateforme

[Tous les corrigés](README.md) · [Read in English](../solutions/11-part-xi.md)

## P101 · Conteneurs orchestrés

### Exercice

**Énoncé.** Répartissez les répliques sur trois zones.

**Réponse courte.** Règle de répartition par zone (topologySpreadConstraints) avec un écart maximal de 1.

**Explication.** Le code place chaque réplique dans la zone la moins remplie. Le test montre le choix à faire quand une zone est pleine : ici, on place ailleurs (whenUnsatisfiable: ScheduleAnyway). Avec DoNotSchedule, la réplique resterait en attente : l'équilibre est garanti, pas la capacité. Kubernetes n'équilibre qu'au placement ; après la perte puis le retour d'une zone, il faut un redéploiement pour retrouver l'équilibre.

**Code testé :** [`p101-conteneurs/corrige_test.go`](../p101-conteneurs/corrige_test.go)


## P102 · Fonctions serverless

### Exercice

**Énoncé.** Refaites le calcul avec 1 Go et 50 ms.

**Réponse courte.** 1 Go et 50 ms donnent 0,05 Go-s par requête : 0,20 + 0,83 = 1,03 $ par million de requêtes. L’équilibre avec deux serveurs à 60 $ passe à environ 58 millions de requêtes par mois.

**Explication.** Calcul : 1 Go × 0,05 s = 0,05 Go-seconde par requête, × 1 million = 50 000 Go-s, × 0,0000166667 $ = 0,83 $. Plus 0,20 $ de requêtes : 1,03 $. Puis 60 / 1,03 = 58 millions. Comparé à la fiche (équilibre à 32 millions), diviser la durée par deux a presque doublé le seuil. Optimiser le temps d'exécution est donc le premier levier. Ces prix sont des hypothèses : remplacez-les.


## P103 · Mise à l'échelle automatique réactive et prédictive

### Question 1

**Énoncé.** 40 instances à 85 % de CPU, cible 60 % : combien en faut-il ?

**Réponse courte.** 40 × 0,85 / 0,6 = 56,7, arrondi à 57 instances.

**Explication.** Vérification : 57 instances portent la même charge (40 × 85 % = 34 instances pleines), soit 34 / 57 = 59,6 %, sous la cible. On arrondit toujours au-dessus. Cette formule suppose que la charge se répartit et que le CPU est bien la limite : si l'API attend la base, passer à 57 instances ajoute des connexions et aggrave le problème.

### Question 2

**Énoncé.** Pourquoi une panne en amont peut-elle provoquer une saturation au retour du service ?

**Réponse courte.** La panne fait baisser le trafic ; l’autoscaling retire des instances ; au retour, la file et les nouveaux essais arrivent sur une capacité réduite.

**Explication.** Parades : un minimum calculé sur le trafic habituel de l'heure, pas sur l'instant ; une descente lente, sur 10 à 15 minutes ; et la règle « ne pas réduire si le taux d'erreurs est anormal ». Côté clients, la gigue et le budget de nouveaux essais (P062) étalent le retour. Rejouez l'incident : coupez l'amont 20 minutes en recette et observez la reprise.

### Exercice

**Énoncé.** Ajoutez une métrique de longueur de file aux décisions.

**Réponse courte.** Ajouter un calcul par la file : instances = messages en attente / (débit par instance × délai cible), et prendre le maximum avec la recommandation CPU.

**Explication.** Le test montre pourquoi le CPU ne suffit pas : des consommateurs qui attendent un tiers sont à 20 % de CPU avec 9 000 messages en retard. On prend le maximum des deux signaux, borné par un plafond qui protège la base. Utilisez l'âge du plus vieux message plutôt que le nombre si les traitements ont des durées très différentes.

**Code testé :** [`p103-autoscaling/corrige_test.go`](../p103-autoscaling/corrige_test.go)


## P104 · Side-car

### Exercice

**Énoncé.** Ajoutez au side-car une métrique de latence par chemin.

**Réponse courte.** Mesurer la durée de chaque requête et l’ajouter à un histogramme par chemin.

**Explication.** Latency range les durées dans des classes, ce qui permet d'additionner les mesures de plusieurs instances ; une moyenne ou un 99e centile calculé sur place ne s'additionne pas. Le point important est template : 500 billets différents ne font qu'une série, /tickets/{id}. Sans cela, chaque identifiant crée une série et la facture de supervision explose.

**Code testé :** [`p104-sidecar/corrige_test.go`](../p104-sidecar/corrige_test.go)


## P105 · Ambassadeur

### Exercice

**Énoncé.** Ajoutez un disjoncteur (P063) par réplique.

**Réponse courte.** Un disjoncteur par réplique : une réplique ouverte est sautée par le tourniquet.

**Explication.** Pick saute les répliques écartées, Report compte trois échecs de suite avant d'écarter dix secondes. Dans le test, la réplique malade ne reçoit que 3 appels sur 90. Quand toutes sont écartées, l'échec est immédiat. Attention à une panne commune : si toutes les répliques échouent à cause d'une base, les écarter toutes n'aide pas ; certains proxys en gardent la moitié en service pour cette raison.

**Code testé :** [`p105-ambassadeur/corrige_test.go`](../p105-ambassadeur/corrige_test.go)


## P106 · Infrastructure décrite en code

### Exercice

**Énoncé.** Ajoutez une protection qui bloque toute suppression de base.

**Réponse courte.** Refuser un plan qui contient une suppression de base, sauf avec une exception écrite.

**Explication.** Protect lit le plan et refuse toute ligne « supprimer db/… » sans dérogation nominative. Le cas fréquent n'est pas la suppression voulue, mais le renommage : l'outil le voit comme une suppression suivie d'une création. Ajoutez deux protections indépendantes : deletion_protection chez le fournisseur et prevent_destroy dans le code. La règle du pipeline seule peut être contournée par une application manuelle.

**Code testé :** [`p106-iac/corrige_test.go`](../p106-iac/corrige_test.go)


## P107 · Infrastructure immuable

### Exercice

**Énoncé.** Limitez Roll à une instance hors service à la fois.

**Réponse courte.** Un lot d’une instance à la fois : lancer la nouvelle, attendre la santé, retirer l’ancienne.

**Explication.** Roll accepte déjà la taille du lot. Capacity rejoue le plan et montre ce que l'on paie : avec un lot de 1, quatre instances restent en service et une seule est ajoutée ; avec un lot de 4, le service tient aussi, mais il faut quatre machines de plus. Comme la nouvelle est lancée avant que l'ancienne parte, aucune instance ne manque. Si les places sont limitées, on inverse, et la capacité baisse de un.

**Code testé :** [`p107-immuable/corrige_test.go`](../p107-immuable/corrige_test.go)


## P108 · Déploiement bleu-vert

### Exercice

**Énoncé.** Ajoutez une bascule partielle à 10 %, puis 100 %.

**Réponse courte.** Un poids par environnement dans le routeur, 10 % puis 100 %.

**Explication.** Weighted choisit d'après l'empreinte de l'utilisateur : la même personne reste dans le même environnement pendant tout l'essai. Le test vérifie deux passages identiques à 10 %, puis 100 %, puis le retour à 0. Avec 10 %, les deux versions écrivent en même temps dans la base : le schéma doit convenir aux deux. À ce stade, c'est déjà un canari (P109) ; ajoutez-lui un juge.

**Code testé :** [`p108-bleu-vert/corrige_test.go`](../p108-bleu-vert/corrige_test.go)


## P109 · Déploiement canari

### Exercice

**Énoncé.** Ajoutez un palier minimum de 30 minutes.

**Réponse courte.** Une durée minimale par palier : ne pas juger avant 30 minutes.

**Explication.** Step distingue trois verdicts. Une panne arrête tout de suite, même au bout de cinq minutes ; un bon résultat attend trente minutes ; un échantillon trop petit attend, même après deux heures. La durée minimale sert à voir ce qui met du temps à apparaître : fuite de mémoire, cache froid, tâche lancée tous les quarts d'heure. Prévoyez une durée maximale, sinon un palier sans trafic dure toujours.

**Code testé :** [`p109-canari/corrige_test.go`](../p109-canari/corrige_test.go)


## P110 · GitOps

### Exercice

**Énoncé.** Ajoutez une alerte si la synchronisation est suspendue plus d’une heure.

**Réponse courte.** Alerte si la synchronisation est suspendue depuis plus d’une heure.

**Explication.** SuspendedTooLong liste chaque application avec la durée de suspension. Pendant ce temps, un correctif fusionné n'arrive pas en production et personne ne le voit. Le message doit nommer qui a suspendu et pourquoi : exigez un motif au moment de couper. Avec Argo CD, la même alerte s'écrit à partir de l'état de synchronisation exporté dans les métriques.

**Code testé :** [`p110-gitops/corrige_test.go`](../p110-gitops/corrige_test.go)


## Synthèse de la partie XI

### Question 1

**Énoncé.** Quelle métrique et quelle cible choisissez-vous pour l’autoscaling de l’API ? Que prévoyez-vous ?

**Réponse courte.** Requêtes par instance, cible à 60 %. Prévision des heures de pointe, minimum par zone.

**Explication.** Pourquoi pas le CPU : une API qui attend une banque ou une base a un CPU bas et des clients qui patientent. Mesurez d'abord combien de requêtes par seconde une instance tient sous l'objectif de latence, par exemple 200, puis visez 120. La prévision vient de l'historique de la même heure les semaines passées, plus les événements connus : jour de paie, échéance fiscale.

### Question 2

**Énoncé.** Les factures : fonctions, conteneurs ou serveurs ? Justifiez par un calcul.

**Réponse courte.** Les factures ne servent qu’une nuit par mois : des fonctions, ou des conteneurs en tâche planifiée, plutôt que deux serveurs payés toute l’année.

**Explication.** Exemple de calcul : 200 000 factures, 2 secondes et 1 Go chacune, soit 400 000 Go-secondes, environ 6,70 $ par mois au tarif de la fiche. Deux serveurs permanents coûtent 60 $. Des conteneurs planifiés conviennent mieux si une facture dépasse la durée maximale d'une fonction ou demande une bibliothèque lourde. Vérifiez la base : mille fonctions en parallèle ouvrent mille connexions.

### Question 3

**Énoncé.** Dans quel ordre introduisez-vous infrastructure en code, images immuables et GitOps ?

**Réponse courte.** Infrastructure en code, puis images immuables, puis GitOps.

**Explication.** Chaque étape rend la suivante possible : sans infrastructure décrite, on ne sait pas quoi reconstruire ; sans images immuables, GitOps synchroniserait des serveurs modifiés à la main. Étape finie quand : 1. un environnement complet se recrée en une commande ; 2. plus personne ne se connecte en SSH ; 3. un changement fait à la main disparaît tout seul. Comptez un trimestre par étape.

### Question 4

**Énoncé.** Bleu-vert ou canari pour l’API ? Que faites-vous des migrations ?

**Réponse courte.** Canari, avec des migrations en plusieurs étapes compatibles.

**Explication.** Exemple de renommage de colonne : ajouter la nouvelle ; écrire dans les deux ; recopier l'ancien contenu ; lire la nouvelle ; cesser d'écrire l'ancienne ; la supprimer. Une livraison par étape, chacune réversible. Le bleu-vert demande la même discipline, car le retour arrière doit fonctionner après la bascule. Il reste préférable si le trafic est trop faible pour juger un canari.

### Projet

**Énoncé.** Écrivez les seuils d’arrêt du canari et le chemin d’urgence par le dépôt.

**Réponse courte.** Arrêt si les erreurs dépassent celles de la version en service de 0,5 point ou si le p99 augmente de 20 %. Chemin d’urgence : fusion accélérée dans le dépôt, revue après coup.

**Explication.** Avec les nombres de la fiche : version en service à 0,3 % d'erreurs, arrêt au-delà de 0,8 % ; p99 à 200 ms, arrêt au-delà de 240 ms ; 500 requêtes au moins avant de juger. Chemin d'urgence : une étiquette « urgence » sur la demande de fusion, un seul relecteur, les tests rapides seulement, canari de cinq minutes. Le canari reste : une correction faite sous pression est la plus risquée.
