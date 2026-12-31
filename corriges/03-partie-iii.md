# Partie III. Messagerie asynchrone

[Tous les corrigés](README.md) · [Read in English](../solutions/03-part-iii.md)

## P021 · File de messages

### Exercice

**Énoncé.** Ajoutez une méthode qui prolonge l’invisibilité d’un message pendant un long traitement.

**Réponse courte.** Une méthode Extend(id, durée) qui repousse l’échéance d’invisibilité si le message est toujours détenu par le même consommateur ; le consommateur l’appelle périodiquement pendant le traitement.

**Explication.** Extend demande le numéro de livraison reçu en plus de l'identifiant. Sans lui, un consommateur bloqué qui se réveille prolongerait un message déjà relivré à un autre. Prolongez au tiers du délai restant, pas à la dernière seconde, et fixez une durée totale maximale : un traitement en boucle garderait sinon son message caché pour toujours. SQS offre la même opération avec ChangeMessageVisibility.

**Code testé :** [`p021-file-de-messages/corrige_test.go`](../p021-file-de-messages/corrige_test.go)


## P022 · Publication et abonnement

### Question 1

**Énoncé.** Quelle différence entre « commande payée » et « envoie les billets » comme message ?

**Réponse courte.** « Commande payée » décrit un fait ; chaque abonné décide quoi en faire. « Envoie les billets » est un ordre adressé à un destinataire : le producteur dépend de lui.

**Explication.** Le test : ajoutez un abonné et regardez qui doit changer. Avec un fait, la fidélité s'abonne et le producteur n'en sait rien. Avec un ordre, le producteur doit envoyer un second message. Les ordres gardent leur place quand un seul destinataire doit agir et répondre : débiter une carte, par exemple. Nommez les faits au passé, les ordres à l'impératif.

### Question 2

**Énoncé.** Le CRM est arrêté une journée. Que se passe-t-il pour lui, et pour les autres abonnés ?

**Réponse courte.** Avec une file durable par abonnement, les messages du CRM s’accumulent et sont livrés à son retour ; les autres abonnés ne voient rien. Avec un canal en mémoire, ils sont perdus.

**Explication.** Vérifiez deux réglages : la rétention de la file (4 jours par défaut chez SQS, 14 au plus) et la capacité du CRM à absorber le retard. Une journée à 10 messages par seconde représente 864 000 messages ; s'il en traite 20 par seconde, il lui faut un jour entier pour rattraper, puisque les nouveaux continuent d'arriver.

### Exercice

**Énoncé.** Remplacez le canal de chaque abonnement par une file P021, avec acquittement et nouvelle livraison.

**Réponse courte.** Chaque abonnement possède une file P021 : publier écrit dans chaque file ; chaque abonné reçoit, traite, acquitte ; sans acquittement à l’échéance, le message redevient visible.

**Explication.** Durable copie chaque événement dans la file de chaque abonné. Le test montre l'indépendance : l'e-mail acquitte et sa file se vide, tandis que le CRM, tombé avant d'acquitter, reçoit de nouveau le même événement après l'échéance. Conséquence directe : chaque abonné doit être idempotent (P030), car il verra parfois deux fois le même fait.

**Code testé :** [`p022-publication-abonnement/corrige_test.go`](../p022-publication-abonnement/corrige_test.go)


## P023 · Consommateurs concurrents

### Exercice

**Énoncé.** La base n’accepte que 500 écritures par seconde. Combien de consommateurs, au plus ?

**Réponse courte.** Au plus 500 divisé par le débit d’écriture d’un consommateur ; avec 50 écritures par seconde chacun, 10, et plutôt 7 pour garder 30 % de marge.

**Explication.** Le calcul complet : si une écriture prend 20 ms, un consommateur en fait 50 par seconde, donc 500 / 50 = 10 au plus. Avec 30 % de marge, 7. Au-delà, ajouter des consommateurs ne vide pas la file plus vite : la base ralentit, chaque écriture dure plus longtemps et les délais d'invisibilité expirent. Pour aller plus vite, écrivez par lots avant d'ajouter des consommateurs.


