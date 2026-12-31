# Partie XIII. Applications IA à l'échelle

[Tous les corrigés](README.md) · [Read in English](../solutions/13-part-xiii.md)

## P121 · Passerelle LLM

### Exercice

**Énoncé.** Ajoutez un délai maximal par appel et un disjoncteur (P063).

**Réponse courte.** Un contexte avec délai par appel et un disjoncteur par fournisseur dans la passerelle.

**Explication.** Protected enveloppe un fournisseur sans changer la passerelle. Dans le test, un fournisseur qui ne répond plus n'est appelé que trois fois sur dix ; les autres demandes vont tout de suite au suivant. L'annulation par l'utilisateur n'est pas comptée comme une panne. Pour une réponse en flux, fixez deux délais : un court pour le premier jeton, un plus long pour la fin.

**Code testé :** [`p121-passerelle-llm/corrige_test.go`](../p121-passerelle-llm/corrige_test.go)


## P122 · Cache sémantique

### Exercice

**Énoncé.** Mesurez le taux de faux positifs sur cent paires annotées.

**Réponse courte.** Annoter cent paires « même question ou pas », mesurer les faux positifs au seuil choisi, et ajuster le seuil.

**Explication.** Measure donne deux nombres pour un seuil : la part de réponses servies qui sont fausses et la part de bonnes réponses manquées. Lowest cherche le seuil le plus bas qui respecte votre limite. Les paires du test sont fabriquées : prenez cinquante questions proches de sens différent, par exemple « annuler ma commande » et « modifier ma commande ». Avec cent paires, zéro erreur observée laisse encore possible un taux réel d'environ 3 %.

**Code testé :** [`p122-cache-semantique/corrige_test.go`](../p122-cache-semantique/corrige_test.go)


## P123 · Génération augmentée par récupération

### Question 1

**Énoncé.** Pourquoi le chevauchement entre extraits ?

**Réponse courte.** Pour ne pas couper une règle en deux : chaque frontière est couverte par deux extraits.

**Explication.** Exemple : « remboursement sous trente jours » à la fin d'un extrait et « sauf pour les billets à tarif réduit » au début du suivant. Sans chevauchement, l'assistant promet un remboursement auquel la personne n'a pas droit. 10 à 20 % de la taille suffisent en général ; davantage gonfle l'index et renvoie deux fois le même texte. Couper aux titres et aux paragraphes règle souvent mieux le problème.

### Question 2

**Énoncé.** La bonne règle existe mais l’assistant répond « je ne sais pas » : où chercher ?

**Réponse courte.** Dans la recherche : découpage, seuil, filtre, recherche hybride (P124).

**Explication.** Procédez dans l'ordre, avec cette question précise : le document est-il dans l'index, et à jour ? Quel extrait la contient, et à quel rang ressort-il ? S'il est au rang 14 alors que vous en gardez 5, le problème est le classement ; s'il n'apparaît pas, c'est le découpage ou le vocabulaire ; s'il est dans le prompt, c'est la consigne. Ajoutez la question au jeu d'évaluation (P129).

### Exercice

**Énoncé.** Ajoutez un filtre par client à Search.

**Réponse courte.** Ajouter le client aux métadonnées de chaque extrait et filtrer par client avant la similarité.

**Explication.** Tenanted sépare les extraits par client avant toute recherche. Le test met dix extraits plus proches chez un autre client : en filtrant après, les cinq meilleurs seraient tous écartés et la réponse serait vide ; en oubliant le filtre, ils fuiraient. Un client vide ou inconnu ne donne rien, jamais « tout ». Le client vient du jeton vérifié, pas de la question ni du modèle.

**Code testé :** [`p123-rag/corrige_test.go`](../p123-rag/corrige_test.go)


## P124 · Recherche hybride vectorielle et lexicale

### Exercice

**Énoncé.** Ajoutez un reclassement des dix premiers résultats.

**Réponse courte.** Un modèle de reclassement note les dix premiers résultats par rapport à la question, et l’on trie par cette note.

