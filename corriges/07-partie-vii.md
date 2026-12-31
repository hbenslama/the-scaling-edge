# Partie VII. Résilience

[Tous les corrigés](README.md) · [Read in English](../solutions/07-part-vii.md)

## P061 · Délai d'expiration

### Exercice

**Énoncé.** Propagez l’échéance dans un en-tête HTTP.

**Réponse courte.** Envoyer l’échéance absolue dans un en-tête ; le service suivant la lit et fixe son contexte sur le minimum de l’échéance reçue et de son propre délai.

**Explication.** Send écrit une date absolue ; Receive prend la plus proche de cette date et du délai propre au service. Une échéance déjà passée donne 504 sans travail : le client est parti. Une date absolue suppose des horloges synchronisées ; en cas de doute, envoyez plutôt la durée restante, comme gRPC avec grpc-timeout. N'acceptez cet en-tête que de vos services, jamais du public.

**Code testé :** [`p061-delai-expiration/corrige_test.go`](../p061-delai-expiration/corrige_test.go)


## P062 · Nouvel essai avec recul exponentiel et gigue

### Question 1

**Énoncé.** Pourquoi le recul exponentiel sans gigue ne suffit-il pas quand mille clients échouent ensemble ?

**Réponse courte.** Ils réessaient tous aux mêmes instants : 1 s, 2 s, 4 s. La gigue étale les tentatives.

**Explication.** Dessinez-le : mille clients à 1 s, mille à 2 s, mille à 4 s, et presque rien entre ces instants. Le service à peine relevé reçoit trois coups. Avec un tirage uniforme entre 0 et la borne (la « full jitter » de la fiche), les mille essais du deuxième tour s'étalent sur 2 secondes, soit environ 500 par seconde.

### Question 2

**Énoncé.** Que devient le budget de nouveaux essais si le trafic normal tombe à zéro ?

**Réponse courte.** Il retombe à zéro aussi, donc les nouveaux essais sont refusés : on prévoit un plancher, quelques essais permis par seconde.

**Explication.** Précision sur le code de la fiche : son budget est un seau. Sans trafic, il ne se remplit plus, mais garde ce qu'il contenait, au plus Max. Un service calme dispose donc encore de quelques essais, puis plus rien tant que de nouveaux appels n'arrivent pas. Pour un traitement de nuit à un appel par minute, ajoutez le plancher : un essai permis toutes les dix secondes, par exemple.

### Exercice

**Énoncé.** Respectez l’en-tête `Retry-After` d’une réponse 429.

**Réponse courte.** Lire Retry-After (secondes ou date) et attendre au moins cette durée, bornée par l’échéance de la requête.

**Explication.** RetryAfter lit les deux formes permises : un nombre de secondes ou une date. Wait prend le plus long entre cette valeur et notre recul, et renonce si l'attente dépasse l'échéance : mieux vaut échouer tout de suite que dormir pour rien. Une valeur illisible est ignorée. Gardez la gigue au-dessus de Retry-After, sinon tous les clients reviennent à la même seconde.

**Code testé :** [`p062-nouvel-essai/corrige_test.go`](../p062-nouvel-essai/corrige_test.go)


## P063 · Disjoncteur

### Question 1

**Énoncé.** Pourquoi un compteur d’échecs consécutifs peut-il ne jamais s’ouvrir face à une dépendance qui échoue une fois sur deux ?

**Réponse courte.** Un succès sur deux remet le compteur à zéro : il n’atteint jamais le seuil, alors que la moitié des appels échouent.

**Explication.** Faites le calcul : avec un seuil de 5 et une chance sur deux d'échouer, cinq échecs de suite ont une chance sur 32 d'arriver à partir d'un appel donné. Si les échecs alternent exactement, cela n'arrive jamais. Pendant ce temps, la moitié des clients voient une erreur. Le compteur consécutif convient aux pannes franches, pas aux dépendances malades.

### Question 2

**Énoncé.** Que doit renvoyer l’API Commande au client quand le circuit vers le paiement est ouvert, et pourquoi pas une erreur 500 ?

