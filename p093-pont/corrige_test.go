package bridge

import "testing"

// Corrigé de l'exercice de la fiche P093. Énoncé et explication :
// corriges/, à la racine du dépôt.

const Files Layer = "fichiers"

// Un préfixe par client dans un seau commun pour le pool, un seau à part pour le silo.
func FilePath(tier, tenant string) string {
	if fileModel[tier] == Pool {
		return "s3://scena-files/" + tenant + "/"
	}
	return "s3://scena-files-" + tenant + "/" // offre inconnue : le plus isolé, comme Resolve
}

var fileModel = map[string]Model{"gratuit": Pool, "pro": Pool, "entreprise": Silo}

func TestFilesLayer(t *testing.T) {
	for tier := range matrix {
		if _, ok := fileModel[tier]; !ok {
			t.Errorf("offre sans modèle pour les fichiers: %s", tier)
		}
	}
	if got := FilePath("pro", "lyon"); got != "s3://scena-files/lyon/" {
		t.Error(got)
	}
	if got := FilePath("entreprise", "paris"); got != "s3://scena-files-paris/" {
		t.Error(got)
	}
	if got := FilePath("?", "x"); got != "s3://scena-files-x/" {
		t.Error(got)
	}
}
