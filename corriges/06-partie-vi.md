# Partie VI. Cache et performance

[Tous les corrigés](README.md) · [Read in English](../solutions/06-part-vi.md)

## P051 · Cache à côté

### Question 1

**Énoncé.** Pourquoi l’effacement est-il idempotent, et pas la mise à jour ?

**Réponse courte.** Effacer deux fois laisse le même état ; mettre à jour deux fois dans le désordre peut laisser l’ancienne valeur.

**Explication.** Le scénario : deux écritures, 90 puis 80 places. La base finit à 80. Si les mises à jour du cache arrivent dans l'ordre 80 puis 90, le cache affiche 90 jusqu'à son expiration. Avec deux effacements, l'ordre ne compte pas : la prochaine lecture recharge 80. Rejouer un effacement après un échec est donc toujours sûr.

### Question 2

**Énoncé.** Le cache tombe à 18 h. Que devient la base, et comment la protéger ?

**Réponse courte.** Toute la lecture tombe sur la base, qui sature. Protection : délai et disjoncteur vers la base, fusion des requêtes (P057), délestage, cache local court.

**Explication.** Chiffrez avant l'incident : avec 95 % de réussite du cache et 20 000 lectures par seconde, la base en reçoit 1 000. Sans cache, 20 000, vingt fois plus. Décidez donc à l'avance combien elle peut en prendre, et refusez le reste par délestage (P019). Au redémarrage, le cache est vide : remontez le trafic par paliers. Testez-le un matin calme en coupant réellement le cache.

### Exercice

**Énoncé.** Ajoutez au code un jeton de bail : seul le lecteur qui l’a reçu peut ranger la valeur.

**Réponse courte.** La lecture qui manque reçoit un jeton ; une écriture invalide le jeton ; au rangement, la valeur n’est acceptée que si le jeton est encore valide.

**Explication.** Le test rejoue la course : un lecteur lent lit « 412 places », une écriture passe à « complet » et efface le bail, puis le lecteur essaie de ranger son ancienne valeur. Set refuse, car son jeton n'est plus celui du bail. Avec Redis, la vérification et l'écriture doivent former une seule opération, donc un petit script Lua. Sans bail, l'ancienne valeur resterait affichée jusqu'à l'expiration.

**Code testé :** [`p051-cache-a-cote/corrige_test.go`](../p051-cache-a-cote/corrige_test.go)


## P052 · Lecture et écriture traversantes

### Exercice

**Énoncé.** Ajoutez une durée de vie aux entrées.

**Réponse courte.** Une date d’expiration par entrée ; une lecture après expiration recharge depuis la source.

**Explication.** TTL enveloppe le cache de la fiche et retient la date de chargement de chaque clé. À l'expiration, l'entrée est retirée, et la lecture suivante passe par le chargeur. Ajoutez une part d'aléa à la durée (P051) pour que les clés créées ensemble n'expirent pas ensemble. L'expiration sert de filet : elle corrige aussi les écritures faites directement en base, que le cache ne voit pas.

**Code testé :** [`p052-lecture-ecriture-traversantes/corrige_test.go`](../p052-lecture-ecriture-traversantes/corrige_test.go)


## P053 · Écriture différée

### Exercice

**Énoncé.** Ajoutez le minuteur et l’arrêt propre.

**Réponse courte.** Un minuteur vide le tampon à intervalle fixe ; à l’arrêt, on bloque les écritures, on vide le tampon, puis on quitte.

**Explication.** Run reçoit le minuteur en paramètre, ce qui rend le test exact, sans attente. À l'arrêt, l'ordre est essentiel : fermer d'abord le serveur HTTP, attendre les requêtes en cours, puis annuler le contexte du compteur. Dans l'autre sens, des vues arriveraient après le dernier vidage. Un arrêt brutal (kill -9, panne) perd au plus un intervalle : acceptable pour des vues, pas pour des ventes.

**Code testé :** [`p053-ecriture-differee/corrige_test.go`](../p053-ecriture-differee/corrige_test.go)


## P054 · Réseau de diffusion de contenu

### Exercice

**Énoncé.** Ajoutez `stale-while-revalidate`.

**Réponse courte.** L’en-tête Cache-Control stale-while-revalidate=60 : le CDN sert l’ancienne version pendant qu’il recharge en arrière-plan.

