# Partie X. SaaS multi-tenant

[Tous les corrigés](README.md) · [Read in English](../solutions/10-part-x.md)

## P091 · Isolation en silo

### Exercice

**Énoncé.** Calculez le prix plancher d’un silo.

**Réponse courte.** Coût de l’infrastructure dédiée, plus exploitation et support, plus marge ; il fixe le prix minimum de l’offre silo.

**Explication.** Exemple avec les 1 800 € par mois de la fiche : une demi-journée d'exploitation par semaine à 500 € la journée ajoute 1 000 €, soit 2 800 €. Avec 40 % de marge sur le prix de vente, le plancher est 2 800 / 0,6 = 4 667 € par mois. Diviser par 0,6 n'est pas multiplier par 1,4, qui ne donnerait que 29 % de marge. Demandez aussi un engagement d'un an.


## P092 · Mutualisation en pool

### Exercice

**Énoncé.** Déplacez un client devenu gros vers un silo.

**Réponse courte.** Créer le silo, copier ses données, synchroniser, basculer le routage, vérifier, puis supprimer ses données du pool.

**Explication.** Ordre détaillé : copie initiale sans arrêt ; capture des changements (P036) pour suivre le retard ; quand il est de quelques secondes, écritures du client en pause ; contrôle des comptes et des sommes ; changement dans l'annuaire (P094) ; reprise. La pause dure moins d'une minute. Gardez les données du pool en lecture seule quelques jours, puis supprimez-les et notez-le.


## P093 · Modèle pont

### Exercice

**Énoncé.** Ajoutez la couche « fichiers ».

**Réponse courte.** Un niveau d’isolation de plus dans la matrice, par exemple un préfixe de stockage par client pour le pool, un bucket dédié pour le silo.

**Explication.** Le code ajoute la couche et la fonction qui rend l'emplacement. Le test parcourt toutes les offres de la matrice : une offre ajoutée plus tard sans modèle de fichiers le fait échouer. Une offre inconnue reçoit le modèle le plus isolé, comme dans Resolve. En pool, le préfixe ne protège rien seul : la politique d'accès doit limiter chaque jeton au préfixe de son client.

**Code testé :** [`p093-pont/corrige_test.go`](../p093-pont/corrige_test.go)


## P094 · Routage selon le tenant

### Exercice

**Énoncé.** Gérez les domaines personnalisés des clients.

**Réponse courte.** Table domaine vers client, certificat géré par domaine, résolution à l’entrée avant le routage.

**Explication.** Verify exige une preuve : le propriétaire publie notre jeton dans une entrée DNS. Sans cela, quelqu'un pourrait déclarer le domaine d'un autre. La table est exacte : « lyon.attacker.example » ne doit pas donner le client lyon, erreur fréquente quand on prend le premier mot du domaine. Vérifiez la preuve chaque semaine : un domaine abandonné puis racheté ne doit plus mener au client.

**Code testé :** [`p094-routage-tenant/corrige_test.go`](../p094-routage-tenant/corrige_test.go)


## P095 · Maîtrise du voisin bruyant

### Exercice

**Énoncé.** Donnez deux tours aux clients Pro.

**Réponse courte.** Dans l’ordonnanceur équitable, deux tours consécutifs pour les clients Pro.

**Explication.** Weighted garde le même client deux fois de suite si son poids est 2. Le test montre l'ordre obtenu : a, pro, pro, b. Quand la file d'un client Pro se vide au milieu de ses deux tours, le tour restant est perdu, pas reporté. Le poids mesure des tours, pas du temps : si un export Pro dure dix fois plus longtemps, comptez les secondes consommées.

**Code testé :** [`p095-voisin-bruyant/corrige_test.go`](../p095-voisin-bruyant/corrige_test.go)


## P096 · Contexte tenant et sécurité au niveau ligne

### Question 1

**Énoncé.** Pourquoi `SET app.tenant_id` sans `LOCAL` est-il dangereux avec un pool de connexions ?

**Réponse courte.** Le réglage reste sur la connexion rendue au pool : la requête suivante d’un autre client s’exécute avec le mauvais tenant.

