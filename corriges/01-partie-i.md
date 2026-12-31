# Partie I. Fondations et découpage

[Tous les corrigés](README.md) · [Read in English](../solutions/01-part-i.md)

## P001 · Scalabilité horizontale

### Exercice

**Énoncé.** Avec σ = 0,05 et κ = 0, quel débit maximal atteint-on, quel que soit le nombre d’instances ? Que faut-il pour le doubler ?

**Réponse courte.** Avec κ = 0, la loi se réduit à celle d’Amdahl : le gain plafonne à 1/σ = 20 fois le débit d’une instance. Pour le doubler, il faut diviser par deux la part sérialisée (σ = 0,025), par exemple en retirant le verrou global ou l’écriture commune.

**Explication.** La loi universelle devient X(N) = N / (1 + 0,05 × (N − 1)). À 20 instances, on obtient 10,3 fois le débit d'une seule ; à 100, 16,8 ; à 1 000, 19,6. Le plafond de 20 n'est jamais atteint, et la moitié du gain est déjà prise à 20 instances. Pour viser 40, chercher d'abord où se trouvent les 5 % : verrou global, séquence de base, journal écrit par une seule connexion.


## P002 · Service sans état

### Question 1

**Énoncé.** Pourquoi l’affinité de session ne rend-elle pas un service sans état ?

**Réponse courte.** La session reste attachée à une instance : si elle meurt ou si l’on retire l’instance, l’utilisateur perd son état. L’état est seulement déplacé dans le répartiteur, pas sorti du service.

**Explication.** Le test qui tranche : tuez une instance pendant une session. Si l'utilisateur doit se reconnecter ou perd son panier, le service a un état. L'affinité ajoute deux autres coûts : la charge se répartit mal, car les vieilles sessions restent sur les vieilles instances, et chaque déploiement doit attendre la fin des sessions.

### Question 2

**Énoncé.** Pour Scena, que mettez-vous dans le cookie, dans Redis et en base ?

**Réponse courte.** Cookie : un jeton signé et court (identifiant, expiration). Redis : la session active, le panier, avec une durée de vie. Base : tout ce qui doit survivre, commandes, billets, préférences.

**Explication.** La règle : demandez ce que coûte la perte. Perdre le cookie oblige à se reconnecter : acceptable. Perdre Redis vide des paniers : gênant, mais réparable. Perdre une commande payée est inacceptable, donc elle va en base avant toute réponse au client. Ne mettez ni prix ni droits dans le cookie sans signature : le client peut le modifier.

### Exercice

**Énoncé.** Faites accepter à `Decode` l’ancienne clé pendant 24 heures après une rotation, et écrivez le test.

**Réponse courte.** Garder la clé courante et l’ancienne avec sa date de retrait. Decode vérifie d’abord avec la courante, puis avec l’ancienne si l’heure est avant le retrait. Test : un jeton signé par l’ancienne clé passe à H+23, échoue à H+25.

**Explication.** Rotation enveloppe deux Codec. On n'essaie l'ancienne clé que si la signature courante est invalide : une session expirée ne doit pas être retentée. On signe toujours avec la nouvelle clé, si bien que les anciens cookies disparaissent d'eux-mêmes. Le test avance une horloge injectée à H+23 puis H+25 ; aucune attente réelle.

**Code testé :** [`p002-service-sans-etat/corrige_test.go`](../p002-service-sans-etat/corrige_test.go)


## P003 · Application douze facteurs

### Exercice

**Énoncé.** Classez chaque facteur selon qu’il aide à monter en charge, à déployer ou à dépanner. Lesquels servent aux trois ?

**Réponse courte.** Monter en charge : processus sans état, concurrence, port exposé. Déployer : base de code, dépendances, build-release-run, parité. Dépanner : journaux en flux, processus d’administration. Configuration et services externes servent aux trois.

**Explication.** Exemple avec Scena. Monter en charge : le processus sans état permet d'ajouter une instance sans rien déplacer. Déployer : la même construction passe de la recette à la production. Dépanner : les journaux écrits sur la sortie standard sont collectés même si l'instance a disparu. La configuration par l'environnement sert aux trois, car elle rend une instance remplaçable, une version promouvable et un réglage lisible.


## P004 · Monolithe modulaire

### Question 1

**Énoncé.** Pourquoi un schéma par module est-il plus efficace qu’une convention de nommage des tables ?

**Réponse courte.** Le schéma est une frontière que la base fait respecter avec des droits ; une convention de nommage n’empêche aucune requête de traverser.

