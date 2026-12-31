# Partie IX. Sécurité by design

[Tous les corrigés](README.md) · [Read in English](../solutions/09-part-ix.md)

## P081 · Zéro confiance

### Question 1

**Énoncé.** Pourquoi un VPN, même protégé par un double facteur, ne suffit-il pas à faire du zéro confiance ?

**Réponse courte.** Le VPN donne accès au réseau entier une fois connecté ; le zéro confiance vérifie chaque requête, chaque ressource, chaque fois.

**Explication.** Exemple : le poste d'un agent, connecté au VPN, est infecté. Depuis ce poste, l'attaquant voit toutes les machines du réseau et essaie chacune. Avec un point d'application devant chaque service, il n'a que les droits de l'agent, depuis un appareil jugé sain, avec un second facteur pour les actions sensibles, et chaque refus est journalisé.

### Question 2

**Énoncé.** Pourquoi le PEP distingue-t-il les réponses 401 et 403, et pourquoi ne renvoie-t-il pas la raison du refus ?

**Réponse courte.** 401 : pas d’identité valide ; 403 : identité connue mais action interdite. Donner la raison aide un attaquant à affiner.

**Explication.** 401 dit à l'application « reconnecte la personne » ; 403 lui dit que se reconnecter ne servira à rien. Confondre les deux crée des boucles de connexion. La raison précise (« rôle support manquant ») part dans le journal d'audit, avec un identifiant de corrélation que l'utilisateur peut donner au support : il est aidé, l'attaquant n'apprend rien.

### Exercice

**Énoncé.** Ajoutez à `Decide` un niveau de risque fourni par le fournisseur d’identité, refusez les remboursements au-delà du niveau faible, et écrivez le test correspondant.

**Réponse courte.** Lire le niveau de risque dans le jeton ; refuser le remboursement au-delà du niveau faible ; test avec deux jetons, risque faible accepté, moyen refusé.

**Explication.** DecideWithRisk s'applique après les règles et ne peut que refuser : un risque faible ne remplace jamais le rôle, l'appareil géré ou le double facteur. Un niveau absent ou inconnu est refusé pour les remboursements. La lecture d'une commande reste possible à risque moyen. Dans votre code, ajoutez le champ aux Claims signées, jamais dans un en-tête que le client peut écrire.

**Code testé :** [`p081-zero-confiance/corrige_test.go`](../p081-zero-confiance/corrige_test.go)


## P082 · Identité fédérée

### Question 1

**Énoncé.** Pourquoi PKCE protège-t-il même une application mobile qui ne peut garder aucun secret ?

**Réponse courte.** Le code d’autorisation intercepté est inutile sans le vérificateur, gardé par l’application qui a lancé la demande.

**Explication.** Déroulé d'une attaque : une application malveillante du téléphone s'enregistre sur la même adresse de retour et reçoit le code. Pour l'échanger, il lui faut le vérificateur, une valeur aléatoire créée pour cette connexion et restée dans la mémoire de la vraie application. Le serveur n'en a vu que l'empreinte, dont on ne peut pas remonter à l'original.

### Question 2

**Énoncé.** Un agent quitte Scena à 17 h. Combien de temps garde-t-il l’accès à l’API, et comment le réduire ?

**Réponse courte.** Jusqu’à l’expiration de son jeton d’accès. Réduire : jetons courts, révocation du jeton de rafraîchissement à la sortie, événement de déprovisionnement.

**Explication.** Avec des jetons d'une heure, l'agent garde l'accès jusqu'à 18 h ; avec dix minutes, jusqu'à 17 h 10. Pour les actions sensibles, n'attendez pas : interrogez le fournisseur d'identité à chaque remboursement. Vérifiez aussi les accès hors de ce circuit : clés d'API personnelles, sessions de base de données, compte partagé. Ce sont eux qu'on oublie.

### Exercice

**Énoncé.** Ajoutez la vérification d’une revendication de rôle pour le back-office.

**Réponse courte.** Lire la revendication de rôles du jeton validé et refuser l’accès au back-office sans le rôle requis.

**Explication.** RequireRole appelle d'abord Verify : lire les rôles d'un jeton non vérifié reviendrait à croire l'attaquant sur parole. Le test essaie une liste vide, une valeur nulle et une chaîne au lieu d'une liste : tout est refusé. Répondez 401 si le jeton est mauvais, 403 si le rôle manque. Le nom de la revendication varie selon le fournisseur (roles, groups) : mettez-le en configuration.

**Code testé :** [`p082-identite-federee/corrige_test.go`](../p082-identite-federee/corrige_test.go)


## P083 · Gardien

### Exercice

**Énoncé.** Validez le corps par un schéma JSON.

**Réponse courte.** Valider le corps contre le schéma JSON avant de le transmettre ; rejeter tout champ inconnu.

