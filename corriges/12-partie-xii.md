# Partie XII. Observabilité et gouvernance

[Tous les corrigés](README.md) · [Read in English](../solutions/12-part-xii.md)

## P111 · Journaux structurés et corrélés

### Exercice

**Énoncé.** Propagez l’identifiant dans les messages d’une file.

**Réponse courte.** Mettre l’identifiant dans les attributs du message et le remettre dans le contexte côté consommateur.

**Explication.** Publish copie l'identifiant du contexte dans les attributs ; Consume le remet avant d'appeler le code métier. Le journal du consommateur porte ainsi le même request_id que l'achat, trois minutes plus tôt. Gardez-le hors du corps : le corps est un contrat versionné (P040). Un message ancien, sans attribut, reçoit un identifiant neuf plutôt qu'une erreur.

**Code testé :** [`p111-journaux/corrige_test.go`](../p111-journaux/corrige_test.go)


## P112 · Traçage distribué

### Exercice

**Énoncé.** Propagez traceparent dans un message de file.

**Réponse courte.** Mettre traceparent dans les attributs du message ; le consommateur crée un segment lié au parent.

**Explication.** StartConsumer reprend l'identifiant de trace et prend le segment du producteur pour parent. Un en-tête absent ou abîmé démarre une nouvelle trace : la supervision ne doit jamais faire échouer un traitement. Si un lot regroupe cent messages, il ne peut pas avoir cent parents : OpenTelemetry prévoit des liens (span links) pour ce cas. Mesurez aussi l'attente dans la file, souvent plus longue que le traitement.

**Code testé :** [`p112-tracage/corrige_test.go`](../p112-tracage/corrige_test.go)


## P113 · Métriques RED et USE

### Exercice

**Énoncé.** Ajoutez un compteur par code de statut.

**Réponse courte.** Un compteur par code de statut, étiqueté par chemin.

**Explication.** Codes compte par route et par code, et ErrRate ne retient que les 5xx. Dans le test, 10 % des réponses ne sont pas des 200, mais seul 1 % est une panne du service : mélanger les deux déclencherait une alerte à chaque robot qui cherche des pages. Surveillez tout de même un bond des 4xx : une application mal livrée envoie soudain des 400.

**Code testé :** [`p113-red-use/corrige_test.go`](../p113-red-use/corrige_test.go)


## P114 · Objectifs de niveau de service et budget d'erreur

### Question 1

**Énoncé.** SLO 99,5 % sur 30 jours, 4 millions de requêtes : combien d’échecs permis ?

**Réponse courte.** 0,5 % de 4 millions : 20 000 échecs.

**Explication.** En temps, 0,5 % de 30 jours font 3 h 36 d'arrêt total. Les 20 000 échecs se dépensent d'un coup ou goutte à goutte : à 4 millions de requêtes par mois, soit 1,5 par seconde en moyenne, un arrêt complet consomme environ 5 550 échecs par heure. Avec un SLO à 99,9 %, il n'en resterait que 4 000, soit 43 minutes.

### Question 2

**Énoncé.** Pourquoi alerter sur deux fenêtres plutôt qu’une ?

**Réponse courte.** La fenêtre longue prouve que le problème est significatif ; la courte vérifie qu’il dure encore, ce qui évite d’appeler pour un incident déjà fini.

**Explication.** Avec les valeurs classiques : 1 heure et 5 minutes, à 14,4 fois la vitesse permise. La seule fenêtre d'une heure continuerait de sonner près d'une heure après la réparation. La seule fenêtre de 5 minutes sonnerait pour un redémarrage de 30 secondes. Ensemble, l'alerte part vite sur un vrai problème et s'éteint en quelques minutes après la correction.

### Exercice

**Énoncé.** Écrivez le SLI et le SLO de la page de recherche de spectacles.

**Réponse courte.** SLI : recherches qui répondent sans erreur en moins de 500 ms, rapportées aux recherches valides. SLO : 99 % sur 30 jours.

