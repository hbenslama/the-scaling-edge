# Partie II. Entrée du trafic et API

[Tous les corrigés](README.md) · [Read in English](../solutions/02-part-ii.md)

## P011 · Répartiteur de charge

### Exercice

**Énoncé.** Pourquoi le tourniquet surcharge-t-il une instance lente ? Simulez-le avec le code.

**Réponse courte.** Le tourniquet distribue la même part à chaque instance, sans regarder sa file : l’instance lente accumule. La simulation montre sa file qui grandit ; le moins de connexions ou le meilleur de deux corrige.

**Explication.** La simulation donne 25 requêtes par tic à une instance qui n'en sert que 4 : sa file gagne 21 requêtes par tic, soit 2 100 après 100 tics, pendant que les trois autres restent vides. Avec deux choix différents, la file lente se stabilise, car elle n'est retenue que si elle est la plus courte. Si le tirage peut désigner deux fois la même instance, l'instance lente reçoit encore un peu plus que ce qu'elle sert.

**Code testé :** [`p011-repartiteur-de-charge/corrige_test.go`](../p011-repartiteur-de-charge/corrige_test.go)


## P012 · Passerelle d'API

### Question 1

**Énoncé.** Pourquoi la passerelle ne doit-elle pas décider si un client peut rembourser une commande ?

**Réponse courte.** C’est une règle métier, qui dépend de l’état de la commande : elle appartient au service Commande. La passerelle vérifie l’identité et les droits génériques, pas le métier.

**Explication.** Mettez la règle dans la passerelle et elle devra lire la commande, donc connaître son schéma ; chaque changement de politique de remboursement demandera un déploiement de la passerelle, partagée par toutes les équipes. Le partage est net : la passerelle répond « qui est-ce, a-t-il le droit d'appeler cette route ? », le service répond « cette commande est-elle remboursable aujourd'hui ? ».

### Question 2

**Énoncé.** Que se passe-t-il si un service reste joignable sans passer par la passerelle ?

**Réponse courte.** Les protections de la passerelle (authentification, limites, journal) sont contournées. Les services n’acceptent que le trafic de la passerelle : réseau privé, mTLS ou jeton signé par elle.

**Explication.** Testez-le : depuis une machine du réseau, appelez le service sans passer par la passerelle, avec l'en-tête X-User-Id d'un autre client. Si la réponse arrive, n'importe quel poste compromis devient n'importe quel client. Un réseau privé seul ne suffit pas : ajoutez mTLS (P088), pour que le service n'accepte que le certificat de la passerelle.

### Exercice

**Énoncé.** Ajoutez à `Gateway` un quota de requêtes par minute et par client, avec une réponse 429.

**Réponse courte.** Un compteur par client et par minute ; au-delà du quota, réponse 429 avec l’en-tête Retry-After. Test : 61 requêtes en une minute, la 61e reçoit 429.

**Explication.** Quota se place derrière l'authentification : il compte par identité vérifiée, pas par adresse. Le compteur se remet à zéro à chaque minute, et Retry-After donne les secondes restantes. Limite connue : autour d'un changement de minute, un client peut envoyer deux fois son quota (P018, question 2). Avec plusieurs instances de passerelle, le compteur doit vivre dans Redis, sinon le quota est multiplié par leur nombre.

**Code testé :** [`p012-passerelle-api/corrige_test.go`](../p012-passerelle-api/corrige_test.go)


## P013 · Backend pour frontend

### Exercice

**Énoncé.** Écrivez la fiche concert du BFF web. Qu’est-ce qui change ?

**Réponse courte.** Le BFF web renvoie plus de détail (programme complet, plan de salle), des images plus grandes et des liens de partage ; le BFF mobile, une version compacte. Le domaine ne change pas.

**Explication.** Page réutilise les mêmes services que la fiche mobile. Trois différences : la description complète, le nombre exact de places au lieu d'un badge, et un prix en centimes que le navigateur formate selon la langue. Les suggestions restent facultatives dans les deux cas. Si vous vous retrouvez à copier une règle métier d'un BFF à l'autre, elle appartient au service.

**Code testé :** [`p013-backend-pour-frontend/corrige_test.go`](../p013-backend-pour-frontend/corrige_test.go)


## P014 · Agrégation par passerelle

### Exercice

**Énoncé.** Ajoutez un délai par partie, plus court que le budget, pour la fidélité.

**Réponse courte.** Contexte avec délai propre (par exemple 150 ms pour un budget de 400 ms) sur l’appel fidélité ; à l’expiration, la réponse part sans ce bloc, marqué absent.

**Explication.** Within enveloppe la partie sans toucher à Aggregate : le contexte dérivé expire au plus tôt des deux délais. La réponse part avec « loyalty » dans missing, et l'application sait qu'elle doit masquer le bloc plutôt qu'afficher zéro point. Choisissez le délai à partir du 99e centile mesuré du service, pas au hasard.

**Code testé :** [`p014-agregation-passerelle/corrige_test.go`](../p014-agregation-passerelle/corrige_test.go)