## P024 · Lissage de charge par file

### Question 1

**Énoncé.** Un pic de 3 000 messages par seconde dure 5 minutes, la sortie est de 1 000. Quelle profondeur, quelle durée pour vider ?

**Réponse courte.** La file grossit de 2 000 messages par seconde pendant 300 s : 600 000 messages. Après le pic, si l’arrivée retombe à zéro, il faut 600 s, dix minutes, pour vider ; plus si le trafic normal continue.

**Explication.** Si 400 messages par seconde continuent d'arriver après le pic, la file ne se vide que de 600 par seconde : 1 000 secondes, soit près de 17 minutes. Le dernier message du pic attend lui aussi une dizaine de minutes. Comparez cette attente à la promesse faite au client : dix minutes conviennent à un e-mail, pas à une confirmation d'achat.

### Question 2

**Énoncé.** Pourquoi la salle d’attente remet-elle un jeton plutôt que de laisser passer la requête ?

**Réponse courte.** Le jeton garde la place sans tenir de connexion ouverte, survit à un rechargement de page, et permet d’annoncer un temps d’attente.

**Explication.** Une connexion tenue ouverte coûte de la mémoire et tombe au premier changement de réseau : la personne perd alors sa place. Le jeton doit être signé, porter le numéro et l'événement, et expirer, sinon il se revend ou se rejoue. La page interroge « où en suis-je ? » toutes les quelques secondes, une réponse courte et facile à mettre en cache.

### Exercice

**Énoncé.** Ajoutez à `Room` une estimation d’attente fondée sur le débit des 5 dernières minutes.

**Réponse courte.** Compter les sorties dans une fenêtre glissante de 5 minutes ; attente estimée = position dans la file divisée par le débit mesuré ; afficher une fourchette.

**Explication.** Meter compte les entrées dans cinq cases d'une minute et les remet à zéro au fil du temps. Avec 500 entrées en cinq minutes et 200 personnes devant, l'attente est de deux minutes. Quand rien n'a été mesuré, Estimate renvoie faux : affichez « calcul en cours » plutôt qu'un zéro. À l'écran, arrondissez au-dessus : une attente plus courte que prévu ne fâche personne.

**Code testé :** [`p024-lissage-charge/corrige_test.go`](../p024-lissage-charge/corrige_test.go)


## P025 · File prioritaire

### Exercice

**Énoncé.** Ajoutez un niveau « critique » pour les réinitialisations de mot de passe.

**Réponse courte.** Une quatrième file prioritaire, servie avant les autres, avec un quota pour ne pas affamer les autres niveaux.

**Explication.** Le code de la fiche a deux files ; ThreeLevels en ajoute une troisième devant. Une réinitialisation bloquée empêche tout le reste, d'où sa place. Mais une file toujours prioritaire est un risque : une attaque sur « mot de passe oublié » arrêterait les billets. Burst limite donc les messages critiques servis de suite. Le test vérifie l'ordre exact.

**Code testé :** [`p025-file-prioritaire/corrige_test.go`](../p025-file-prioritaire/corrige_test.go)


## P026 · Ticket de vestiaire

### Exercice

**Énoncé.** Choisissez la durée de conservation des objets pour une file à 4 jours de rétention.

**Réponse courte.** Plus que la rétention de la file, par exemple 7 jours : un message rejoué le 4e jour doit encore trouver son objet. Une règle de cycle de vie supprime les objets ensuite.

**Explication.** Additionnez les délais : 4 jours de rétention, plus la vie du message dans la file des échecs (souvent 14 jours), plus le temps de corriger et de rejouer. Si vous utilisez une file des échecs, 7 jours ne suffisent donc pas : prenez 21 ou 30 jours. Le stockage coûte peu ; un ticket qui ne trouve plus son objet, lui, est perdu.


## P027 · Tuyaux et filtres

### Exercice

**Énoncé.** Ajoutez une étape de filigrane sans modifier les autres.

**Réponse courte.** Un nouveau filtre qui lit l’image, applique le filigrane et écrit la sortie, inséré dans la liste des étapes de la chaîne : aucune autre étape ne change.