**Explication.** Concrètement : un schéma et un rôle par module, puis GRANT USAGE au seul rôle propriétaire. Une jointure interdite échoue avec « permission denied for schema » dès le premier test, sur le poste du développeur. Avec un préfixe de table, la même jointure fonctionne et n'est vue qu'en revue de code, si quelqu'un la remarque.

### Question 2

**Énoncé.** Citez trois signaux mesurables qui justifieraient de sortir un module en service.

**Réponse courte.** Fréquence de livraison bloquée par un autre module ; profil de charge différent (CPU ou mémoire dix fois supérieurs) ; taux d’incidents causés par le module ; équipe dédiée qui attend les autres.

**Explication.** Fixez le seuil avant de mesurer, sinon tout module semble mériter d'être extrait. Par exemple : plus de deux livraisons par mois retardées par un autre module, une charge dix fois supérieure à celle du reste, ou plus de la moitié des incidents du trimestre. Un seul signal ne suffit pas. Commencez par une optimisation dans le monolithe et mesurez à nouveau.

### Exercice

**Énoncé.** Ajoutez à `Check` une liste d’exceptions connues et faites échouer le test seulement sur les nouvelles violations.

**Réponse courte.** Charger une liste d’exceptions datées depuis un fichier versionné, filtrer les violations qui y figurent, et faire échouer le test sur toute autre. Une exception expirée redevient une violation.

**Explication.** NewViolations compare le trio module source, module cible, fichier. Le fichier compte : sans lui, une exception accordée pour un fichier autoriserait toute nouvelle violation entre les deux mêmes modules. La date rend la dette visible : passé l'échéance, le test échoue de nouveau et l'équipe doit corriger ou prolonger explicitement, avec un commit qui en garde la trace.

**Code testé :** [`p004-monolithe-modulaire/corrige_test.go`](../p004-monolithe-modulaire/corrige_test.go)


## P005 · Contexte délimité

### Exercice

**Énoncé.** Listez trois sens du mot « client » chez Scena. Combien de contextes en déduisez-vous ?

**Réponse courte.** L’acheteur de billets, l’organisateur qui paie la plateforme, le titulaire d’un compte au support. Au moins trois contextes : Vente, Facturation organisateur, Support, chacun avec son propre modèle de « client ».

**Explication.** Le signe qu'il faut séparer : la même colonne change de sens selon l'écran. Le client de la vente a un e-mail et des billets ; celui de la facturation a un numéro de TVA et un contrat ; celui du support a des tickets ouverts. Une table unique finirait avec des dizaines de colonnes nulles. Les contextes échangent un identifiant et des événements, pas la table.


## P006 · Découpage par capacité métier

### Exercice

**Énoncé.** Lancez `Couplings` sur votre dépôt. Quelle paire dépasse 30 % ?

**Réponse courte.** La réponse dépend du dépôt. Une paire au-dessus de 30 % de fichiers modifiés ensemble signale une frontière mal placée : fusionner les deux modules ou déplacer la responsabilité commune.

**Explication.** Lancez-la sur six mois et écartez les commits de plus de 30 fichiers (renommages, mises à jour de dépendances), qui créent de faux couples. Devant une paire au-dessus de 30 %, lisez cinq commits au hasard. S'ils portent toujours sur la même règle, elle est au mauvais endroit : déplacez-la dans un seul module. S'ils portent sur un contrat partagé, versionnez ce contrat.


## P007 · Figuier étrangleur

### Question 1

**Énoncé.** Pourquoi migrer d’abord des lectures plutôt que des écritures ?

**Réponse courte.** Une lecture fausse se corrige en rebasculant ; une écriture fausse corrompt des données. Les lectures permettent de comparer ancien et nouveau sans risque.

**Explication.** Une lecture migrée peut être comparée en direct, puis coupée en une seconde sans conséquence. Une écriture oblige à choisir le système qui fait foi, à recopier dans les deux sens pendant la transition et à prévoir le retour arrière des données. Commencer par les lectures apprend aussi le vrai modèle de l'ancien système, que l'écriture demandera.

### Question 2

**Énoncé.** Billetel envoie les e-mails de confirmation depuis un traitement nocturne. Comment l’étrangler ?

**Réponse courte.** Faire publier par l’ancien système un événement par commande confirmée, puis faire envoyer les e-mails par le nouveau service ; désactiver ensuite l’étape du traitement nocturne.

