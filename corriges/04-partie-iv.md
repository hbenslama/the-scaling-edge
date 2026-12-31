# Partie IV. Architecture événementielle

[Tous les corrigés](README.md) · [Read in English](../solutions/04-part-iv.md)

## P031 · Notification d'événement

### Exercice

**Énoncé.** Que se passe-t-il si 2 000 abonnés relisent la même commande ? Proposez une parade.

**Réponse courte.** Les 2 000 abonnés frappent l’API de commande en même temps. Parade : un cache devant l’API, ou passer à l’état porté par l’événement (P032).

**Explication.** Deux parades simples avant de changer de pattern : ajouter la version dans l'adresse demandée (/orders/81?v=4), ce qui rend la réponse immuable et donc facile à mettre en cache ; et étaler les lectures par un délai aléatoire. Si presque tous les abonnés ont besoin du même contenu, la notification seule est le mauvais choix : mettez l'état dans l'événement.


## P032 · État porté par l'événement

### Exercice

**Énoncé.** Comment reconstruire la copie d’un nouvel abonné ?

**Réponse courte.** Le rejouer depuis le journal des événements, s’il garde l’historique ; sinon, l’amorcer depuis un instantané de la source puis brancher le flux à partir de la position de l’instantané.

**Explication.** L'ordre des opérations évite tout trou : 1. s'abonner et mettre les événements de côté ; 2. charger l'instantané ; 3. appliquer les événements mis de côté. Le numéro de version rend l'opération sûre : un événement déjà contenu dans l'instantané est ignoré. Faire l'instantané d'abord et s'abonner ensuite perdrait ce qui change entre les deux.


## P033 · Event Sourcing

### Question 1

**Énoncé.** Pourquoi `Apply` ne doit-il contenir aucune règle métier ?

**Réponse courte.** Apply rejoue l’histoire : s’il décidait, le rejeu d’un vieil événement donnerait un autre résultat selon la version du code. Les décisions se prennent avant d’écrire l’événement.

**Explication.** Exemple : Apply refuse une réservation au-delà de la capacité. En juin, la règle passe à « capacité moins 10 places de sécurité ». Le rejeu des ventes de mars en refuserait dix, déjà vendues et payées : l'état calculé ne correspond plus à la réalité. Reserve décide, une fois ; Apply additionne, toujours.

### Question 2

**Énoncé.** Un événement a été écrit avec un mauvais nombre de places. Comment corriger sans modifier le flux ?

**Réponse courte.** Écrire un événement de correction (places corrigées) qui compense le premier ; l’histoire garde l’erreur et sa correction.

**Explication.** Avec le code de la fiche, une réservation de 40 places saisie au lieu de 4 se corrige par un événement « cancelled » de 36, avec la référence de la commande et un motif. Modifier l'événement d'origine casserait les copies déjà projetées et ferait disparaître l'explication. Si l'erreur touche des milliers d'événements, écrivez un nouveau flux corrigé et gardez l'ancien.

### Exercice

**Énoncé.** Ajoutez une photographie tous les 100 événements et un `Load` qui repart de la dernière.

**Réponse courte.** Enregistrer l’état et la version tous les 100 événements ; Load lit la dernière photographie puis applique seulement les événements suivants.

**Explication.** Avec 250 événements, le premier chargement lit tout et enregistre les photographies 100 et 200 ; le second n'en relit que 50. Une photographie est un cache : on doit pouvoir la supprimer et retrouver le même état. Si la forme de l'état ou Apply change, jetez-les toutes et reconstruisez. Mesurez d'abord : lire 250 événements prend quelques millisecondes, le gain apparaît sur les flux de plusieurs milliers.

**Code testé :** [`p033-event-sourcing/corrige_test.go`](../p033-event-sourcing/corrige_test.go)


## P034 · CQRS

### Question 1

**Énoncé.** Pourquoi la question « reste-t-il des places ? » ne doit-elle jamais lire la vue ?

**Réponse courte.** La vue est en retard sur l’écriture : elle peut annoncer une place déjà vendue. La décision lit le modèle d’écriture, cohérent.

**Explication.** La vue sert à afficher « il reste 5 places », ce qui peut être faux d'une seconde sans gravité. La vente, elle, passe par ReserveSeats, qui vérifie et réserve sous le même verrou. Entre deux acheteurs qui voient la dernière place, un seul l'obtient ; l'autre reçoit ErrSoldOut. L'interface doit donc prévoir ce refus et proposer autre chose.