**Réponse courte.** Une réponse dégradée : commande enregistrée, paiement à finaliser, ou 503 avec Retry-After. Une erreur 500 dit « bogue chez nous » et ne dit pas au client quoi faire.

**Explication.** Le choix dépend du métier. Si la place peut être tenue 15 minutes, répondez 202 : « commande enregistrée, paiement à venir par e-mail ». Sinon, 503 avec Retry-After, et le panier est conservé. Dans les deux cas, dites à la personne si elle a été débitée : c'est sa première question. Une erreur 500 la pousse à recliquer, donc à créer un doublon.

### Exercice

**Énoncé.** Remplacez le compteur consécutif par un taux d’échec sur une fenêtre glissante de 10 secondes, avec un minimum de 20 appels. Écrivez le test qui prouve qu’une dépendance à 50 % d’échecs ouvre le circuit.

**Réponse courte.** Garder les résultats datés des 10 dernières secondes ; ouvrir si au moins 20 appels et un taux d’échec au-dessus du seuil. Test : 40 appels à 50 % d’échecs, le circuit s’ouvre.

**Explication.** Window range les résultats dans une case par seconde et Rated confie l'ouverture à cette fenêtre, en gardant les états du disjoncteur de la fiche. Le test compare les deux : sur 40 appels dont un sur deux échoue, le compteur consécutif reste fermé, la fenêtre ouvre au 20e appel, le premier où le minimum est atteint. Un second test vérifie qu'un trafic faible n'ouvre jamais, même à 100 % d'échecs.

**Code testé :** [`p063-disjoncteur/corrige_test.go`](../p063-disjoncteur/corrige_test.go)


## P064 · Cloisons étanches

### Question 1

**Énoncé.** Le paiement voit 60 appels par seconde à 300 ms au 99e centile. Quelle taille de cloison ?

**Réponse courte.** Loi de Little : 60 × 0,3 = 18 appels simultanés au 99e centile ; avec marge, une cloison de 20 à 25.

**Explication.** Prenez le 99e centile, pas la moyenne : avec 80 ms de moyenne, on trouverait 5 places, et la cloison refuserait des paiements normaux au moindre ralentissement. Vérifiez aussi la limite du prestataire et la taille du pool de connexions : une cloison de 25 devant un pool de 10 ne protège rien. Revoyez le calcul quand le trafic double.

### Question 2

**Énoncé.** Pourquoi un sémaphore exige-t-il un délai d’expiration, et pas un pool de threads ?

**Réponse courte.** Le sémaphore n’arrête pas un appel lent : sans délai, les places restent prises. Le pool de threads a le même besoin, mais il borne au moins les threads.

**Explication.** La différence : avec un pool de threads, l'appelant peut abandonner l'attente et repartir, pendant que le thread du pool reste coincé. Avec un sémaphore, l'appel s'exécute dans la goroutine de l'appelant : s'il ne finit pas, l'appelant ne finit pas non plus. En Go, passez toujours un contexte avec échéance à la fonction protégée.

### Exercice

**Énoncé.** Limitez les exports à 2 simultanés par organisateur et 6 en tout, avec deux cloisons imbriquées.

**Réponse courte.** Un sémaphore global de 6 et un sémaphore de 2 par organisateur ; on prend d’abord celui de l’organisateur, puis le global, et on rend dans l’ordre inverse.

**Explication.** Exports prend d'abord la cloison de l'organisateur, puis la cloison commune. Dans l'autre sens, un organisateur qui lance dix exports occuperait les six places communes pendant que huit d'entre eux attendent leur tour. Le test remplit les six places, vérifie qu'un troisième export du même client et un septième en tout sont refusés, puis que tout est rendu.

**Code testé :** [`p064-cloisons-etanches/corrige_test.go`](../p064-cloisons-etanches/corrige_test.go)


## P065 · Repli et dégradation maîtrisée

### Exercice

**Énoncé.** Masquez les avis par drapeau de fonction.

**Réponse courte.** Lire le drapeau avant l’appel aux avis ; s’il est coupé, ne pas appeler et afficher la page sans le bloc.