**Explication.** SWR distingue trois âges : frais, servi tel quel ; périmé mais tolérable, servi tout de suite avec une seule recharge en arrière-plan ; trop vieux, on attend l'origine. Côté HTTP, la directive s'écrit s-maxage=60, stale-while-revalidate=60. Conséquence à accepter : après une modification, une personne au moins voit encore l'ancienne page. Pour une correction urgente, purgez (P056).

**Code testé :** [`p054-reseau-diffusion/corrige_test.go`](../p054-reseau-diffusion/corrige_test.go)


## P055 · Hébergement de contenu statique

### Exercice

**Énoncé.** Écrivez le manifeste nom d’origine vers nom à empreinte.

**Réponse courte.** Un fichier JSON qui associe chaque nom d’origine à son nom avec empreinte, généré au build et lu par les pages.

**Explication.** Manifest calcule le nom de chaque fichier et produit un JSON aux clés triées : deux constructions identiques donnent le même fichier. Asset échoue sur un nom absent, au lieu de publier un lien cassé. À la mise en ligne, envoyez d'abord les fichiers à empreinte, ensuite les pages qui les citent, et gardez les anciens quelques jours pour les onglets déjà ouverts.

**Code testé :** [`p055-contenu-statique/corrige_test.go`](../p055-contenu-statique/corrige_test.go)


## P056 · Invalidation de cache

### Exercice

**Énoncé.** Propagez l’effacement jusqu’au CDN.

**Réponse courte.** L’événement d’invalidation déclenche aussi un appel de purge à l’API du CDN, par chemin ou par étiquette.

**Explication.** Chain vide le cache applicatif, puis appelle la purge du CDN. Dans l'autre sens, le CDN se rechargerait aussitôt avec l'ancienne valeur encore présente derrière lui. Si la purge échoue, l'erreur remonte et l'événement n'est pas acquitté : il sera relivré, sans danger puisque les deux effacements sont idempotents. Gardez une durée courte au CDN, comme filet.

**Code testé :** [`p056-invalidation-cache/corrige_test.go`](../p056-invalidation-cache/corrige_test.go)


## P057 · Fusion des requêtes

### Exercice

**Énoncé.** Ajoutez le rafraîchissement anticipé.

**Réponse courte.** Avant l’expiration, une requête sur cent déclenche un rechargement en arrière-plan ; les autres reçoivent la valeur actuelle.

**Explication.** Early remplace la « requête sur cent » du corrigé court par une probabilité qui augmente à l'approche de l'expiration et avec la durée du chargement. Pour un chargement de 200 ms, presque aucun lecteur ne recharge à 5 secondes de l'échéance, moins de 1 % à une seconde, plus d'un tiers à 200 ms. Combinez avec Group.Do : si deux lecteurs sont tirés ensemble, un seul charge.

**Code testé :** [`p057-fusion-requetes/corrige_test.go`](../p057-fusion-requetes/corrige_test.go)


## P058 · Pagination par curseur

### Exercice

**Énoncé.** Ajoutez la page précédente.

**Réponse courte.** Un second curseur, celui du premier élément, et une requête avec la comparaison inverse et l’ordre inverse, puis remise à l’endroit.

**Explication.** Before part de la première ligne affichée et prend les n lignes qui la précèdent. En SQL, la comparaison et le tri sont inversés pour que la base s'arrête après n lignes, puis le résultat est remis à l'endroit. Le même index sert aux deux sens. Avant la première page, la liste est vide : c'est le signal pour masquer le bouton « précédent ».

**Code testé :** [`p058-pagination-curseur/corrige_test.go`](../p058-pagination-curseur/corrige_test.go)


## P059 · Regroupement des appels

### Exercice

**Énoncé.** Découpez les lots par 100.

**Réponse courte.** Boucler sur les identifiants par tranches de 100 et lancer une requête par tranche.

**Explication.** Chunked enveloppe la fonction de chargement sans modifier le Loader : 250 clés donnent trois requêtes de 100, 100 et 50. Pourquoi une limite : une très longue liste ralentit la planification de la requête et peut dépasser le nombre de paramètres permis. Les tranches peuvent partir en parallèle, mais bornez ce parallélisme (P064), sinon une seule page occupe toutes les connexions.