## P015 · Délestage par passerelle

### Exercice

**Énoncé.** Pourquoi l’ordre filtre IP, puis jeton, puis compression ? Que coûte l’ordre inverse ?

**Réponse courte.** Du moins cher au plus cher : rejeter une IP bannie ne coûte rien, vérifier un jeton coûte une signature, compresser coûte du CPU. L’ordre inverse fait payer la compression pour des requêtes rejetées.

**Explication.** Ordres de grandeur : comparer une adresse prend moins d'une microseconde, vérifier une signature Ed25519 quelques dizaines, compresser 100 Ko plusieurs centaines. Sous attaque, 100 000 requêtes par seconde rejetées à la première étape ne coûtent presque rien ; compressées d'abord, elles occupent des dizaines de cœurs. Mesurez vos propres valeurs avec go test -bench avant de citer un chiffre.


## P016 · Routage par passerelle

### Exercice

**Énoncé.** Corrigez le piège du préfixe : `/api/orders` ne doit capturer que `/api/orders` et `/api/orders/…`.

**Réponse courte.** Faire correspondre le chemin exact ou le préfixe suivi d’une barre oblique : /api/orders ou /api/orders/…, et refuser /api/ordersX.

**Explication.** hasPathPrefix retire le préfixe puis exige une fin de chaîne ou une barre oblique. Le piège a une conséquence de sécurité : si /api/orders est public et /api/orders-export réservé, le simple HasPrefix envoie l'export vers la mauvaise règle. Dans le routeur de la fiche, remplacez strings.HasPrefix par cette fonction, sans oublier la racine « / », que le test couvre.

**Code testé :** [`p016-routage-passerelle/corrige_test.go`](../p016-routage-passerelle/corrige_test.go)


## P017 · Découverte de services

### Exercice

**Énoncé.** Limitez la durée de vie du cache client à 5 minutes. Pourquoi ?

**Réponse courte.** Une durée courte limite la période pendant laquelle un client appelle une instance retirée ; on combine avec un nouvel essai vers une autre instance.

**Explication.** Bounded garde la date de chaque réponse et refuse de servir une liste de plus de cinq minutes. C'est un compromis : trop court, une panne du registre arrête tout ; trop long, le client appelle des adresses réattribuées à un autre service. Cinq minutes couvrent le redémarrage d'un registre. Au-delà, mieux vaut une erreur nette qu'un appel au mauvais destinataire.

**Code testé :** [`p017-decouverte-services/corrige_test.go`](../p017-decouverte-services/corrige_test.go)


## P018 · Limitation de débit

### Question 1

**Énoncé.** Avec un débit de 5 par seconde et une rafale de 10, combien de requêtes un client peut-il envoyer en 2 secondes après une heure d’inactivité ?

**Réponse courte.** Le seau est plein : 10 jetons d’un coup, puis 5 par seconde, soit 20 requêtes en 2 secondes.

**Explication.** Le détail : le seau est plafonné à 10, une heure d'inactivité ne donne donc pas 18 000 jetons. À t = 0, le client en dépense 10. Pendant les 2 secondes suivantes, 5 jetons par seconde arrivent, soit 10 de plus. Total : 20. Ensuite, le débit est de 5 par seconde, quoi qu'il fasse.

### Question 2

**Énoncé.** Pourquoi la fenêtre fixe laisse-t-elle passer le double du débit permis ?

**Réponse courte.** Un client peut envoyer tout son quota à la fin d’une fenêtre et tout le suivant au début de la suivante : deux fois le débit en un instant.

**Explication.** Avec 100 requêtes par minute : 100 envoyées à 12 h 00 min 59 s, puis 100 à 12 h 01 min 00 s. Chaque fenêtre est respectée, mais le serveur a reçu 200 requêtes en une seconde. Le seau à jetons n'a pas ce défaut, car il se remplit en continu. La fenêtre glissante non plus, au prix de deux compteurs au lieu d'un.

### Exercice

**Énoncé.** Implémentez le limiteur de requêtes simultanées de Stripe pour `/reports`.

**Réponse courte.** Un sémaphore par client sur /reports, par exemple 2 requêtes simultanées ; au-delà, 429 immédiat. Le jeton est rendu à la fin de la requête, dans un defer.

**Explication.** Le seau à jetons limite un débit ; ce limiteur borne ce qui est en cours, ce qui convient aux rapports longs : deux requêtes de 4 minutes suffisent à occuper des connexions. La place est rendue dans un defer, donc même si le traitement panique, et l'entrée est supprimée à zéro pour que la table ne grossisse pas sans fin. Le test vérifie aussi qu'un autre client n'est pas bloqué.

**Code testé :** [`p018-limitation-debit/corrige_test.go`](../p018-limitation-debit/corrige_test.go)


## P019 · Régulation et délestage

### Exercice

**Énoncé.** Classez cinq requêtes de Scena par priorité et justifiez.

**Réponse courte.** 1. Paiement d’un panier en cours. 2. Réservation de place. 3. Fiche concert. 4. Recherche. 5. Recommandations. On garde ce qui rapporte et ce qui est déjà engagé ; on coupe d’abord l’accessoire.