**Explication.** En Go : si flags.On(« reviews ») est faux, ne lancez pas la goroutine des avis du tout ; ni délai, ni erreur, ni alerte. Le drapeau se combine avec le repli automatique : le repli réagit à une panne, le drapeau permet de couper avant un pic. Mettez le bloc absent dans la réponse (« missing »), pour que la page n'affiche pas « 0 avis ».


## P066 · Point de santé surveillé

### Exercice

**Énoncé.** Mettez le résultat en cache 2 secondes.

**Réponse courte.** Garder le dernier résultat et sa date ; répondre depuis le cache pendant 2 secondes, ce qui protège les dépendances d’un sondage trop fréquent.

**Explication.** Cached garde le verrou pendant la vérification : cinquante sondes simultanées en déclenchent une seule. La durée s'ajoute au temps de détection : avec une sonde toutes les 5 secondes et trois échecs requis, 2 secondes ne changent presque rien. N'appliquez pas ce cache à /healthz : il doit répondre sans rien consulter.

**Code testé :** [`p066-point-de-sante/corrige_test.go`](../p066-point-de-sante/corrige_test.go)


## P067 · Élection de chef

### Exercice

**Énoncé.** Prenez le bail par une écriture conditionnelle SQL.

**Réponse courte.** UPDATE bail SET titulaire = moi, expire = now() + 10 s WHERE nom = ’relance’ AND (expire < now() OR titulaire = moi) ; une ligne modifiée signifie qu'on tient le bail.

**Explication.** L'instruction du dépôt va plus loin que l'UPDATE du corrigé court : elle crée aussi la ligne au premier démarrage (INSERT … ON CONFLICT) et augmente un jeton à chaque changement de titulaire, pas à chaque renouvellement. Une ligne rendue : on est chef. Aucune : un autre l'est. Testé sur PostgreSQL 16. Chaque écriture du chef doit porter ce jeton, que le stockage compare au dernier vu.

**SQL testé sur PostgreSQL 16 :** [`p067-lease.sql`](sql/p067-lease.sql)


## P068 · Transaction de compensation

### Exercice

**Énoncé.** Enregistrez l’état pour reprendre après un arrêt.

**Réponse courte.** Enregistrer après chaque étape l’état de la saga ; au démarrage, reprendre les sagas non terminées à partir de leur dernière étape.

**Explication.** Resume note l'avancement après chaque étape. Le test l'arrête au pire endroit, entre le débit et sa trace : au redémarrage, le débit est rejoué. Ce n'est pas un défaut du code mais une limite réelle ; on la neutralise avec une clé d'idempotence stable, par exemple « saga-81-debit », envoyée au prestataire. Les étapes déjà notées ne sont pas refaites.

**Code testé :** [`p068-compensation/corrige_test.go`](../p068-compensation/corrige_test.go)


## P069 · Clé d'idempotence d'API

### Exercice

**Énoncé.** Stockez les clés dans PostgreSQL.

**Réponse courte.** Table cles(cle primary key, empreinte, statut, reponse, cree_le) ; insertion conditionnelle, réponse renvoyée si la clé existe, purge après 24 heures.

**Explication.** La clé primaire contient le compte : deux clients peuvent choisir la même clé sans se gêner ni lire la réponse de l'autre. Trois réponses possibles quand la clé existe : 422 si le corps diffère, 409 si le premier appel est en cours, sinon la réponse enregistrée. Le fichier SQL est testé sur PostgreSQL 16. Prévoyez aussi le cas d'un premier appel mort en route : une ligne « en cours » depuis plus d'une minute doit être reprise.

**SQL testé sur PostgreSQL 16 :** [`p069-idempotency-keys.sql`](sql/p069-idempotency-keys.sql)


## P070 · Ingénierie du chaos

### Exercice

**Énoncé.** Écrivez l’expérience « latence de 2 s sur le paiement ».

**Réponse courte.** Hypothèse : avec 2 s de latence sur le paiement, la commande répond en moins de 3 s et ne débite jamais deux fois. Garde-fou : 1 % du trafic, arrêt automatique si les erreurs dépassent le seuil.

