# Partie V. Données à l'échelle

[Tous les corrigés](README.md) · [Read in English](../solutions/05-part-v.md)

## P041 · Base par service

### Exercice

**Énoncé.** Le rapport de la comptabilité joint commandes et paiements. Proposez deux solutions.

**Réponse courte.** Une composition par API, pour un rapport ponctuel ; ou une copie des deux bases par capture des changements dans un entrepôt (P036, P049), pour un rapport régulier.

**Explication.** Le critère de choix est le volume et la fréquence. Composer par API un rapport de 200 lignes une fois par mois est simple et toujours à jour. Pour 2 millions de lignes chaque nuit, l'API serait mise à genoux : prenez l'entrepôt. Dans les deux cas, la comptabilité ne lit jamais les tables des autres services : elle lit un contrat, l'API ou le schéma de l'entrepôt.


## P042 · Réplicas en lecture

### Exercice

**Énoncé.** Comment savoir quand l’utilisateur a écrit pour la dernière fois, sans état serveur ?

**Réponse courte.** Renvoyer au client, après chaque écriture, un jeton portant la position du journal ; il le renvoie à la lecture, et l’on lit sur un réplica qui a dépassé cette position, sinon sur le primaire.

**Explication.** Avec PostgreSQL : après l'écriture, lisez pg_current_wal_lsn() et renvoyez-la dans un cookie signé. À la lecture, comparez avec pg_last_wal_replay_lsn() du réplica ; s'il est en retard, lisez sur la base principale. Signez le jeton : une position inventée enverrait tout le trafic vers la base principale. Variante plus simple : un cookie « a écrit à telle heure », et lecture sur la principale pendant 5 secondes.


## P043 · Partitionnement horizontal

### Question 1

**Énoncé.** Pourquoi 480 plutôt que 512 partitions logiques ?

**Réponse courte.** 480 se divise par 2, 3, 4, 5, 6, 8, 10, 12, 15, 16… : la répartition reste égale avec de nombreux nombres de serveurs ; 512 seulement avec les puissances de deux.

**Explication.** Avec 512 partitions sur 6 hôtes, on obtient 85 ou 86 partitions chacun : l'écart est faible. À 5 hôtes puis 10, 480 reste exact (96 puis 48). La vraie contrainte est ailleurs : ce nombre est difficile à changer ensuite, il doit donc dépasser largement le nombre d'hôtes que vous aurez un jour, sans être si grand que chaque partition devienne minuscule.

### Question 2

**Énoncé.** Un client final veut voir tous ses billets, chez tous les organisateurs. Comment le servir ?

**Réponse courte.** Une table d’index par client final (P047), ou une vue alimentée par événements, plutôt qu’une requête sur toutes les partitions.

**Explication.** Coût comparé : une requête sur 480 partitions attend la plus lente et échoue si une seule est en panne ; la table d'index lit une ligne, puis deux ou trois partitions. Dans les deux cas, la donnée arrive avec un léger retard : après un achat, montrez la commande que le client vient de passer à partir de la réponse d'achat, sans attendre l'index.

### Exercice

**Énoncé.** Écrivez un routeur qui envoie une requête sans clé à toutes les partitions en parallèle et fusionne les résultats, avec un délai global.

**Réponse courte.** Une goroutine par partition, contexte avec délai global, fusion triée des résultats ; une partition en retard est signalée comme manquante plutôt que d’attendre.

**Explication.** Scatter donne un canal avec tampon à ses goroutines : une partition lente ne laisse personne bloqué après la réponse. Il renvoie deux listes, les lignes et les partitions absentes. L'appelant décide : un moteur de recherche affiche ce qu'il a, un rapport comptable refuse un résultat partiel. Gardez ce routeur pour les écrans d'administration ; sur une page client, son coût suit le nombre de partitions.

**Code testé :** [`p043-partitionnement-horizontal/corrige_test.go`](../p043-partitionnement-horizontal/corrige_test.go)


## P044 · Partitionnement vertical et fonctionnel

### Exercice

**Énoncé.** Découpez la table des clients de Scena. Justifiez.

**Réponse courte.** Identité et connexion (lecture fréquente) ; profil et préférences ; données de facturation, rares et sensibles, à part et chiffrées.

