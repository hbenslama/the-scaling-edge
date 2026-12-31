# Partie VIII. Haute disponibilité et reprise

[Tous les corrigés](README.md) · [Read in English](../solutions/08-part-viii.md)

## P071 · Redondance multizone

### Exercice

**Énoncé.** Calculez le coût de 4 zones contre 3.

**Réponse courte.** Pour survivre à la perte d’une zone, on provisionne N/(N−1) fois la charge : 150 % avec 3 zones, 133 % avec 4. Quatre zones coûtent moins de surcapacité, mais plus de trafic entre zones.

**Explication.** Avec une charge de 9 000 requêtes par seconde : 3 zones demandent 4 500 par zone, donc 13 500 en tout ; 4 zones, 3 000 par zone, donc 12 000. L'économie est de 11 % sur le calcul. En face : une copie de plus des données et du trafic entre zones facturé. Pour une petite charge, trois zones restent souvent moins chères. Refaites le calcul avec vos tarifs.


## P072 · Actif-passif multirégion

### Exercice

**Énoncé.** Écrivez le runbook de bascule de Scena.

**Réponse courte.** Déclencheur ; décision ; geler les écritures ; promouvoir le réplica ; basculer le DNS ; vérifier par sondes ; prévenir ; et le retour, écrit de même.

**Explication.** Chaque ligne du runbook porte une commande exacte, la durée attendue et ce qui prouve qu'elle a réussi. Exemple : « 3. Geler les écritures : flag set orders.readonly=true. 30 s. Preuve : POST /orders répond 503. » La décision a un nom et un remplaçant. Le point le plus oublié : empêcher l'ancienne région de reprendre seule les écritures quand elle revient.


## P073 · Actif-actif multirégion

### Question 1

**Énoncé.** Pourquoi les places d’un concert ne peuvent-elles pas être écrites dans deux régions ?

**Réponse courte.** Deux régions vendraient la même place en même temps ; la place doit avoir une seule région propriétaire.

**Explication.** La vérification « place libre ? » se fait en local, en quelques millisecondes, alors que l'autre région n'apprend la vente qu'après 80 ms ou plus. Pendant ce temps, elle vend la même place. Un CRDT ne sauve rien : il fait converger les deux ventes, il ne peut pas en refuser une. Attachez donc chaque concert à une région, pas chaque acheteur.

### Question 2

**Énoncé.** Trois régions à 55 % de charge : que se passe-t-il à la perte de l’une ?

**Réponse courte.** Les deux restantes portent 1,65 fois la charge d’une région, soit 82,5 % chacune : on tient, sans marge. Au-delà de 66 % par région, on sature.

**Explication.** La formule : après la perte d'une région sur N, la charge devient N / (N − 1) fois la charge. Pour rester sous 80 % avec trois régions, visez donc 53 % en temps normal. À 55 %, le seuil est dépassé de peu, et les nouveaux essais des clients s'ajoutent. N'attendez pas l'autoscaling : pendant une panne régionale, tout le monde demande des machines en même temps.

### Exercice

**Énoncé.** Ajoutez le retour d’un utilisateur dans sa région d’origine après la panne.

**Réponse courte.** Une fois la région rétablie et saine, réaffecter l’utilisateur à sa région d’origine à sa prochaine session, jamais au milieu d’un achat.

**Explication.** Homes retient la région d'origine au moment de l'évacuation, ce que le routeur de la fiche efface. Le retour se fait à l'ouverture d'une session, si la région est saine et si aucun achat n'est en cours. Condition avant de la déclarer saine : ses données ont rattrapé celles écrites ailleurs. Étalez aussi les retours, sinon tous arrivent dans la même minute.

**Code testé :** [`p073-actif-actif/corrige_test.go`](../p073-actif-actif/corrige_test.go)


## P074 · Géode

### Exercice

**Énoncé.** Classez les données de Scena : géode ou attache ?

**Réponse courte.** Géode : catalogue, fiches, sessions. Attache à une région : commandes, places, paiements, données personnelles soumises à résidence.

