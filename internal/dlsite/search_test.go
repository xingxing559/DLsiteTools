package dlsite

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"DLsiteTools/internal/httpx"
	"DLsiteTools/internal/models"
	"DLsiteTools/internal/settings"
)

type searchTransport func(*http.Request) (*http.Response, error)

func (f searchTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSearchFallback(t *testing.T) {
	t.Cleanup(settings.RedirectConfigDir(t.TempDir()))
	client := httpx.Client()
	original := client.Transport
	t.Cleanup(func() { client.Transport = original })
	const empty = `<div id="search_result_list" class="loading_display_open" data-toggle="found">
 <div class="work_not_found"><p class="lead">未找到与「<strong>abc</strong>」一致的作品</p></div></div>`
	for _, tc := range []struct {
		name, first, second string
		age                 time.Duration
		wantEmpty           bool
	}{
		{"explicit empty", empty, empty, 0, true},
		{"fallback empty", "unknown", empty, 0, true},
		{"unrecognized page", "unknown", "unknown", 0, false},
		{"expired cache", "unknown", "unknown", time.Hour, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := normalizeDlsiteQuery(models.DlsiteListQuery{Kind: "search", Site: "home", Term: "abc", Page: 1})
			cached := models.DlsiteListResult{Kind: q.Kind, Site: q.Site, Term: q.Term, Page: 1, Pages: 1, CachedAt: time.Now().Add(-tc.age).UTC().Format(time.RFC3339), Items: []models.DlsiteItem{{WorkNo: "RJ123456"}}}
			saveDlsiteListCache(q, cached)
			calls := 0
			client.Transport = searchTransport(func(req *http.Request) (*http.Response, error) {
				calls++
				body := tc.first
				if calls > 1 {
					body = tc.second
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
			})
			// 各用例复用同一个查询键，必须等待本次异步写入完成再填充下一份缓存。
			written := make(chan struct{}, 1)
			SetDlsiteProgress(func(stage string, current, total int, message string) {
				if stage == "cache" && current == 1 {
					written <- struct{}{}
				}
			})
			defer SetDlsiteProgress(nil)
			got, err := NewClient().GetDlsiteList(q)
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantEmpty {
				select {
				case <-written:
				case <-time.After(2 * time.Second):
					t.Fatal("cache write did not finish")
				}
				saved, _, ok := loadDlsiteListCache(q)
				if !ok || saved.Items == nil || len(saved.Items) != 0 {
					t.Fatalf("expected cached empty array, got %#v", saved.Items)
				}
				if got.FromCache || got.Items == nil || len(got.Items) > 0 || got.Pages != 1 || got.Warning != "" {
					t.Errorf("expected empty, got items=%d cache=%v warning=%q", len(got.Items), got.FromCache, got.Warning)
				}
			} else if !got.FromCache || len(got.Items) != 1 || got.Warning == "" || strings.Contains(got.Warning, "过期") != (tc.age > dlsiteListTTL) {
				t.Errorf("cache=%v expired=%v warning=%q", got.FromCache, got.CacheExpired, got.Warning)
			}
		})
	}
}