**Explication.** Le test exécute l'expérience deux fois. Un jour calme, 2 secondes de plus laissent la commande sous 3 secondes : l'hypothèse tient. Un jour chargé, avec 0,9 seconde de latence au départ, elle est réfutée. La même panne n'a donc pas le même effet selon l'heure : notez la charge avec le résultat. La correction ici est un délai de paiement plus court et une commande mise en attente.

**Code testé :** [`p070-ingenierie-chaos/corrige_test.go`](../p070-ingenierie-chaos/corrige_test.go)


## Synthèse de la partie VII

### Question 1

**Énoncé.** Fixez un délai, une cloison et un repli pour chacune des quatre dépendances. Lesquelles sont indispensables ?

**Réponse courte.** Paiement : délai 2 s, cloison, pas de repli, indispensable. Estimation des délais : 300 ms, repli sur une estimation fixe. Promotions : 200 ms, repli sans promotion. Géolocalisation : 300 ms, repli sur la dernière position.

**Explication.** Vérifiez que la somme tient : si les appels se suivent, 2 s + 0,3 + 0,2 + 0,3 = 2,8 s dans le pire cas ; en parallèle pour les trois derniers, 2,3 s. « Indispensable » veut dire « sans lui, on refuse la commande ». La géolocalisation ne l'est pas : on peut demander l'adresse. Faites valider cette liste par le métier.

### Question 2

**Énoncé.** Où placez-vous les nouveaux essais, avec quel budget, et comment évitez-vous le double débit ?

**Réponse courte.** Un seul niveau de nouveaux essais, au client de l’API, avec budget ; le paiement avec une clé d’idempotence par commande.

**Explication.** Pourquoi un seul niveau : trois niveaux qui font chacun 3 essais donnent 27 appels au paiement pour un seul clic. Choisissez le niveau le plus proche de la dépendance ou le plus proche du client, mais un seul. La clé est créée avant le premier essai, au moment où la commande est enregistrée, et ne change jamais ensuite.

### Question 3

**Énoncé.** Le livreur accepte la course mais le paiement échoue. Écrivez la liste des compensations.

**Réponse courte.** Annuler la course chez le livreur, libérer le créneau du restaurant, annuler la commande et prévenir le client.

**Explication.** Dans l'ordre inverse des étapes : prévenir le livreur en premier, car il est déjà en route, puis le restaurant, qui a peut-être commencé. Si le plat est en préparation, la compensation n'est plus technique mais commerciale : qui paie ? Décidez-le dans un document avant l'incident. Autre option : autoriser le paiement avant de chercher un livreur, ce qui supprime le cas.

### Question 4

**Énoncé.** Proposez trois expériences de chaos, avec hypothèse et garde-fou, à mener avant la prochaine élection.

**Réponse courte.** Latence sur les promotions, perte d’une instance pendant un pic, paiement en erreur 50 %. Hypothèse écrite, 1 % du trafic, arrêt automatique.

**Explication.** Formulation complète de la première : « Avec 2 s de latence sur les promotions pendant 10 minutes, sur 1 % du trafic, le taux de commandes réussies reste au-dessus de 99,5 %. Arrêt automatique sous 98 %. Responsable : Lea, mardi 10 h. » Commencez en recette, puis en production aux heures creuses. Une expérience sans arrêt automatique testé n'est pas prête.

### Projet

**Énoncé.** Dessinez l’ordre des protections autour de chaque appel sortant.

**Réponse courte.** Échéance globale, cloison, disjoncteur, délai, nouvel essai borné, repli.

**Explication.** De l'extérieur vers l'appel, le repli est tout à l'extérieur, puisqu'il rattrape chaque échec. Le nouvel essai entoure le disjoncteur : ainsi, chaque tentative est comptée, et un circuit ouvert arrête les essais. Le délai est au plus près de l'appel, un par tentative ; l'échéance globale borne l'ensemble. Ne réessayez jamais sur « circuit ouvert » ou « cloison pleine ».