**Explication.** Trois étapes. 1. Le nouveau service envoie l'e-mail pour 1 % des commandes, et l'ancien traitement les saute grâce à une marque sur la commande. 2. On monte à 100 %, en gardant le traitement nocturne comme filet : il n'envoie que ce qui n'a pas la marque. 3. Quand il n'a rien envoyé pendant un mois, on le supprime. La marque évite le double e-mail.

### Exercice

**Énoncé.** Ajoutez à la façade un mode « ombre » qui envoie une copie des lectures au neuf et journalise les réponses différentes.

**Réponse courte.** La façade sert l’ancien système, envoie une copie de la requête au nouveau en parallèle avec un délai court, compare les réponses et journalise les écarts, sans jamais servir la réponse du neuf.

**Explication.** Shadow répond d'abord au client, puis compare en arrière-plan. Trois pièges traités par le code : seules les lectures (GET) sont copiées, sinon une commande serait passée deux fois ; le contexte de la copie survit à la fin de la requête mais garde son propre délai ; l'en-tête et le corps viennent toujours de l'ancien système. En production, copiez une part du trafic et masquez les champs qui changent à chaque appel (date, identifiant).

**Code testé :** [`p007-figuier-etrangleur/corrige_test.go`](../p007-figuier-etrangleur/corrige_test.go)


## P008 · Couche anticorruption

### Exercice

**Énoncé.** Billetel ajoute l’état « P » pour un billet en attente de paiement. Que changez-vous, et où ?

**Réponse courte.** Seule la couche anticorruption change : sa table de traduction reçoit « P », traduit en « en attente de paiement » du modèle Scena. Le domaine Scena ne voit jamais le code de Billetel.

**Explication.** Deux changements : une constante Pending dans le modèle de Scena, si le métier en a besoin, et la ligne "P" dans la table statuses. Sans cette ligne, l'adaptateur renvoie déjà une erreur explicite plutôt qu'un statut faux : c'est ce qui révèle l'état nouveau. Ajoutez le cas au test de l'adaptateur. Si Scena ne distingue pas l'attente, traduisez « P » vers un statut existant et notez pourquoi.


## P009 · Architecture cellulaire

### Question 1

**Énoncé.** Avec 8 cellules, quelle part des organisateurs touche une panne de cellule ? Et un défaut du routeur ?

**Réponse courte.** Une panne de cellule touche 1/8, soit 12,5 % des organisateurs. Un défaut du routeur touche tout le monde : d’où un routeur minimal, rarement modifié, avec table statique en cache.

**Explication.** Le nombre de cellules fixe l'impact : 25 % avec 4, 12,5 % avec 8, 6,25 % avec 16, mais chaque cellule ajoute un coût fixe. Le routeur, lui, touche toujours 100 %. D'où ses règles : pas d'appel à une base sur le chemin de la requête, une table gardée en mémoire, un déploiement séparé et plus lent que celui des cellules.

### Question 2

**Énoncé.** Pourquoi ne pas déplacer automatiquement les organisateurs d’une cellule malade ?

**Réponse courte.** Le déplacement copie l’état et la charge vers une cellule saine qui peut tomber à son tour ; la panne se propage. On déplace à la main, une fois la cause comprise.

**Explication.** Si la cause est un organisateur dont les requêtes font tomber sa cellule, le déplacer revient à promener la panne. S'il s'agit du matériel, les données de la cellule malade ne sont peut-être pas lisibles, et la copie échouera. La bonne réaction automatique est ailleurs : ne plus y placer de nouveaux venus et réparer la cellule sur place.

### Exercice

**Énoncé.** Implémentez une cellule dédiée : un organisateur réservé à une cellule, que `Route` ne donne à personne d’autre.

**Réponse courte.** Ajouter une table des affectations fixes consultée avant le hachage, et exclure la cellule dédiée de l’ensemble des cellules proposées aux autres. Test : 10 000 organisateurs, aucun ne tombe dans la cellule dédiée sauf le sien.

**Explication.** Le code garde deux structures : la table Pins des réservations, et le routeur de la fiche, qui ne connaît tout simplement pas les cellules réservées. Aucune condition à ne pas oublier : ce que le routeur commun ignore, il ne peut pas l'attribuer. Le test place 10 000 organisateurs et vérifie que la cellule réservée n'en reçoit qu'un.

**Code testé :** [`p009-architecture-cellulaire/corrige_test.go`](../p009-architecture-cellulaire/corrige_test.go)


## P010 · Tampons de déploiement