**Explication.** Reproduisez-le en deux connexions partagées : la requête du client lyon fait SET, rend la connexion ; la suivante, qui oublie de poser son client, voit les lignes de lyon. Avec SET LOCAL ou set_config(…, true), la valeur disparaît à la fin de la transaction, et la requête suivante ne voit rien. Conséquence : toute requête doit être dans une transaction, même une lecture.

### Question 2

**Énoncé.** Le cache Redis (P051) partage-t-il la même garantie ? Comment l’obtenir ?

**Réponse courte.** Non : il faut préfixer chaque clé par le tenant, côté code, avec un test.

**Explication.** Mettez le préfixe dans une seule fonction, qui lit le client dans le contexte et refuse d'en fabriquer un s'il manque. Interdisez l'accès direct au client Redis avec un test d'architecture (P004). Redis sait aussi limiter un utilisateur à un motif de clés (ACL ~lyon:*), utile pour quelques grands clients. Pensez aux autres copies : CDN, index de recherche, journaux.

### Exercice

**Énoncé.** Écrivez le test d’accès croisé pour toutes les tables du pool.

**Réponse courte.** Pour chaque table, insérer des lignes pour deux tenants, se connecter comme le premier et vérifier qu’aucune ligne du second n’est visible.

**Explication.** Le fichier SQL contient deux fonctions, testées sur PostgreSQL 16. unprotected_tables lit le catalogue de la base et nomme les tables sans RLS forcée, sans politique ou sans tenant_id obligatoire : une table créée demain sera vérifiée sans toucher au test. leaking_tables se connecte avec le rôle de l'application et compte les lignes des autres. Elle signale aussi une table sans ligne de test, qui passerait pour saine.

**SQL testé sur PostgreSQL 16 :** [`p096-cross-tenant.sql`](sql/p096-cross-tenant.sql)


## P097 · Niveaux de service par offre

### Exercice

**Énoncé.** Ajoutez une marge de 10 % sur les pics.

**Réponse courte.** Dimensionner les limites de l’offre sur le pic multiplié par 1,1.

**Explication.** WithMargin sépare deux seuils : à 1 200 requêtes, l'appel passe mais il est signalé ; à 1 320, il est refusé. Le signalement sert deux fois : un en-tête d'avertissement au client et une liste pour l'équipe commerciale. Ne publiez pas la marge, sinon elle devient la nouvelle limite. Pour de petites limites, l'arrondi compte : 1 export simultané devient 2, soit le double ; appliquez alors la limite exacte.

**Code testé :** [`p097-niveaux-offre/corrige_test.go`](../p097-niveaux-offre/corrige_test.go)


## P098 · Embarquement automatisé du tenant

### Exercice

**Énoncé.** Ajoutez la suppression complète d’un client.

**Réponse courte.** Une saga de suppression : données, fichiers, comptes, entrées de facturation, avec un certificat de suppression.

**Explication.** Offboard réutilise le journal d'étapes de la création : après un échec, on relance sans supprimer deux fois. Le certificat n'est délivré qu'après relecture de chaque magasin ; dans le test, la sauvegarde oubliée le bloque. Ordre : couper les accès d'abord, les données ensuite. Les sauvegardes et les factures suivent des durées légales : dites au client ce qui reste, où et jusqu'à quand.

**Code testé :** [`p098-embarquement/corrige_test.go`](../p098-embarquement/corrige_test.go)


## P099 · Drapeaux de fonctionnalité

### Exercice

**Énoncé.** Écrivez le test qui échoue si un drapeau a dépassé sa date.

**Réponse courte.** Lire tous les drapeaux et leur date de retrait ; le test échoue si un drapeau a dépassé sa date.

**Explication.** Expired signale un drapeau le lendemain de sa date, et aussi un drapeau sans date : l'oubli le plus courant. Le message contient le responsable, pour savoir à qui s'adresser. Dans votre dépôt, passez time.Now() et faites échouer la construction. Pour ne pas bloquer une correction urgente, avertissez d'abord pendant deux semaines. Un drapeau d'arrêt d'urgence est permanent : rangez-le dans une autre liste.