**Explication.** Précisez trois points, sinon le chiffre se discute. Où mesurer : au répartiteur, pour compter aussi les pannes de l'application. Que veut dire « valide » : on exclut les 4xx et les robots connus. Que faire d'une recherche sans résultat : c'est une réussite technique, à suivre à part. Partez de la mesure actuelle : un objectif de 99 % quand on est à 96 % est ignoré dès la première semaine.


## P115 · Alertes sur symptômes

### Exercice

**Énoncé.** Classez les dix alertes les plus fréquentes de votre équipe.

**Réponse courte.** Classer chaque alerte : a-t-elle exigé une action immédiate ? Garder en appel les symptômes, transformer les causes en tickets.

**Explication.** Faites un tableau : alerte, nombre sur le mois, action faite, décision. Trois décisions possibles : garder en appel, transformer en ticket, supprimer. Exemple : « CPU > 80 % », 41 fois, aucune action : supprimée ; « certificat expire dans 20 jours », 1 fois : ticket ; « achats en échec > 2 % », 2 fois, action : gardée. Une alerte sans action trois fois de suite change de catégorie d'office.


## P116 · Surveillance synthétique

### Exercice

**Énoncé.** Ajoutez une étape de connexion avec un compte de test.

**Réponse courte.** Une étape de connexion avec un compte de test marqué, dont le mot de passe est dans le coffre.

**Explication.** Login lit le mot de passe dans le coffre au moment de l'exécution ; le client HTTP garde le cookie, et les étapes suivantes sont donc connectées. Le message d'erreur donne le code HTTP, jamais le mot de passe, et le test le vérifie. Marquez le compte de test pour l'exclure des statistiques et des e-mails. Si la connexion demande un second facteur, n'ouvrez pas d'exception large : limitez-la à ce compte et à ces adresses.

**Code testé :** [`p116-synthetique/corrige_test.go`](../p116-synthetique/corrige_test.go)


## P117 · Runbooks et remédiation automatisée

### Exercice

**Énoncé.** Ajoutez une limite de trois gestes par jour.

**Réponse courte.** Compter les gestes du jour ; au-delà de trois, escalader.

**Explication.** Daily ne compte que les gestes vraiment tentés : un diagnostic négatif n'use pas le quota. Le compteur repart le lendemain. La limite ajoute une information que le délai entre deux gestes ne donne pas : un problème corrigé quatre fois dans la journée n'est pas corrigé. L'escalade doit donc citer les trois passages précédents. Gardez le compteur en base si plusieurs instances exécutent le runbook.

**Code testé :** [`p117-runbooks/corrige_test.go`](../p117-runbooks/corrige_test.go)


## P118 · Magasin de configuration externe

### Exercice

**Énoncé.** Ajoutez un retour automatique à la version précédente si les erreurs montent.

**Réponse courte.** Si le taux d’erreur monte après une version, réappliquer la précédente automatiquement.

**Explication.** Guarded compare le taux d'erreur à celui relevé au moment du changement, pendant dix minutes. En cas de hausse, il revient à la dernière version saine et retient la mauvaise : sans cette mémoire, la lecture suivante du magasin la remettrait. Une hausse peut avoir une autre cause ; le retour est alors sans effet et sans danger. Prévenez toujours l'auteur du changement.

**Code testé :** [`p118-configuration/corrige_test.go`](../p118-configuration/corrige_test.go)


## P119 · Architecture pilotée par le coût

### Exercice

**Énoncé.** Calculez le coût par client actif de votre service.

**Réponse courte.** Facture du mois divisée par le nombre de clients actifs du mois.

**Explication.** Définissez « actif » avant de calculer : au moins une commande dans le mois, par exemple. Avec les 28 700 € de la fiche et 52 000 clients actifs, on obtient 0,55 € par client. Suivez la courbe, pas la valeur : si le nombre de clients monte et que ce coût monte aussi, l'architecture ne passe pas à l'échelle. Séparez la part fixe de la part variable avant de prédire.


## P120 · Décisions d'architecture et fonctions de conformité

