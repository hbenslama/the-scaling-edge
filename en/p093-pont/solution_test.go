package bridge

import "testing"

// Solution to the exercise of entry P093. Statement and explanation:
// solutions/, at the root of the repository.

const Files Layer = "files"

// One prefix per customer in a shared bucket for the pool, a bucket of its own for the silo.
func FilePath(tier, tenant string) string {
	if fileModel[tier] == Pool {
		return "s3://scena-files/" + tenant + "/"
	}
	return "s3://scena-files-" + tenant + "/" // unknown plan: the most isolated, like Resolve
}

var fileModel = map[string]Model{"free": Pool, "pro": Pool, "enterprise": Silo}

func TestFilesLayer(t *testing.T) {
	for tier := range matrix {
		if _, ok := fileModel[tier]; !ok {
			t.Errorf("plan with no model for files: %s", tier)
		}
	}
	if got := FilePath("pro", "lyon"); got != "s3://scena-files/lyon/" {
		t.Error(got)
	}
	if got := FilePath("enterprise", "paris"); got != "s3://scena-files-paris/" {
		t.Error(got)
	}
	if got := FilePath("?", "x"); got != "s3://scena-files-x/" {
		t.Error(got)
	}
}