### Question 2

**Énoncé.** Une projection reçoit les versions 7, 9 puis 8 d’un même flux. Que fait le code de cette fiche, et pourquoi ne pas appliquer 9 tout de suite ?

**Réponse courte.** Elle applique 7, met 9 en attente jusqu’à recevoir 8, puis applique 8 et 9. Appliquer 9 tout de suite produirait un état qui n’a jamais existé.

**Explication.** Dans le code de la fiche, Apply ne met rien en attente : il renvoie ErrGap sur la version 9, et la projection reprend à la même position, si bien que la 8 puis la 9 seront lues dans l'ordre. L'effet est celui du corrigé court. La mise en attente en mémoire est une variante, utile si le transport ne permet pas de reculer.

### Exercice

**Énoncé.** Ajoutez une vue « ventes par heure » alimentée par les mêmes événements, puis écrivez le test qui la reconstruit de zéro en rejouant la boîte d’envoi.

**Réponse courte.** Une projection qui agrège par heure les événements de vente ; test : vider la vue, rejouer toute la boîte d’envoi, comparer au résultat attendu.

**Explication.** HourlySales déduit chaque vente de la baisse des places restantes, et reprend les règles de la vue de disponibilité : version déjà vue ignorée, trou refusé. Le test rejoue tout deux fois (rien ne change), puis reconstruit une vue neuve depuis la position 0 et compare. L'heure vient de l'événement : avec l'heure de la projection, une reconstruction rangerait toutes les ventes dans l'heure en cours.

**Code testé :** [`p034-cqrs/corrige_test.go`](../p034-cqrs/corrige_test.go)


## P035 · Boîte d'envoi transactionnelle

### Question 1

**Énoncé.** Pourquoi « publier puis écrire » n’est-il pas une solution ?

**Réponse courte.** Si l’écriture échoue après la publication, les abonnés réagissent à un fait qui n’existe pas.

**Explication.** Le cas concret : « commande payée » est publiée, puis la base refuse l'écriture. Le client reçoit ses billets pour une commande qui n'existe pas, et personne ne peut la rembourser. L'ordre inverse, écrire puis publier, perd l'événement si le processus s'arrête entre les deux. Aucune des deux séquences ne convient : il faut une seule écriture, d'où la boîte d'envoi.

### Question 2

**Énoncé.** Deux relais tournent avec `SKIP LOCKED`. L’ordre des événements d’une même commande est-il garanti ?

**Réponse courte.** Non, sauf si les relais se partagent les commandes par clé (une commande à un seul relais) ou si les consommateurs réordonnent par numéro de version.

**Explication.** Déroulé du problème : le relais A prend la ligne 1 (« payée »), le relais B saute cette ligne verrouillée et prend la ligne 2 (« remboursée »). Si B est plus rapide, « remboursée » part d'abord. Remède courant : une colonne shard = hash(commande) % N, et chaque relais ne lit que ses valeurs. Sinon, un seul relais suffit souvent : mesurez avant d'en ajouter.

### Exercice

**Énoncé.** Remplacez la simulation par PostgreSQL et la table de cette fiche, puis tuez le relais au hasard dans un test de charge. Comptez les pertes et les doublons.

**Réponse courte.** Le test doit trouver zéro perte et quelques doublons, que le consommateur idempotent (P030) absorbe.

**Explication.** Le test du dépôt garde la base simulée de la fiche, mais tue le relais au moment dangereux : après la réception par le broker, avant la marque. Sur 500 commandes, il compte zéro perte et exactement un doublon par arrêt. Avec PostgreSQL, la même expérience se fait en lançant kill -9 sur le processus relais ; les requêtes à utiliser sont celles imprimées dans la fiche (FOR UPDATE SKIP LOCKED).

**Code testé :** [`p035-boite-envoi/corrige_test.go`](../p035-boite-envoi/corrige_test.go)


## P036 · Capture des changements de données

### Exercice

**Énoncé.** Traduisez un changement de ligne en événement métier, sans exposer le schéma.

**Réponse courte.** Le consommateur CDC lit l’avant et l’après de la ligne, en déduit le fait métier (« commande annulée » quand le statut passe à C) et publie cet événement nommé, sans colonne interne.