**Explication.** Regardez les requêtes réelles avant de couper : la connexion lit trois colonnes, des milliers de fois par minute ; la page de profil en lit vingt, rarement. Le découpage apporte aussi un gain de sécurité : seul le service de facturation reçoit le droit de lire la troisième table. Gardez le même identifiant partout, et une seule transaction pour créer un client.


## P045 · Persistance polyglotte

### Exercice

**Énoncé.** Ajoutez un classement par nombre de mots trouvés.

**Réponse courte.** Compter, pour chaque document, le nombre de mots de la requête trouvés, et trier par ce nombre puis par date.

**Explication.** Ranked change aussi la règle de sélection : Search exige tous les mots, Ranked accepte ceux qui en contiennent au moins un et place les plus complets en tête. Un mot répété dans la requête ne compte qu'une fois. À égalité, le code trie par identifiant pour que deux appels donnent le même ordre ; remplacez ce critère par la date du concert si votre index la garde.

**Code testé :** [`p045-persistance-polyglotte/corrige_test.go`](../p045-persistance-polyglotte/corrige_test.go)


## P046 · Vue matérialisée

### Exercice

**Énoncé.** Ajoutez le remboursement à la vue. Que devient l’idempotence ?

**Réponse courte.** Un événement de remboursement décrémente le total. L’idempotence porte sur l’identifiant de l’événement : un remboursement rejoué ne doit pas décrémenter deux fois.

**Explication.** Le piège est d'utiliser l'identifiant de la vente pour le remboursement : il est déjà dans seen, donc le remboursement serait ignoré. Deux remboursements partiels de la même commande ont besoin de deux identifiants. Le test rejoue le premier trois fois et applique le second une fois. Le nombre de commandes ne baisse pas : une commande remboursée a existé.

**Code testé :** [`p046-vue-materialisee/corrige_test.go`](../p046-vue-materialisee/corrige_test.go)


## P047 · Table d'index

### Exercice

**Énoncé.** Gérez le changement d’e-mail d’un client.

**Réponse courte.** Dans la même transaction, supprimer l’entrée de l’ancien e-mail et créer celle du nouveau ; un contrôle périodique répare les écarts.

**Explication.** Rename fusionne quand la nouvelle adresse a déjà des commandes, ignore un changement de casse et reste sans effet si on le rejoue. Avant de l'appeler, l'adresse doit être vérifiée par un lien envoyé à la nouvelle boîte ; sinon, n'importe qui récupère les billets d'un autre. Une meilleure clé d'index évite le problème : un identifiant de client stable, l'e-mail n'étant qu'un attribut.

**Code testé :** [`p047-table-index/corrige_test.go`](../p047-table-index/corrige_test.go)


## P048 · Clé de valet

### Exercice

**Énoncé.** Ajoutez une taille maximale signée.

**Réponse courte.** Ajouter la taille maximale aux paramètres signés de l’URL ; le stockage refuse un envoi plus grand.

**Explication.** La taille entre dans le calcul de la signature : la changer dans l'URL invalide tout. CheckUpload vérifie la signature d'abord, puis la date, puis la taille, et refuse un envoi sans taille annoncée. Côté fournisseurs : S3 le permet avec une politique POST (content-length-range), pas avec une simple URL PUT signée ; vérifiez ce que votre stockage applique réellement.

**Code testé :** [`p048-cle-valet/corrige_test.go`](../p048-cle-valet/corrige_test.go)


## P049 · Séparer transactionnel et analytique

### Exercice

**Énoncé.** Ajoutez le chiffre par mois. Quelle colonne faut-il copier ?

**Réponse courte.** Le mois de la commande, calculé et copié dans l’entrepôt au moment du chargement, pour grouper sans recalculer.

**Explication.** Le mois dépend du fuseau : une vente du 31 janvier à 23 h 30 UTC est en février à Paris, et le test le vérifie. Fixez donc le fuseau du rapport une fois, au chargement, plutôt que dans chaque requête. La colonne ne contient que quelques valeurs différentes et se compresse très bien. Dans un vrai entrepôt, elle sert aussi de clé de partition, ce qui évite de lire les autres mois.