**Explication.** Rerank ne note que les dix premiers : le modèle lit chaque paire question et document, ce qui coûte trop cher sur tout l'index. En cas de panne, le classement fusionné est rendu tel quel. Le reclassement ne rattrape pas un document absent des dix : mesurez d'abord la part des questions dont la bonne réponse y figure. Si elle est faible, travaillez la recherche avant d'ajouter ce modèle.

**Code testé :** [`p124-recherche-hybride/corrige_test.go`](../p124-recherche-hybride/corrige_test.go)


## P125 · Routage et repli de modèles

### Exercice

**Énoncé.** Ajoutez un routage par longueur de contexte.

**Réponse courte.** Choisir la chaîne selon la taille du prompt : au-delà d’un seuil, un modèle à grande fenêtre.

**Explication.** Fit retire de la chaîne les modèles trop petits, en réservant la place de la réponse : un prompt de 7 500 jetons ne tient pas dans une fenêtre de 8 000 si l'on en attend 1 000. Si aucun modèle ne convient, il renvoie une erreur : couper le texte en silence donnerait une réponse fausse sans que personne le sache. Comptez les jetons avec l'outil du fournisseur, pas en mots.

**Code testé :** [`p125-routage-modeles/corrige_test.go`](../p125-routage-modeles/corrige_test.go)


## P126 · Garde-fous

### Exercice

**Énoncé.** Ajoutez la détection des numéros de téléphone.

**Réponse courte.** Une expression régulière des formats de numéros de téléphone, avec remplacement par [téléphone].

**Explication.** L'expression couvre les formats français et internationaux, avec espaces, points ou tirets. Le test vérifie aussi ce qu'elle ne doit pas toucher : numéro de commande, date, prix, ISBN. C'est là que ces expressions échouent le plus. Adaptez-la à vos pays et complétez le test à chaque erreur vue. Masquez également les journaux : le prompt y est souvent copié en entier.

**Code testé :** [`p126-garde-fous/corrige_test.go`](../p126-garde-fous/corrige_test.go)


## P127 · Orchestration d'agents

### Exercice

**Énoncé.** Ajoutez un budget de coût en euros au superviseur.

**Réponse courte.** Additionner le coût de chaque étape et arrêter au-delà du budget en euros.

**Explication.** Costed enveloppe un agent et réserve son prix estimé avant l'appel : le troisième appel est refusé, pas facturé. Le superviseur ne change pas. Notez qu'il réessaie une étape en échec : le second essai est compté aussi, ce qui est juste, puisqu'il est payé. Après l'appel, remplacez l'estimation par le coût réel. Fixez aussi un budget par jour, tous plans confondus.

**Code testé :** [`p127-agents/corrige_test.go`](../p127-agents/corrige_test.go)


## P128 · Humain dans la boucle

### Exercice

**Énoncé.** Ajoutez une validation groupée pour dix actions semblables.

**Réponse courte.** Regrouper les actions de même type et de même risque en une seule décision, avec le détail de chacune.

**Explication.** ApproveGroup vérifie toutes les actions avant d'en exécuter une seule, et refuse un lot qui mélange les natures : le test glisse une suppression de compte parmi des remboursements. Chaque action garde sa propre trace. La limite de dix n'est pas technique : au-delà, on valide sans lire. Affichez les montants et la somme, et mettez en évidence l'action qui s'écarte des autres.

**Code testé :** [`p128-humain-boucle/corrige_test.go`](../p128-humain-boucle/corrige_test.go)


## P129 · Évaluation continue et observabilité des LLM

### Exercice

**Énoncé.** Ajoutez trois cas tirés des réclamations du mois.

**Réponse courte.** Trois réclamations du mois deviennent des cas, avec faits attendus et affirmations interdites ; un cas critique si elle porte sur un remboursement.

**Explication.** Le test suit le bon ordre : il montre d'abord que l'ancienne version échoue sur les trois plaintes, puis que la nouvelle réussit. Un cas qui passait déjà avant la correction ne protège rien. Le cas du remboursement est critique, car la réponse engage l'entreprise. Retirez les noms et numéros avant de ranger une réclamation dans le dépôt, et gardez le lien vers le dossier d'origine.