**Explication.** Le test montre que la seule ligne ajoutée est celle qui branche l'étape entre le redimensionnement et l'enregistrement. L'ordre compte : poser le filigrane avant de redimensionner le déformerait. Donnez à cette étape son propre nombre de travailleurs, d'après sa durée, sinon elle devient le goulot de toute la chaîne.

**Code testé :** [`p027-tuyaux-filtres/corrige_test.go`](../p027-tuyaux-filtres/corrige_test.go)


## P028 · Requête et réponse asynchrones

### Exercice

**Énoncé.** Ajoutez l’annulation d’un export en cours.

**Réponse courte.** Un statut « annulé » dans la ressource d’état ; le travailleur vérifie le statut entre deux lots et s’arrête proprement ; DELETE sur la ressource déclenche l’annulation.

**Explication.** Chaque export reçoit un contexte annulable, vérifié entre deux lots : le lot en cours se termine, donc aucun fichier n'est coupé au milieu. DELETE répond 202 tout de suite, sans attendre l'arrêt, et reste sans effet s'il est répété. Prévoyez aussi le nettoyage du fichier partiel, et un état « annulé » distinct de « échoué » pour l'affichage.

**Code testé :** [`p028-requete-asynchrone/corrige_test.go`](../p028-requete-asynchrone/corrige_test.go)


## P029 · File des messages en échec

### Exercice

**Énoncé.** Ajoutez une gigue au recul. Pourquoi est-ce utile ?

**Réponse courte.** Recul de base multiplié par un aléa entre 0,5 et 1,5. Sans gigue, les messages en échec en même temps reviennent en même temps et recréent le pic.

**Explication.** Jittered multiplie le recul par un tirage entre 0,5 et 1,5. Le test fait échouer mille messages au même instant : sans gigue, ils reviendraient tous dans la même demi-seconde ; avec elle, aucune demi-seconde n'en reçoit plus de 200. La moyenne du recul ne change pas, seule la dispersion augmente.

**Code testé :** [`p029-messages-en-echec/corrige_test.go`](../p029-messages-en-echec/corrige_test.go)


## P030 · Consommateur idempotent

### Question 1

**Énoncé.** Citez trois façons dont un même message peut être livré deux fois.

**Réponse courte.** Le producteur réessaie après un délai alors que l’écriture avait réussi ; le consommateur traite puis tombe avant l’acquittement ; la file livre au moins une fois par conception.

**Explication.** Autres cas vus en production : un traitement plus long que le délai d'invisibilité, un rejeu lancé à la main depuis la file des échecs, un redémarrage de consommateur pendant un rééquilibrage de partitions. La conclusion pratique : ne cherchez pas à empêcher les doublons, rendez-les sans effet.

### Question 2

**Énoncé.** Pourquoi la trace doit-elle être dans la même transaction que l’effet ?

**Réponse courte.** Sinon, l’effet peut être fait sans la trace (doublon au prochain envoi) ou la trace écrite sans l’effet (message perdu).

**Explication.** Prenez l'arrêt au pire moment, entre les deux écritures. Trace écrite d'abord, puis arrêt : le message revient, il est ignoré, et la carte n'est jamais débitée. Effet d'abord, puis arrêt : la carte est débitée deux fois. Avec une seule transaction, il n'existe pas d'entre-deux. Si l'effet est un appel externe, il faut une clé d'idempotence chez le destinataire (P069).

### Exercice

**Énoncé.** Remplacez le stockage en mémoire de `Store` par PostgreSQL avec `ON CONFLICT DO NOTHING`, et écrivez le test de concurrence.

**Réponse courte.** Table traites(id primary key) ; dans la transaction de l’effet, INSERT … ON CONFLICT DO NOTHING ; si aucune ligne insérée, on n’applique pas. Test : 20 goroutines livrent le même message, un seul effet.