### Exercice

**Énoncé.** Cellule ou tampon ? Classez trois besoins de Scena et justifiez.

**Réponse courte.** Cellule : isoler les gros organisateurs (panne limitée). Tampon : la Suisse ou un client qui exige ses données à part (exigence réglementaire). Ni l’un ni l’autre : le support interne, qui reste commun.

**Explication.** La question qui sépare les deux : « pourquoi une copie de plus ? ». Pour limiter une panne ou absorber la croissance : une cellule, que l'on remplit et dont le client ne sait rien. Pour respecter un contrat, une loi ou une région : un tampon, que le client connaît et qu'il paie. Si la réponse est « pour une équipe interne », un simple droit d'accès suffit.


## Synthèse de la partie I

### Question 1

**Énoncé.** Quels symptômes de la matrice reconnaissez-vous ? Classez-les par coût pour l’entreprise.

**Réponse courte.** Ralentissement de tous à l’ouverture des grands festivals (voisin bruyant, coût le plus élevé), exigence de résidence suisse (perte du contrat), réécriture tentée (risque projet), monolithe sans frontières (vitesse de livraison).

**Explication.** Pour classer, chiffrez chaque symptôme par an : ventes perdues à l'ouverture (paniers abandonnés × prix moyen), contrat suisse (montant annuel), retards de livraison (jours d'équipe perdus). Le classement change selon l'entreprise. L'intérêt de l'exercice est d'avoir un chiffre en face de chaque ligne, même grossier, avant de choisir un pattern.

### Question 2

**Énoncé.** L’équipe propose de réécrire toute la plateforme en un an. Que répondez-vous, et quel plan proposez-vous à la place ?

**Réponse courte.** Refuser la réécriture d’un bloc : proposer un monolithe modulaire, puis extraire par figuier étrangleur les modules qui souffrent, à commencer par la vente, avec une mesure avant et après chaque étape.

**Explication.** Trois arguments à donner à l'équipe : pendant un an, l'ancien système continue d'évoluer et la cible s'éloigne ; aucune valeur n'est livrée avant la fin ; la bascule unique concentre tout le risque un même jour. Contre-proposition : frontières testées au premier trimestre, vente extraite au deuxième derrière une façade, puis une décision à chaque étape selon les mesures.

### Question 3

**Énoncé.** Choisissez une clé de partition pour des cellules. Que deviennent les rapports transverses ?

**Réponse courte.** L’identifiant du festival. Les rapports transverses ne lisent plus les cellules : ils lisent un entrepôt alimenté par capture des changements (P036, P049).

**Explication.** Vérifiez trois propriétés : la clé est présente dans presque toutes les requêtes, elle ne change jamais, et le plus gros festival tient dans une seule cellule. Le client final traverse les cellules : gardez son compte dans un service commun. Un rapport transverse accepte un retard de quelques minutes ; dites-le à la direction avant de le construire.

### Question 4

**Énoncé.** Le festival suisse justifie-t-il un tampon ? À quelles conditions commerciales ?

**Réponse courte.** Oui si le contrat couvre le coût d’un environnement dédié et de son exploitation : prix plancher, durée d’engagement, et même code déployé partout.

**Explication.** Calcul à présenter : coût mensuel d'un environnement complet, plus le temps d'exploitation (mises à jour, supervision, astreinte), plus la marge. Si le festival paie moins, proposez le chiffrement avec une clé qu'il détient, dans une région conforme, avant un tampon. Refusez toute branche de code à part : c'est elle qui coûte le plus cher au bout de deux ans.

### Projet

**Énoncé.** Rédigez trois décisions d’architecture (contexte, options, choix, conséquence) qui ordonnent les patterns de cette partie pour Festivalia sur dix-huit mois.

**Réponse courte.** Trois ADR : 1. monolithe modulaire et frontières testées (mois 1 à 6) ; 2. cellules par festival pour isoler les ouvertures (mois 6 à 12) ; 3. tampon suisse pour les clients qui le paient (mois 12 à 18). Chacun avec options rejetées et conséquences.

**Explication.** Exemple d'ADR complet. Contexte : l'ouverture d'un grand festival ralentit les autres. Options : grossir la base, limiter le débit, cellules. Choix : cellules par festival. Conséquences : un routeur à maintenir, un entrepôt pour les rapports, un coût fixe par cellule. Critère de retour : si moins de 5 % des ralentissements viennent des grands festivals, on abandonne. Le critère de retour est ce qui manque le plus souvent.