**Code testé :** [`p129-evaluation/corrige_test.go`](../p129-evaluation/corrige_test.go)


## P130 · Inférence par lots asynchrone

### Exercice

**Énoncé.** Ajoutez une limite de coût par lot.

**Réponse courte.** Additionner le coût estimé de chaque lot et ne pas soumettre au-delà de la limite.

**Explication.** Capped refuse le lot avant l'envoi, et ses éléments reviennent dans la liste des échecs : rien n'est perdu. Le test montre la suite utile : en redécoupant, seul l'élément mille fois trop long reste à examiner. Attention aux reprises de Process : un lot refusé pour son coût le sera encore au tour suivant. Ajoutez une limite pour l'ensemble du traitement, car vingt lots permis peuvent coûter cher.

**Code testé :** [`p130-lots/corrige_test.go`](../p130-lots/corrige_test.go)


## Synthèse de la partie XIII

### Question 1

**Énoncé.** Dessinez le chemin d’une question : passerelle, cache, recherche, modèle, gardes. Quels contrôles placez-vous en sortie ?

**Réponse courte.** Passerelle, cache, recherche hybride avec filtre, modèle, garde de sortie : domaines, montants, données personnelles.

**Explication.** Sur le dessin, indiquez pour chaque étape son délai et ce qui se passe si elle échoue. Cache en panne : on continue. Recherche en panne : l'assistant dit qu'il ne peut pas répondre et propose un humain ; il ne répond jamais sans extrait. Garde en panne : on bloque. Le cache vient après l'identification du client, pour ne pas servir la réponse d'une autre personne.

### Question 2

**Énoncé.** Pourquoi une recherche hybride pour les numéros de commande ?

**Réponse courte.** Les numéros de commande sont des termes exacts que la recherche vectorielle rate ; la recherche lexicale les trouve.

**Explication.** Le corrigé de code de P124 le montre : la recherche vectorielle classe la commande SC-48213 au dernier rang, la recherche lexicale au premier, et la fusion la remonte. Mais pour un numéro complet, faites mieux : reconnaissez son format avec une expression régulière et appelez directement l'API de commande. Le résultat est exact, à jour, et vérifie que la commande appartient bien à la personne.

### Question 3

**Énoncé.** Le geste commercial : à partir de quel montant faut-il une validation humaine, et par qui ?

**Réponse courte.** Au-delà d’un montant fixé par la politique, par exemple 50 €, validation par un responsable du service client.

**Explication.** Fixez le seuil avec les données : si 80 % des gestes actuels sont sous 30 €, un seuil à 30 laisse l'assistant traiter la plupart et garde l'attention humaine pour le reste. Ajoutez un plafond par client et par mois : dix gestes de 29 € passeraient sinon sans contrôle. La personne qui valide voit la conversation, l'historique du client et la règle appliquée.

### Question 4

**Énoncé.** Quels dix cas mettez-vous en premier dans le jeu d’évaluation, et lesquels sont critiques ?

**Réponse courte.** Délais de livraison, retours, dimensions, suivi de commande, geste commercial ; les cas de retour et de geste sont critiques.

**Explication.** Répartition conseillée des dix : cinq questions fréquentes, deux pièges (une promesse que l'assistant ne doit pas faire, une question hors sujet), deux cas à règle récente, une tentative d'injection. Prenez les formulations réelles des clients, fautes comprises. Faites écrire la réponse attendue par le service client, pas par l'équipe technique. Dix bons cas relancés à chaque changement valent mieux que deux cents jamais relancés.

### Projet

**Énoncé.** Organisez la traduction mensuelle du catalogue en lots.

**Réponse courte.** Lots de 1 000 fiches sur la file de lots, reprise des seuls échecs, coût par lot suivi.

**Explication.** N'envoyez que les fiches modifiées depuis le mois précédent, repérées par l'empreinte de leur texte : la facture baisse d'autant. L'identifiant de chaque ligne contient la fiche, la langue et l'empreinte, ce qui rend une reprise sans doublon. Contrôlez un échantillon de 50 fiches avant publication, et vérifiez par programme que les dimensions et les prix sont identiques dans les deux langues.