**Explication.** Une petite fonction de traduction : table « billets », colonne statut passée de A à C, donne « ticket.cancelled » avec le numéro et la date. Les autres changements (date de mise à jour, colonne technique) ne donnent aucun événement. Si l'avant n'est pas disponible, on ne sait pas ce qui a changé : activez-le dans la base (REPLICA IDENTITY FULL sur PostgreSQL). Versionnez l'événement, pas la table.


## P037 · Saga orchestrée

### Question 1

**Énoncé.** Quelle est l’étape pivot de l’achat chez Scena, et pourquoi ?

**Réponse courte.** Le débit du paiement : avant lui, tout s’annule simplement ; après lui, on avance (émettre les billets) plutôt que de compenser.

**Explication.** Pour trouver le pivot, demandez : à partir de quelle étape l'annulation se voit-elle chez le client ? Libérer une place ne se voit pas ; rembourser un débit apparaît sur un relevé et peut coûter des frais. Après le pivot, les étapes doivent donc pouvoir être rejouées jusqu'à réussir : émettre un billet peut attendre, mais pas échouer définitivement.

### Question 2

**Énoncé.** L’orchestrateur tombe après le débit et avant l’émission des billets. Que se passe-t-il au redémarrage ?

**Réponse courte.** Il relit l’état persistant de la saga, voit l’étape pivot faite, et reprend l’émission des billets, idempotente.

**Explication.** Il faut trois choses pour que cela marche : l'état écrit avant et après chaque étape, une recherche des sagas inachevées au démarrage, et une émission identifiée par la commande. Reste un doute : arrêté entre le débit et l'écriture de l'état, l'orchestrateur rejouera le débit. D'où la clé d'idempotence envoyée au prestataire (P069), que montre le corrigé de P068.

### Exercice

**Énoncé.** Écrivez la saga d’échange de billets (rendre une place, en prendre une autre, ajuster le paiement) avec ses compensations.

**Réponse courte.** Étapes : réserver la nouvelle place, libérer l’ancienne, ajuster le paiement (débit ou remboursement), émettre le nouveau billet. Compensations : libérer la nouvelle place ; reprendre l’ancienne si elle est libre ; rembourser l’ajustement.

**Explication.** Le code place la restitution de l'ancienne place en dernier, après le paiement, alors que le corrigé court la cite en deuxième. La raison : tant que le paiement peut échouer, le client doit garder sa place ; la rendre plus tôt oblige à une compensation qui peut elle-même échouer si quelqu'un l'a prise. Le test vérifie les deux issues : carte refusée, rien n'a bougé ; carte acceptée, l'échange est complet.

**Code testé :** [`p037-saga-orchestree/corrige_test.go`](../p037-saga-orchestree/corrige_test.go)


## P038 · Saga chorégraphiée

### Exercice

**Énoncé.** Ajoutez la fidélité au flux. Combien de services touchez-vous ?

**Réponse courte.** Un seul : le service fidélité s’abonne à « commande payée ». Aucun autre service ne change.

**Explication.** Le test appelle Wire sans y toucher, puis ajoute une ligne : l'abonnement de la fidélité. La commande dont la carte est refusée ne donne aucun point, sans condition à écrire. Le revers : personne ne voit plus le flux complet dans un seul fichier. Tenez à jour la liste des abonnés de chaque événement (P040) et suivez un même identifiant dans les journaux (P111).

**Code testé :** [`p038-saga-choregraphiee/corrige_test.go`](../p038-saga-choregraphiee/corrige_test.go)


## P039 · Journal d'événements partitionné

### Exercice

**Énoncé.** Vous passez de 12 à 24 partitions. Que devient l’ordre de la commande 81 ?

**Réponse courte.** Le hachage modulo change : la commande 81 peut passer sur une autre partition. Les nouveaux événements peuvent être lus avant les anciens restés sur l’ancienne partition : il faut vider les consommateurs avant le changement ou réordonner par version.

**Explication.** Le test compte sur 1 000 commandes : environ la moitié change de partition, toujours de p vers p + 12, puisque h mod 24 vaut h mod 12 ou h mod 12 + 12. Procédure sûre : arrêter les producteurs, laisser les consommateurs finir, augmenter, redémarrer. Si l'arrêt est impossible, créez un nouveau sujet à 24 partitions et faites basculer les lecteurs quand l'ancien est vide.

**Code testé :** [`p039-journal-partitionne/corrige_test.go`](../p039-journal-partitionne/corrige_test.go)