**Explication.** Validate refuse un champ inconnu, un type faux, une valeur hors bornes et deux documents collés. Le champ « price » du test est l'attaque classique : espérer que le service l'acceptera. Le code utilise une structure Go pour rester sans dépendance ; avec JSON Schema, la ligne équivalente est additionalProperties: false. Le corps lu est remis en place pour le service.

**Code testé :** [`p083-gardien/corrige_test.go`](../p083-gardien/corrige_test.go)


## P084 · Défense en profondeur

### Exercice

**Énoncé.** Ajoutez une barrière de détection qui alerte.

**Réponse courte.** Une barrière qui journalise et alerte au lieu de bloquer, par exemple un compte qui télécharge cent ordonnances en une minute.

**Explication.** Watch observe ce que les barrières laissent passer : chaque lecture d'une ligne est permise, mais 150 en 30 secondes ne ressemblent pas à un agent. Elle alerte une seule fois, au franchissement, et ne bloque rien : un vrai pic d'activité ne doit pas arrêter le support. Fixez le seuil sur un mois d'historique, et écrivez ce que fait la personne qui reçoit l'alerte.

**Code testé :** [`p084-defense-profondeur/corrige_test.go`](../p084-defense-profondeur/corrige_test.go)


## P085 · Moindre privilège

### Exercice

**Énoncé.** Écrivez la politique minimale du service Billets.

**Réponse courte.** Lecture et écriture sur la table des billets et l’objet des PDF de billets, rien d’autre, avec une condition sur l’étiquette de l’environnement.