**Explication.** La règle de tri : une requête passe devant si son échec coûte de l'argent ou annule un travail déjà fait. Couper un paiement perd un client arrivé au bout ; couper la recherche fait attendre quelqu'un qui n'a rien commencé. Faites valider l'ordre par le métier avant l'incident, et portez-le dans un en-tête posé par la passerelle, pas par le client.


## P020 · Contrat d'API d'abord et versionnement

### Exercice

**Énoncé.** Écrivez le module de la rupture « currency devient obligatoire ».

**Réponse courte.** Un module de version qui, pour les anciens clients, injecte la devise par défaut de l’organisateur à l’entrée et retire le champ à la sortie si nécessaire ; les nouveaux clients reçoivent l’erreur de validation.

**Explication.** Upgrade traite l'entrée, à l'inverse de Render, qui traite la sortie. Un client figé avant la rupture reçoit la devise par défaut ; un client récent reçoit une erreur qui nomme le champ et la date. Une devise déjà envoyée n'est jamais remplacée. La valeur par défaut doit être celle de l'organisateur, pas « EUR » pour tous : sinon, un vendeur canadien encaisse la mauvaise devise.

**Code testé :** [`p020-contrat-api/corrige_test.go`](../p020-contrat-api/corrige_test.go)


## Synthèse de la partie II

### Question 1

**Énoncé.** Dessinez l’entrée du trafic : quels patterns de cette partie placez-vous, et dans quel ordre la requête les traverse-t-elle ?

**Réponse courte.** WAF et CDN, répartiteur, passerelle (authentification, limitation par agence, routage, versions), BFF mobile pour agréger les six appels, puis services.

**Explication.** Pour chaque étage, notez ce qu'il rejette : le WAF, les attaques connues ; le CDN, les lectures déjà en cache ; la passerelle, les appels sans jeton ou au-delà du quota ; le BFF, rien, il assemble. Si un étage ne rejette ni n'allège rien, retirez-le : chacun ajoute de la latence et une panne possible.

### Question 2

**Énoncé.** Proposez des offres pour les agences : débit, rafale, quota quotidien. Comment les justifiez-vous commercialement ?

**Réponse courte.** Trois offres : découverte (5 req/s, rafale 10, 10 000/jour), pro (20 req/s, rafale 50), premium sur contrat. On les justifie par le coût d’infrastructure par appel et la valeur du forfait vendu.

**Explication.** Partez de l'usage réel : prenez le 95e centile des agences actuelles pour l'offre pro, afin que personne ne soit bridé le premier jour. Affichez les limites dans la réponse (en-têtes de quota) et prévenez à 80 %. L'argument commercial n'est pas la restriction, c'est la garantie : une agence voisine ne pourra pas ralentir la vôtre.

### Question 3

**Énoncé.** L’ouverture d’un grand festival arrive dans un mois. Que réservez-vous, et que refusez-vous en premier ?

**Réponse courte.** Réserver de la capacité et des quotas pour l’achat ; prévenir les agences ; refuser d’abord le sondage de disponibilité chaque seconde (cache court ou webhook), puis la recherche, jamais le paiement.

**Explication.** Calendrier : à J−30, test de charge au double du pic attendu ; à J−15, proposition d'un webhook aux agences qui sondent chaque seconde ; à J−7, gel des livraisons sur la vente ; à J−1, montée préventive des instances. Écrivez aussi qui décide de couper la recherche, et à partir de quelle mesure, pour ne pas en débattre pendant l'ouverture.

### Question 4

**Énoncé.** Comment publier le renommage des catégories sans casser les agences ni l’application mobile ?

**Réponse courte.** Publier la nouvelle version à côté de l’ancienne ; un module de compatibilité traduit les anciennes catégories ; annonce d’une date de retrait ; mesurer qui appelle encore l’ancienne version avant de la couper.

**Explication.** L'application mobile est le cas difficile : une version installée ne se met pas à jour seule. Gardez donc la traduction tant que des versions anciennes appellent, et mesurez-le par version, pas en tout. Pour les agences : annonce, en-têtes Deprecation et Sunset, rappel nominatif à celles qui appellent encore, puis deux coupures d'essai d'une heure avant la date finale.

### Projet

**Énoncé.** Écrivez la table de routage, les limites et la liste des versions de l’API Festivalia, puis les tests qui les vérifient.

**Réponse courte.** Table de routage par préfixe et version, limites par offre, liste des versions avec date de retrait ; tests de routage, test 429 au-delà de la rafale, test de traduction des catégories.

**Explication.** Écrivez la table comme une donnée et les tests comme un tableau : chemin, version, offre, réponse attendue. Trois cas à ne pas oublier : /v1/categoriesX ne doit pas suivre /v1/categories (P016) ; la requête qui dépasse la rafale reçoit 429 avec Retry-After (P018) ; un client figé à l'ancienne version reçoit les anciens noms (P020). Les corrigés de ces trois fiches se combinent tels quels.
