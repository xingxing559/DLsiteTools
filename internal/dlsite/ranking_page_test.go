package dlsite

import (
	"testing"
	"time"

	"DLsiteTools/internal/models"
)

func TestRankingSinglePage(t *testing.T) {
	q := normalizeDlsiteQuery(models.DlsiteListQuery{Kind: "ranking", Site: "home", Page: 2})
	if q.Page != 1 {
		t.Errorf("ranking page = %d", q.Page)
	}
	for _, parsed := range []int{0, 3} {
		if n := dlsiteGuessPages("ranking", 1, 100, parsed); n != 1 {
			t.Errorf("ranking pages = %d (parsed %d)", n, parsed)
		}
	}
	old := models.DlsiteListResult{Kind: "ranking", Page: 1, Pages: 2}
	if r := stampDlsiteList(old, time.Now(), true); r.Pages != 1 || r.Page != 1 {
		t.Errorf("cached ranking = %d/%d", r.Page, r.Pages)
	}
	if n := dlsiteGuessPages("search", 1, 30, 0); n != 2 {
		t.Errorf("search pages = %d", n)
	}
}