## P040 · Registre de schémas et évolution

### Exercice

**Énoncé.** Écrivez la vérification du mode « avant ».

**Réponse courte.** Le mode « avant » : le nouveau schéma lit les données écrites avec l’ancien. On décode un message ancien avec le nouveau schéma et on vérifie que tout champ ajouté a une valeur par défaut.

**Explication.** Attention aux deux sens, faciles à confondre. « Arrière » : le nouveau lecteur lit les anciens messages ; c'est ce que vérifie la fiche et ce que décrit le corrigé court. « Avant » : l'ancien lecteur lit les nouveaux messages. Le code montre que c'est la même vérification, rôles échangés : ajouter un champ est toujours permis, retirer un champ sans valeur par défaut ne l'est jamais. Pour changer les deux côtés dans n'importe quel ordre, exigez les deux.

**Code testé :** [`p040-registre-schemas/corrige_test.go`](../p040-registre-schemas/corrige_test.go)


## Synthèse de la partie IV

### Question 1

**Énoncé.** Écrivez la saga du forfait : étapes, compensations, étape pivot. Orchestrée ou chorégraphiée ?

**Réponse courte.** Réserver le billet, réserver l’hébergement, réserver la navette, payer (pivot), confirmer. Compensations : libérer chaque réservation. Orchestrée : trois partenaires et une étape pivot demandent un propriétaire.

**Explication.** Ordre conseillé : du plus rare au plus facile à remplacer, donc l'hébergement d'abord, puis le billet, puis la navette. Chaque réservation porte une expiration chez le partenaire : si l'orchestrateur disparaît, rien ne reste bloqué. Après le paiement, une confirmation refusée ne se compense pas toute seule : prévoyez une solution de remplacement et une personne pour traiter le cas.

### Question 2

**Énoncé.** Où placez-vous l’Event Sourcing, et où le refusez-vous ?

**Réponse courte.** Sur le forfait, dont les auditeurs veulent l’historique. Pas sur le catalogue ni les profils, où un état courant suffit.

**Explication.** La question à poser : quelqu'un demandera-t-il « comment en est-on arrivé là ? ». Pour un forfait modifié, remboursé, contesté, oui. Pour une photo d'hôtel, non. Le coût à accepter : versions d'événements, projections à reconstruire, données personnelles à effacer dans un journal en ajout seul (chiffrez-les avec une clé par personne, que l'on détruit).

### Question 3

**Énoncé.** Comment publier les événements de forfait sans en perdre lors d’un déploiement ?

**Réponse courte.** Boîte d’envoi transactionnelle et relais : l’événement vit dans la base jusqu’à sa publication, déploiement ou pas.

**Explication.** Le déploiement est justement le cas courant de perte : le processus reçoit l'arrêt entre l'écriture et la publication. Avec la boîte d'envoi, la ligne attend le prochain relais. À vérifier : surveillez l'âge de la plus vieille ligne non publiée, et déclenchez une alerte au-delà d'une minute ; un relais arrêté en silence est la panne typique de ce pattern.

### Question 4

**Énoncé.** Quelle clé de partition et quelle rétention pour permettre le rejeu de deux ans ?

**Réponse courte.** Clé : l’identifiant du forfait, pour l’ordre par forfait. Rétention : au moins deux ans, ou un archivage objet rejouable.

**Explication.** Estimez la taille avant de choisir : 100 événements par forfait, 1 Ko chacun, 500 000 forfaits par an donnent 50 Go par an, 100 Go pour deux ans, soit peu de chose. À ce volume, garder deux ans dans le journal est le plus simple. L'archivage objet devient intéressant à partir de quelques téraoctets, au prix d'un rejeu plus lent.

### Projet

**Énoncé.** Rédigez les schémas des cinq événements du forfait et leur première évolution compatible.

**Réponse courte.** Créé, billet réservé, hébergement réservé, payé, annulé ; première évolution : un champ optionnel avec valeur par défaut, compatible dans les deux sens.

**Explication.** Champs communs aux cinq : identifiant d'événement, identifiant du forfait, version dans le flux, date. Exemple d'évolution : « payé » reçoit currency, avec EUR par défaut. Vérifiez-la avec Backward (fiche) et Forward (corrigé de P040) dans l'intégration continue. Une évolution incompatible, comme un montant qui passe de nombre à objet, demande un nouveau type d'événement, publié à côté de l'ancien.