**Explication.** Deux questions suffisent. Deux régions peuvent-elles modifier cette donnée en même temps sans conflit grave ? Oui pour une fiche de concert ou une préférence : géode. Non pour une place ou un paiement : attache. La loi impose-t-elle un lieu ? Si oui, attache, quelle que soit la première réponse. Une session peut être en géode si on accepte de se reconnecter après une panne.


## P075 · Sauvegardes testées et restauration à un instant donné

### Exercice

**Énoncé.** Automatisez une restauration hebdomadaire vérifiée.

**Réponse courte.** Tâche planifiée : restaurer la dernière sauvegarde dans un environnement vide, lancer des requêtes de contrôle, mesurer la durée, alerter en cas d’échec.

**Explication.** Requêtes de contrôle utiles : nombre de commandes de la veille à comparer à un chiffre noté en production, date de la commande la plus récente (elle donne le RPO réel), somme des montants d'un jour. Notez aussi la durée : c'est votre RTO mesuré. Détruisez ensuite l'environnement, qui contient de vraies données personnelles. L'alerte doit aussi partir si la tâche n'a pas tourné.


## P076 · Stratégie de reprise pilotée par RPO et RTO

### Exercice

**Énoncé.** Fixez RPO et RTO pour les dix services de Scena.

**Réponse courte.** Paiements et places : RPO proche de zéro, RTO 15 minutes. Comptes : RPO 5 minutes, RTO 1 heure. Recherche et recommandations : reconstructibles, RTO 4 heures.

**Explication.** Méthode : pour chaque service, demandez au métier le coût d'une heure d'arrêt et celui d'une heure de données perdues, puis lisez la stratégie dans le tableau de la fiche. Vérifiez les dépendances : un RTO de 15 minutes pour la vente est impossible si les comptes, dont elle a besoin, sont à 1 heure. Le service le plus lent fixe le délai de la chaîne.


## P077 · Réplication interrégion

### Exercice

**Énoncé.** Réconciliez les commandes restées à Paris.

**Réponse courte.** Lister les commandes écrites à Paris après la dernière position répliquée, les rejouer dans la région de secours avec leur clé d’idempotence, signaler les conflits.

**Explication.** Reconcile trie en trois : déjà répliquée ou refaite par le client avec la même clé, on ignore ; place encore libre, on rejoue ; place revendue entre-temps, conflit pour un humain. Le test contient un exemple de chaque et vérifie qu'un second passage ne fait rien. Pour les conflits, le client a peut-être payé : la réponse est un remboursement ou un surclassement, décidé avant l'incident.

**Code testé :** [`p077-replication-interregion/corrige_test.go`](../p077-replication-interregion/corrige_test.go)


## P078 · Réduction du rayon d'impact

### Exercice

**Énoncé.** Découpez Scena en quatre cellules.

**Réponse courte.** Quatre cellules par hachage de l’organisateur, une cellule réservée aux grands, livraisons cellule par cellule.

**Explication.** Équilibrez d'après la charge mesurée, pas le nombre d'organisateurs : dix petites salles pèsent moins qu'un festival. Livrez d'abord dans la cellule la plus calme, attendez une heure, puis continuez. Une panne touche alors un quart des organisateurs au plus. Vérifiez qu'il ne reste aucun composant commun caché : base, cache, file ou clé partagés annulent le découpage.


## P079 · Stabilité statique

### Exercice

**Énoncé.** Listez les dépendances de démarrage de Scena.

**Réponse courte.** DNS, base, cache, coffre de secrets, service de configuration. Chacun doit être absent sans empêcher le démarrage : valeurs par défaut, dernière version connue.

**Explication.** Pour chaque dépendance, faites l'essai en recette : bloquez-la, redémarrez une instance, notez le résultat. Beaucoup de services refusent de démarrer si le magasin de configuration est absent, alors que la dernière version sur disque suffirait. La base est un cas à part : le processus doit démarrer et répondre « pas prêt » (P066), plutôt que redémarrer en boucle.


## P080 · Partitionnement aléatoire