### Exercice

**Énoncé.** Écrivez une fonction de conformité sur la taille des images.

**Réponse courte.** Un test qui lit la taille des images et échoue au-delà d’un seuil écrit dans un ADR.

**Explication.** CheckImages compare chaque image à la limite écrite dans l'ADR et accepte une dérogation par nom, avec sa propre limite. Le message cite l'ADR : la personne bloquée sait où lire la raison. En intégration continue, la taille vient de « docker image inspect ». Une limite utile se défend : ici, le temps de démarrage d'une instance neuve pendant un pic, qu'il faut mesurer.

**Code testé :** [`p120-adr-conformite/corrige_test.go`](../p120-adr-conformite/corrige_test.go)


## Synthèse de la partie XII

### Question 1

**Énoncé.** Écrivez le SLI et le SLO du parcours « passer commande ». Quelle politique de budget proposez-vous ?

**Réponse courte.** SLI : commandes réussies en moins de 2 s, rapportées aux commandes valides. SLO : 99,5 % sur 30 jours. Politique : gel des livraisons non urgentes quand le budget est épuisé.

**Explication.** Écrivez la politique avant le premier dépassement, signée par la technique et le produit. Budget consommé à 50 % : revue hebdomadaire. À 100 % : seules partent les corrections et ce qui améliore la fiabilité, jusqu'au retour dans l'objectif. Exception : une décision nommée, une par trimestre au plus. Sans signature du produit, le gel sera levé à la première demande.

### Question 2

**Énoncé.** Parmi les 120 alertes, lesquelles gardez-vous en appel ? Donnez la règle de tri.

**Réponse courte.** On garde les symptômes du client (SLO, erreurs, latence, sonde) ; les causes deviennent des tickets.

**Explication.** Résultat attendu : de 120 alertes à une dizaine en appel. Pour chaque alerte gardée, exigez un lien vers son runbook et un responsable. Faites le tri en une réunion, puis supprimez vraiment le reste ; une alerte coupée « provisoirement » revient. Suivez ensuite un chiffre : le nombre d'appels par semaine et la part qui a demandé une action. Visez plus de la moitié.

### Question 3

**Énoncé.** Quel coût unitaire suivez-vous, et quelles sont les trois premières actions pour expliquer la hausse ?

**Réponse courte.** Coût par commande. Actions : étiqueter les ressources, couper les environnements inutiles, réduire les journaux.

**Explication.** Commencez par la part non étiquetée : dans la fiche, elle vaut 18 % de la facture, et personne ne peut l'expliquer. Exemple d'analyse : usage +6 %, coût +38 % ; si le coût par commande avait été stable, la hausse serait de 6 %. Les 32 points restants viennent d'une décision, pas de la croissance. Cherchez la date où la courbe change et les livraisons de ce jour-là.

### Question 4

**Énoncé.** Quelles trois décisions écrivez-vous d’abord en ADR, et laquelle devient un test ?

**Réponse courte.** Langage et frontières des services, base de données, hébergement. La règle de dépendances devient un test.

**Explication.** Choisissez les décisions coûteuses à défaire, pas les plus récentes. Pour celle qui devient un test, prenez une règle binaire : « le domaine n'importe pas l'infrastructure » se vérifie en une seconde ; « le code est simple », non. Un ADR tient sur une page et contient les options rejetées, car la question « pourquoi pas X ? » reviendra dans un an, posée par quelqu'un d'autre.

### Projet

**Énoncé.** Concevez le parcours synthétique et son quorum de régions.

**Réponse courte.** Parcours : recherche, panier, commande de test. Trois régions, quorum de deux.

**Explication.** La commande de test doit être marquée de bout en bout : payée avec une carte de test, exclue du chiffre d'affaires, annulée automatiquement, et surtout jamais préparée en cuisine ou à l'entrepôt. Fréquence : toutes les minutes pour la recherche et le panier, toutes les dix pour la commande. Le quorum de deux régions sur trois écarte les pannes du réseau de la sonde elle-même.