**Code testé :** [`p049-oltp-olap/corrige_test.go`](../p049-oltp-olap/corrige_test.go)


## P050 · Cohérence à terme et CRDT

### Exercice

**Énoncé.** Écrivez un ensemble OR-Set.

**Réponse courte.** Chaque ajout porte une étiquette unique ; la suppression retire les étiquettes vues ; la fusion fait l’union des ajouts et des suppressions. Un ajout concurrent à une suppression survit.

**Explication.** ORSet garde les étiquettes ajoutées et les étiquettes retirées. Montréal ne retire que l'étiquette qu'il a vue ; l'ajout simultané de Paris en porte une autre, il survit. La fusion est une union : la rejouer ou changer l'ordre ne modifie rien. Le prix : les étiquettes retirées s'accumulent. Il faut les nettoyer une fois que toutes les régions les ont reçues.

**Code testé :** [`p050-crdt/corrige_test.go`](../p050-crdt/corrige_test.go)


## Synthèse de la partie V

### Question 1

**Énoncé.** Quelle clé de partition pour les billets, et quelle table d’index pour la recherche par e-mail ?

**Réponse courte.** Partition par musée pour les billets ; table d’index e-mail vers billets pour la recherche par visiteur.

**Explication.** Vérifiez l'équilibre : si un musée fait 40 % des entrées, il occupera seul une partition. Gardez alors une table de placement (P043) pour lui donner son propre hôte. L'index par e-mail contient des données personnelles : rangez une empreinte de l'adresse plutôt que l'adresse, et appliquez-lui la même durée de conservation qu'aux billets.

### Question 2

**Énoncé.** Quels magasins ajoutez-vous, et lesquels refusez-vous ? Justifiez chaque technologie.

**Réponse courte.** Ajout : moteur de recherche pour les expositions, stockage objet et CDN pour les audioguides. Refus : une base graphe sans besoin de parcours.

**Explication.** Avant chaque ajout, essayez ce que la base sait déjà faire : la recherche plein texte de PostgreSQL suffit souvent jusqu'à quelques centaines de milliers de documents. Chaque magasin de plus demande une sauvegarde, une supervision, des mises à jour et une synchronisation. Écrivez le seuil qui déclenche l'ajout, par exemple « recherche au-dessus de 200 ms au 95e centile ».

### Question 3

**Énoncé.** Vue matérialisée ou entrepôt pour le tableau de la direction ? Quel retard acceptez-vous ?

**Réponse courte.** Vue matérialisée alimentée par événements pour un rafraîchissement à la minute ; un retard d’une à deux minutes est acceptable pour une direction.

**Explication.** La distinction : la vue matérialisée répond vite à des questions connues d'avance ; l'entrepôt répond à des questions nouvelles, plus lentement. La direction veut un tableau fixe, donc une vue. Affichez « à jour à 14 h 32 » : un retard annoncé ne pose pas de question, un retard découvert fait douter de tous les chiffres.

### Question 4

**Énoncé.** Quelles données Singapour peut-il écrire seul, et lesquelles restent dans une région ?

**Réponse courte.** Singapour écrit seul ce qui lui appartient : ses billets, ses musées. Restent dans une région : le catalogue global et la comptabilité.

**Explication.** La règle : une donnée s'écrit dans une seule région, celle de son propriétaire, et se lit partout. Pour un compte de visiteur commun aux deux régions, choisissez une région d'attache. Vérifiez aussi le droit applicable : la résidence des données peut interdire la copie des données personnelles, même en lecture, d'une région vers l'autre.

### Projet

**Énoncé.** Dessinez l’architecture de données cible et l’ordre des migrations.

**Réponse courte.** Recherche d’abord, puis audioguides vers l’objet, puis partition par musée, puis entrepôt, puis Singapour ; chaque étape avec retour arrière.

**Explication.** Pourquoi cet ordre : la recherche et les audioguides se déplacent sans toucher aux ventes, soulagent la base tout de suite et entraînent l'équipe. La partition par musée vient ensuite, car c'est la plus risquée. Pour chaque étape, écrivez trois lignes : ce qui prouve qu'elle a réussi, comment revenir en arrière, et jusqu'à quelle date l'ancien système est conservé.