**Explication.** Sur AWS : dynamodb:GetItem, PutItem et UpdateItem sur la table des billets ; s3:GetObject et PutObject sur tickets/*. Pas de DeleteItem, pas de Scan, pas de ListBucket : le service n'en a pas besoin, et ce sont les actions d'un vol de masse. Partez de zéro, lancez les tests, ajoutez ce qui est refusé. Vérifiez après un mois les droits jamais utilisés.


## P086 · Gestion et rotation des secrets

### Exercice

**Énoncé.** Faites tourner le mot de passe de la base sans coupure.

**Réponse courte.** Créer un second utilisateur, déployer son mot de passe, basculer, puis faire tourner l’ancien : il y a toujours un mot de passe valide en service.

**Explication.** Avec PostgreSQL : app_a et app_b, membres du même rôle propriétaire des droits. 1. Changer le mot de passe de app_b, inactif. 2. Le ranger dans le coffre. 3. Les instances ouvrent leurs nouvelles connexions avec app_b. 4. Attendre qu'il ne reste aucune connexion de app_a (pg_stat_activity). 5. La fois suivante, inverser. Prévoyez une durée de vie maximale des connexions, sinon l'étape 4 ne finit jamais.


## P087 · Chiffrement en transit et au repos

### Exercice

**Énoncé.** Ajoutez un contexte de chiffrement lié à la commande.

**Réponse courte.** Passer l’identifiant de commande comme contexte de chiffrement : déchiffrer exige le même contexte, et chaque usage est journalisé avec lui.

**Explication.** Le contexte est authentifié mais pas chiffré : AES-GCM le prend comme données additionnelles. Le test copie le billet de la commande 81 sur la commande 82 : le déchiffrement échoue, alors que la clé est bonne. Sans contexte, une personne qui peut écrire en base échangerait deux billets sans être vue. N'y mettez rien de secret : il apparaît en clair dans les journaux du KMS.

**Code testé :** [`p087-chiffrement/corrige_test.go`](../p087-chiffrement/corrige_test.go)


## P088 · Authentification mutuelle entre services

### Exercice

**Énoncé.** Écrivez la politique Istio des remboursements.

**Réponse courte.** Une AuthorizationPolicy qui n’autorise vers le service des remboursements que l’identité du service Commande, sur POST /refunds.

**Explication.** La règle tient en quelques lignes : selector sur app: refunds ; action: ALLOW ; from.source.principals: cluster.local/ns/orders/sa/orders ; to.operation: methods POST, paths /refunds. Dès qu'une règle ALLOW existe pour un service, tout le reste est refusé. Passez d'abord PeerAuthentication en STRICT, sinon l'identité de l'appelant n'est pas prouvée. Testez depuis un autre service : la réponse doit être 403.


## P089 · Pare-feu applicatif et protection DDoS

### Exercice

**Énoncé.** Limitez par compte plutôt que par IP.

**Réponse courte.** Remplacer la clé IP par l’identifiant du compte authentifié, et garder une limite IP large pour les requêtes non authentifiées.

**Explication.** Le test montre les deux erreurs évitées : un robot sur cent adresses n'obtient que ses 5 requêtes, et cent employés derrière l'adresse de leur entreprise passent tous. Pour les anonymes, l'adresse reste le seul repère, avec une limite large. La page de connexion demande une troisième règle : limiter les échecs par compte visé, puisque l'attaquant n'est pas encore authentifié.

**Code testé :** [`p089-waf-ddos/corrige_test.go`](../p089-waf-ddos/corrige_test.go)


## P090 · Journal d'audit immuable

### Exercice

**Énoncé.** Détectez la suppression de la dernière entrée.

**Réponse courte.** Publier régulièrement l’empreinte de la dernière entrée vers un stockage séparé ; à la vérification, l’empreinte publiée doit figurer dans la chaîne.

**Explication.** Anchor garde deux choses : la longueur et l'empreinte de la tête. Couper la fin laisse une chaîne valide : Verify ne voit rien, Matches voit qu'il manque des entrées. Combler le trou par une nouvelle entrée échoue aussi, car l'empreinte à cette position a changé. Publiez l'ancre chaque minute dans un compte où l'administrateur du journal n'a aucun droit : c'est la durée maximale d'effacement invisible.

**Code testé :** [`p090-journal-audit/corrige_test.go`](../p090-journal-audit/corrige_test.go)


## Synthèse de la partie IX

### Question 1

**Énoncé.** Classez les cinq faiblesses par gravité, et proposez pour chacune le pattern qui la traite.

**Réponse courte.** Clé dans le dépôt, rôle IAM partagé, connexion par mot de passe, ordonnances sans contrôle d’accès, journaux courts dans le même compte. Patterns : P086, P085, P082, P048, P090.

**Explication.** Justification de l'ordre : la clé du dépôt est exploitable tout de suite, par toute personne qui a lu le code, donc on la change aujourd'hui, avant même de nettoyer l'historique. Le rôle partagé vient ensuite, car il multiplie l'effet de toute autre faille. Les ordonnances sont des données de santé : leur accès non contrôlé engage aussi une obligation de notification, à voir avec un juriste.

### Question 2

**Énoncé.** Un médecin se fait voler sa session. Décrivez ce que l’attaquant peut faire avant, puis après vos changements.

**Réponse courte.** Avant : tout le back-office, toutes les ordonnances. Après : seulement ce que la session voit, jusqu’à expiration, avec MFA résistant à l’hameçonnage et alerte.

**Explication.** Ajoutez une ligne de temps. Avant : l'attaquant télécharge toutes les ordonnances en une nuit, et les journaux sont effacés après quelques jours. Après : la session vaut dix minutes, l'appareil inconnu est refusé, cent dossiers ouverts en une minute déclenchent une alerte (P084), et l'on sait exactement lesquels ont été vus. Savoir quoi annoncer aux patients est un résultat à part entière.

### Question 3

**Énoncé.** Comment changer la clé de visioconférence sans couper les consultations en cours ?

**Réponse courte.** Coffre de secrets, deux clés valides pendant la transition, nouvelles sessions sur la nouvelle clé, retrait de l’ancienne à la fin des consultations.

**Explication.** Vérifiez d'abord que le fournisseur accepte deux clés à la fois. Ordre : créer la nouvelle clé, la ranger dans le coffre, laisser les services la relire, constater dans les métriques qu'aucune nouvelle session n'utilise l'ancienne, attendre la durée de la plus longue consultation, puis la supprimer. Si la clé a déjà fuité, raccourcissez l'attente et prévenez les médecins.

### Question 4

**Énoncé.** Quelles actions doivent figurer dans le journal d’audit, et combien de temps les garder ?

**Réponse courte.** Connexions, accès aux dossiers, création et téléchargement d’ordonnances, changements de droits. Conservation selon la réglementation, dans un compte séparé.

**Explication.** Pour chaque ligne : qui, quoi, sur quel dossier, quand, depuis quel appareil, et le résultat, refus compris. N'écrivez jamais le contenu médical : le journal deviendrait une seconde base de santé à protéger. Notez aussi la lecture du journal lui-même. La durée exacte dépend du pays et de votre statut : demandez-la à un juriste et inscrivez sa réponse dans un ADR.

### Projet

**Énoncé.** Dessinez le chemin d’une ordonnance, de sa création à son téléchargement, avec chaque contrôle.

**Réponse courte.** Création par le médecin authentifié, signature, stockage chiffré, lien signé court pour le patient, journal à chaque étape.

**Explication.** Pour chaque étape, écrivez le contrôle et son échec. Création : rôle médecin et patient suivi, sinon 403. Signature : clé dans le KMS. Stockage : chiffré avec le numéro d'ordonnance comme contexte (P087). Lien : dix minutes, un seul fichier (P048), envoyé après authentification du patient et jamais dans l'e-mail lui-même. Téléchargement : une ligne d'audit. Puis essayez d'ouvrir l'ordonnance d'un autre patient.