**Explication.** La fonction debit regroupe la trace et l'effet. INSERT … ON CONFLICT DO NOTHING fait attendre les transactions concurrentes sur la même clé : quand la première valide, les autres voient le doublon. Sur PostgreSQL 16, 20 connexions livrent le même message : un seul débit, solde de 10 000 à 6 050. Si le débit est refusé (solde insuffisant), la trace est annulée avec lui et le message pourra être rejoué.

**SQL testé sur PostgreSQL 16 :** [`p030-idempotence.sql`](sql/p030-idempotence.sql)


## Synthèse de la partie III

### Question 1

**Énoncé.** Quels appels sortent de la requête d’achat, et sous quelle forme : file, sujet, requête asynchrone ?

**Réponse courte.** Émission du billet : file de travail. SMS et outil d’analyse : publication sur un sujet. Agence partenaire : requête asynchrone avec ticket de suivi (P028), puisqu’elle répond en 20 secondes.

**Explication.** La question à poser pour chaque appel : l'acheteur a-t-il besoin du résultat pour quitter la page ? Le paiement, oui : il reste dans la requête. Le billet, le SMS, l'analyse et l'agence, non. Après le changement, la réponse ne dépend plus que de la base et du paiement. Mesurez avant et après : c'est le chiffre qui justifie le chantier.

### Question 2

**Énoncé.** Expliquez les SMS en double et proposez la correction, avec l’identifiant choisi.

**Réponse courte.** Le service SMS a reçu deux fois le même message (nouvel essai sans idempotence). Clé : l’identifiant de la commande plus le type de message, gardé dans la table de traces.

**Explication.** Pourquoi le type de message dans la clé : la même commande envoie un SMS de confirmation, puis peut-être un rappel. Avec le seul identifiant de commande, le rappel serait pris pour un doublon et supprimé. N'utilisez pas l'identifiant du message de la file : le producteur qui réessaie en crée un nouveau, et la protection ne sert plus à rien.

### Question 3

**Énoncé.** Que sont devenus les 2 000 billets ? Concevez la file des échecs et l’outil de rejeu.

**Réponse courte.** Ils ont échoué sans file des échecs, donc ont été perdus. File des échecs avec la raison, alerte sur sa profondeur, outil de rejeu par lot qui réinjecte après correction.

**Explication.** Pour les 2 000 perdus : comparez les commandes payées aux billets émis, et réémettez l'écart, avec une clé d'idempotence pour ne pas doubler ceux qui sont partis. Pour la suite, l'outil de rejeu doit filtrer par raison, traiter dix messages d'abord, puis le reste, et noter qui a rejoué quoi. L'alerte part au premier message, pas au centième.

### Question 4

**Énoncé.** L’agence ne tient que 50 requêtes par seconde. Combien de temps pour vider un pic de 600 réservations par seconde pendant 2 minutes ?

**Réponse courte.** La file reçoit 550 messages de plus par seconde pendant 120 s : 66 000 en attente. À 50 par seconde, environ 22 minutes pour vider après le pic.

**Explication.** Le dernier acheteur du pic attend donc environ 22 minutes, 24 depuis le début du pic. Trois leviers : prévenir l'acheteur que l'agence confirmera par e-mail, regrouper les réservations si l'API de l'agence accepte des lots, ou négocier une limite plus haute pour les ouvertures. Accélérer la sortie sans son accord ferait seulement tomber l'agence.

### Projet

**Énoncé.** Dessinez le flux d’achat complet avec les patterns P021 à P030, puis listez les métriques et alertes de chaque file.

**Réponse courte.** Achat, boîte d’envoi, sujet « commande payée », files billet, SMS, analyse, agence. Par file : profondeur, âge du plus vieux message, débit, taux d’échec, taille de la file des échecs ; alertes sur l’âge et sur la file des échecs.

**Explication.** Pour chaque file, écrivez l'alerte en temps, pas en nombre : « plus vieux message > 5 minutes » garde le même sens à 10 ou à 1 000 messages par seconde. Fixez-la d'après la promesse : 1 minute pour le billet, 10 pour le SMS, 1 heure pour l'analyse. Le test final : coupez l'agence pendant dix minutes ; les acheteurs ne doivent rien remarquer.