**Code testé :** [`p059-regroupement-appels/corrige_test.go`](../p059-regroupement-appels/corrige_test.go)


## P060 · Calcul en bordure

### Exercice

**Énoncé.** Vérifiez la signature du jeton en bordure.

**Réponse courte.** La fonction de bordure vérifie la signature et l’expiration du jeton avec une clé publique, et répond 401 sans contacter l’origine.

**Explication.** Guard vérifie la signature, puis l'expiration, et ne connaît que la clé publique : un point de présence compromis ne permet pas de fabriquer des jetons. Le test modifie la date à la main et présente un jeton signé par une autre clé, tous deux refusés sans toucher l'origine. L'origine doit vérifier elle aussi (P084) : quelqu'un peut l'appeler sans passer par la bordure.

**Code testé :** [`p060-calcul-bordure/corrige_test.go`](../p060-calcul-bordure/corrige_test.go)


## Synthèse de la partie VI

### Question 1

**Énoncé.** Quelles réponses mettez-vous en cache, où, et pour combien de temps ? Lesquelles jamais ?

**Réponse courte.** En cache : fiches de film, affiches, horaires (CDN, quelques minutes), plan de salle (secondes). Jamais : le panier, la réservation, le paiement.

**Explication.** Fixez chaque durée par la question « que se passe-t-il si c'est faux pendant ce temps ? ». Une affiche : rien, un an avec empreinte. Un horaire : un spectateur en retard, donc une minute, et une purge sur changement. Un plan de salle : une place déjà prise, l'achat le refusera, quelques secondes suffisent. Un panier dans un cache partagé : le panier de quelqu'un d'autre.

### Question 2

**Énoncé.** Que se passe-t-il à 10 h 00 min 30 s, quand la fiche du film expire ? Comment l’éviter ?

**Réponse courte.** Toutes les requêtes manquent ensemble et frappent la base. Fusion des requêtes, rafraîchissement anticipé et durée de vie avec aléa.

**Explication.** Chiffres pour comprendre : 5 000 lectures par seconde et une requête base de 200 ms, soit 1 000 requêtes identiques lancées avant que la première réponse n'arrive. La fusion par instance les ramène à une par serveur ; un verrou partagé, à une en tout. Avant 10 heures, chargez la fiche à l'avance : l'ouverture est prévue, la première expiration aussi.

### Question 3

**Énoncé.** L’horaire d’une séance change. Comment le faire savoir à tous les caches en moins de cinq secondes ?

**Réponse courte.** Un événement « séance modifiée » invalide le cache applicatif et purge le CDN par étiquette.

**Explication.** Budget des cinq secondes : capture de l'événement 1 s, effacement applicatif 0,1 s, purge du CDN 1 à 2 s selon le fournisseur. Reste le navigateur, que vous ne pouvez pas purger : donnez-lui une durée très courte ou l'obligation de revalider. Mesurez avec une sonde qui modifie une séance de test et chronomètre l'arrivée de la nouvelle valeur.

### Question 4

**Énoncé.** Quelles décisions déplacez-vous en bordure ?

**Réponse courte.** Vérification de jeton, redirection selon le pays, salle d’attente de l’avant-première.

**Explication.** Une décision va en bordure si elle tient dans la requête, ne lit aucune base et peut être refaite ailleurs. La salle d'attente y gagne le plus : elle arrête la foule avant vos serveurs. Le choix d'une place n'y va pas : il demande une réservation cohérente. Prévoyez aussi comment déboguer : journaux de bordure avec le même identifiant de requête que l'origine.

### Projet

**Énoncé.** Dessinez le chemin d’une requête de la fiche du film, du navigateur à la base, avec chaque cache et sa durée.

**Réponse courte.** Navigateur (cache court), CDN (fiche 60 s, affiches un an avec empreinte), passerelle, cache applicatif (30 s, fusion), base.

**Explication.** Additionnez les durées : 60 s au CDN plus 30 s dans l'application, la fiche peut avoir 90 secondes de retard, plus le cache du navigateur. Écrivez ce total sur le schéma. Vérifiez ensuite avec les en-têtes Age et X-Cache sur une vraie page. Si la personne voit une erreur de prix, vous saurez quel étage la garde et comment le vider.