**Code testé :** [`p099-drapeaux/corrige_test.go`](../p099-drapeaux/corrige_test.go)


## P100 · Mesure de consommation par tenant

### Exercice

**Énoncé.** Répartissez le stockage en plus du calcul.

**Réponse courte.** Mesurer le volume stocké par client et le multiplier par le prix du giga-mois.

**Explication.** Shares applique à chaque facture sa propre mesure. Dans le test, l'archive ne représente que 10 % du calcul mais 99 % du stockage : son coût passe de 100 à 2 080 €, et elle devient le client le plus cher. Mesurez le stockage chaque jour et faites la moyenne du mois : un relevé en fin de mois manque ce qui a été ajouté puis supprimé.

**Code testé :** [`p100-mesure-tenant/corrige_test.go`](../p100-mesure-tenant/corrige_test.go)


## Synthèse de la partie X

### Question 1

**Énoncé.** Proposez la matrice d’isolation (P093) pour les offres gratuite, établissement et rectorat.

**Réponse courte.** Gratuite : pool. Établissement : pool avec quotas. Rectorat : silo par le modèle pont.

**Explication.** Justifiez chaque case par un risque et un prix. Gratuite : tout partagé, sinon l'offre perd de l'argent. Établissement : partagé, avec des limites et une clé de chiffrement propre si demandée. Rectorat : calcul partagé, base séparée, car un appel d'offres public exige souvent la séparation des données, rarement celle des serveurs. Relisez le texte de l'appel d'offres avant d'offrir un silo complet.

### Question 2

**Énoncé.** Comment ajouter `tenant_id` et la RLS aux tables anciennes sans interruption ?

**Réponse courte.** Ajouter la colonne avec une valeur par défaut, remplir par lots, poser les contraintes, activer la RLS table par table.

**Explication.** Étapes sur PostgreSQL : ADD COLUMN sans valeur (instantané) ; le code écrit tenant_id pour les nouvelles lignes ; remplissage par lots de 5 000 avec pause ; contrainte CHECK … NOT VALID puis VALIDATE, qui évite un long verrou ; NOT NULL ; index CREATE INDEX CONCURRENTLY ; RLS activée en recette, puis table par table. N'utilisez pas de valeur par défaut réelle : une ligne mal rangée deviendrait invisible pour son école.

### Question 3

**Énoncé.** Que faites-vous des exports de fin de trimestre ?

**Réponse courte.** Les faire passer par une file avec un quota par école, la nuit si possible.

**Explication.** Le pic est prévisible, profitez-en : proposez les exports quinze jours avant, calculez ceux des plus grandes écoles la nuit, et affichez l'heure prévue de livraison. Lisez sur un réplica (P042) pour ne pas ralentir la saisie des notes, qui a lieu les mêmes jours. Une file équitable (P095) évite qu'une école de 3 000 élèves passe avant trente petites.

### Question 4

**Énoncé.** Quelles métriques mesurez-vous pour décider du prix de l’offre gratuite ?

**Réponse courte.** Coût par école gratuite, conversion vers l’offre payante, usage.

**Explication.** Formule de départ : coût mensuel par école gratuite × durée moyenne avant conversion / taux de conversion = coût d'acquisition d'une école payante. À 0,40 € par mois, 10 mois et 5 %, on obtient 80 €. Comparez-le au coût de vos autres canaux. Si l'offre gratuite coûte plus, réduisez une limite que les écoles payantes utilisent beaucoup et les gratuites peu.

### Projet

**Énoncé.** Écrivez le flux d’embarquement d’une école, étape par étape, avec ses compensations.

**Réponse courte.** Créer le tenant, la base ou le schéma, le compte administrateur, la configuration, l’e-mail de bienvenue ; compenser chaque étape en cas d’échec.

**Explication.** Écrivez-le comme la liste d'étapes de P098, chacune rejouable. L'e-mail de bienvenue vient en dernier : envoyé trop tôt, il mène à un compte vide. En cas d'échec, reprenez avant de compenser ; ne défaites tout que si l'école abandonne ou après 24 heures. Mesurez deux durées : jusqu'au compte prêt, et jusqu'à la première note saisie, la seule qui compte pour l'école.