### Exercice

**Énoncé.** Calculez les combinaisons pour n = 16, k = 3.

**Réponse courte.** C(16, 3) = 16 × 15 × 14 / 6 = 560 combinaisons.

**Explication.** Interprétation : la probabilité qu'un autre client reçoive exactement vos trois serveurs est de 1 sur 560. Avec 2 800 organisateurs, environ 5 partagent donc les trois. Avec 4 groupes fixes de 4 serveurs, un client malade en toucherait 700. En passant à k = 4, on obtient 1 820 combinaisons, mais chaque client malade abîme alors un quart du parc.


## Synthèse de la partie VIII

### Question 1

**Énoncé.** Traduisez « zéro perte et zéro interruption » en RPO et RTO réalistes pour les réservations, la recherche et les avis.

**Réponse courte.** Réservations : RPO quelques secondes, RTO 15 minutes. Recherche : RPO une heure, RTO une heure. Avis : RPO une journée, RTO quatre heures.

**Explication.** Pour faire accepter ces chiffres, montrez le prix de chaque niveau : passer d'un RPO de quelques secondes à zéro impose une réplication synchrone, qui ralentit chaque réservation et l'arrête si l'autre site est absent. « Zéro » a donc un coût même quand tout va bien. Demandez ensuite : « combien êtes-vous prêt à payer par an pour ces cinq secondes ? »

### Question 2

**Énoncé.** Quelle topologie pour chacun de ces trois services ? Justifiez par le coût.

**Réponse courte.** Réservations : actif-passif multirégion. Recherche : multizone, index reconstructible. Avis : multizone, sauvegarde quotidienne.

**Explication.** Le multizone couvre la plupart des pannes ; la seconde région couvre la perte d'une région entière, bien plus rare. On ne la paie donc que pour les réservations, qui rapportent. Pour la recherche, le plan de reprise est la reconstruction de l'index : mesurez-la, car une heure de RTO avec une reconstruction de trois heures ne tient pas.

### Question 3

**Énoncé.** Un stagiaire supprime la table des réservations à 11 h 42. Décrivez la reprise, minute par minute.

**Réponse courte.** 11 h 42 alerte ; 11 h 45 gel des écritures ; 11 h 50 restauration à un point dans le temps juste avant 11 h 42 ; 12 h 20 vérification ; 12 h 30 rejeu des réservations écrites entre-temps ; 12 h 45 réouverture.

**Explication.** Deux pièges. Restaurez à côté, jamais par-dessus la base en place : elle contient les réservations d'après 11 h 42, à récupérer. Et la réplication n'a rien protégé : la suppression est arrivée sur le réplica en moins d'une seconde. Suites à donner : retirer le droit de suppression aux comptes humains en production, et non sanctionner le stagiaire.

### Question 4

**Énoncé.** Comment protéger les autres clients de l’agence de voyages ?

**Réponse courte.** Limites et quotas par client, cellule dédiée ou partitionnement aléatoire.

**Explication.** Dans l'ordre de l'effort : 1. un quota par client à la passerelle, un jour ; 2. une file équitable pour les tâches longues (P095) ; 3. le partitionnement aléatoire, qui ne demande aucun matériel de plus ; 4. une cellule dédiée, si l'agence la paie. Le quota protège du volume, pas d'une requête empoisonnée qui fait tomber un serveur : là, seule l'isolation aide.

### Projet

**Énoncé.** Rédigez le plan d’exercices de reprise de l’année : quoi, quand, avec quels critères de réussite.

**Réponse courte.** Restauration mensuelle, perte de zone trimestrielle, bascule de région deux fois par an ; critères : RPO et RTO mesurés sous les cibles.

**Explication.** Exemple d'année : restauration le premier mardi de chaque mois ; perte d'une zone en février, mai, août et novembre ; bascule de région en mars et octobre, hors périodes de vente. Chaque exercice a un responsable différent, pour ne dépendre de personne. Un exercice est réussi si les cibles sont tenues sans aide extérieure ; sinon, l'écart devient un ticket daté.
