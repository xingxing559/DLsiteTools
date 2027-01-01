package dlsite

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"DLsiteTools/internal/models"
	"DLsiteTools/internal/settings"
)

const dlsiteListTTL = 30 * time.Minute

var (
	ErrDlsiteUnavailable = errors.New("DLsite 获取失败，请检查代理或稍后重试")
	errDlsiteEmpty       = errors.New("empty")
	dlsiteListMu         sync.Mutex
	dlsiteProgMu         sync.Mutex
	dlsiteProg           DlsiteProgressFunc
)

// DlsiteProgressFunc 报告列表加载当前步骤。stage 为 html / parse / ajax / cache。
type DlsiteProgressFunc func(stage string, current, total int, message string)

func SetDlsiteProgress(fn DlsiteProgressFunc) {
	dlsiteProgMu.Lock()
	dlsiteProg = fn
	dlsiteProgMu.Unlock()
}

func noteDlsiteProgress(stage string, current, total int, message string) {
	dlsiteProgMu.Lock()
	fn := dlsiteProg
	dlsiteProgMu.Unlock()
	if fn != nil {
		fn(stage, current, total, message)
	}
}

type dlsiteListCacheFile struct {
	Version int                           `json:"version"`
	Pages   map[string]dlsiteListCacheRec `json:"pages"`
}

type dlsiteListCacheRec struct {
	At     string                  `json:"at"`
	Result models.DlsiteListResult `json:"result"`
}

func dlsiteListFile() string {
	return filepath.Join(settings.ConfigDir(), "dlsite_lists.json")
}

func dlsiteListKey(q models.DlsiteListQuery) string {
	q = normalizeDlsiteQuery(q)
	return strings.Join([]string{q.Kind, q.Site, q.Term, q.Order, fmt.Sprintf("%d", q.Page), q.Date, q.Category, q.Mode, q.Season}, "|")
}

func normalizeDlsiteQuery(q models.DlsiteListQuery) models.DlsiteListQuery {
	q.Kind = dlsiteKind(q.Kind)
	q.Site = dlsiteSite(q.Site)
	q.Page = dlsitePage(q.Page)
	q.Order = dlsiteOrder(q.Order)
	q.Term = strings.TrimSpace(q.Term)
	if q.Kind == "ranking" {
		q.Page = 1
		q.Term = dlsiteRankTerm(q.Term)
		q.Order = ""
	}
	if q.Kind == "new" {
		q.Term = ""
		q.Order = ""
		q.Date = ""
		q.Category = "game"
	}
	if q.Kind == "calendar" {
		q.Term = ""
		q.Order = ""
		q.Page = 1
		q.Date = dlsiteDate(q.Date)
		q.Category = dlsiteCategory(q.Category)
	} else if q.Kind == "announce" {
		q.Term = ""
		q.Order = ""
		q.Category = ""
		q.Mode = dlsiteAnnounceMode(q.Mode)
		if q.Mode == "release" {
			q.Date = dlsiteAnnounceMonth(q.Date)
			q.Season = dlsiteAnnounceSeason(q.Season)
			q.Page = dlsitePage(q.Page)
		} else if dlsiteAnnounceRank(q.Mode) {
			q.Page = 1
			q.Date = ""
			q.Season = ""
		} else {
			q.Page = 1
			q.Date = dlsiteAnnounceDate(q.Date)
			q.Season = ""
		}
	} else if q.Kind != "new" {
		q.Date = ""
		q.Category = ""
	}
	if q.Kind == "lookup" {
		q.Order = ""
		q.Page = 1
	}
	return q
}

func dlsiteCacheWarning(expired bool) string {
	if expired {
		return "获取失败，已显示过期缓存"
	}
	return "获取失败，已显示缓存"
}

func stampDlsiteList(r models.DlsiteListResult, at time.Time, fromCache bool) models.DlsiteListResult {
	// 旧缓存可能根据作品数推断出了不存在的排行榜下一页。
	if r.Kind == "ranking" {
		r.Page, r.Pages = 1, 1
	}
	r.FromCache = fromCache
	r.CacheExpired = time.Since(at) > dlsiteListTTL
	r.CachedAt = at.UTC().Format(time.RFC3339)
	return r
}

func (c *Client) PeekDlsiteList(q models.DlsiteListQuery) models.DlsiteListResult {
	q = normalizeDlsiteQuery(q)
	cached, at, ok := loadDlsiteListCache(q)
	if !ok {
		return models.DlsiteListResult{}
	}
	return stampDlsiteList(cached, at, true)
}

func (c *Client) GetDlsiteList(q models.DlsiteListQuery) (models.DlsiteListResult, error) {
	q = normalizeDlsiteQuery(q)
	if q.Kind == "search" && q.Term == "" {
		return models.DlsiteListResult{}, ErrDlsiteUnavailable
	}
	if q.Kind == "circle" && q.Term == "" {
		return models.DlsiteListResult{}, ErrDlsiteUnavailable
	}
	if q.Kind == "lookup" && len(dlsiteParseWorkNos(q.Term)) == 0 {
		return models.DlsiteListResult{}, ErrDlsiteUnavailable
	}
	result, err := c.fetchDlsiteList(q)
	if err != nil {
		cached, at, ok := loadDlsiteListCache(q)
		if ok {
			out := stampDlsiteList(cached, at, true)
			out.Warning = dlsiteCacheWarning(out.CacheExpired)
			return out, nil
		}
		return models.DlsiteListResult{}, ErrDlsiteUnavailable
	}
	saveDlsiteListCacheAsync(q, result)
	return result, nil
}

func (c *Client) fetchDlsiteList(q models.DlsiteListQuery) (models.DlsiteListResult, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	if q.Kind == "lookup" {
		ids := dlsiteParseWorkNos(q.Term)
		items := make([]models.DlsiteItem, 0, len(ids))
		for _, id := range ids {
			items = append(items, models.DlsiteItem{
				WorkNo: id, URL: dlsiteWorkURL(q.Site, id), Image: dlsiteCoverURL(id), Site: q.Site,
			})
		}
		noteDlsiteProgress("ajax", 0, 1, "正在补全资料…")
		items = c.enrichDlsiteAjax(q.Site, items)
		if !dlsiteHasNames(items) {
			return models.DlsiteListResult{}, errDlsiteEmpty
		}
		return models.DlsiteListResult{
			Kind: q.Kind, Site: q.Site, Term: q.Term, Page: 1, Pages: 1, Items: items, CachedAt: now,
		}, nil
	}

	noteDlsiteProgress("html", 0, 0, "正在拉取页面…")
	body, err := c.fetchDlsiteHTML(dlsiteListURL(q), q.Site)
	if err != nil {
		return models.DlsiteListResult{}, err
	}
	noteDlsiteProgress("parse", 0, 0, "正在解析作品…")
	htmlBody := string(body)
	var items []models.DlsiteItem
	if q.Kind == "calendar" {
		items = parseDlsiteCalendarItems(htmlBody, q.Site)
		if len(items) == 0 && !dlsiteLooksLikeCalendar(htmlBody) {
			return models.DlsiteListResult{}, noteParseMiss("DLsite", body, errDlsiteEmpty)
		}
	} else if q.Kind == "announce" {
		if dlsiteAnnounceRank(q.Mode) {
			items = parseDlsiteAnnounceRankHTML(htmlBody, q.Site)
		} else {
			items = parseDlsiteAnnounceItems(htmlBody, q.Site)
		}
		if len(items) == 0 && !dlsiteLooksLikeAnnounce(htmlBody) {
			return models.DlsiteListResult{}, noteParseMiss("DLsite", body, errDlsiteEmpty)
		}
	} else {
		if q.Kind == "search" && dlsiteEmptySearchRe.MatchString(htmlBody) {
			return emptySearchResult(q, now), nil
		}
		items = parseDlsiteListHTML(htmlBody, q.Site)
		if len(items) == 0 && q.Kind == "search" {
			noteDlsiteProgress("html", 0, 0, "正在拉取页面…")
			body, err = c.fetchDlsiteHTML(dlsiteSearchFallbackURL(q), q.Site)
			if err != nil {
				return models.DlsiteListResult{}, err
			}
			noteDlsiteProgress("parse", 0, 0, "正在解析作品…")
			htmlBody = string(body)
			if dlsiteEmptySearchRe.MatchString(htmlBody) {
				return emptySearchResult(q, now), nil
			}
			items = parseDlsiteListHTML(htmlBody, q.Site)
		}
		if len(items) == 0 {
			if q.Kind == "search" {
				return models.DlsiteListResult{}, errDlsiteEmpty
			}
			return models.DlsiteListResult{}, noteParseMiss("DLsite", body, errDlsiteEmpty)
		}
	}
	pages := dlsiteGuessPages(q.Kind, q.Page, len(items), dlsiteMaxPage(htmlBody))
	if q.Kind == "calendar" || (q.Kind == "announce" && q.Mode != "release") {
		pages = 1
	}
	if q.Kind == "announce" && dlsiteAnnounceRank(q.Mode) {
		for i := range items {
			if items[i].Rank == 0 {
				items[i].Rank = i + 1
			}
		}
	}
	if q.Kind == "ranking" {
		for i := range items {
			items[i].Rank = i + 1
		}
	}
	if items == nil {
		items = []models.DlsiteItem{}
	}
	if q.Kind == "announce" {
		for i := range items {
			items[i].URL = dlsiteAnnounceURL(q.Site, items[i].WorkNo)
		}
	}
	out := models.DlsiteListResult{
		Kind: q.Kind, Site: q.Site, Term: q.Term, Order: q.Order,
		Page: q.Page, Pages: pages, Items: items, CachedAt: now,
	}
	if q.Kind == "calendar" {
		out.Date = q.Date
		out.Category = q.Category
		out.Month = dlsiteMonth(q.Date)
		out.PrevDate = dlsiteShiftDate(q.Date, -1)
		out.NextDate = dlsiteShiftDate(q.Date, 1)
		out.Total = len(items)
		out.Days = parseDlsiteCalDays(htmlBody, q.Date)
		out.Pages = 1
		out.Page = 1
	}
	if q.Kind == "announce" {
		out.Mode = q.Mode
		if q.Mode == "release" {
			out.Month = firstNonEmpty(parseDlsiteAnnounceMonth(htmlBody), q.Date)
			out.Season = firstNonEmpty(parseDlsiteAnnounceSeason(htmlBody), q.Season)
			out.Seasons = parseDlsiteAnnounceSeasons(htmlBody)
			out.Total = parseDlsiteAnnounceTotal(htmlBody, len(items))
			out.Pages = pages
			out.Page = q.Page
		} else if dlsiteAnnounceRank(q.Mode) {
			out.Total = len(items)
			out.Pages = 1
			out.Page = 1
		} else {
			out.Date = firstNonEmpty(parseDlsiteAnnounceDate(htmlBody), q.Date)
			out.Total = len(items)
			out.Days = parseDlsiteAnnounceDays(htmlBody, out.Date)
			out.Pages = 1
			out.Page = 1
		}
	}
	return out, nil
}

func emptySearchResult(q models.DlsiteListQuery, now string) models.DlsiteListResult {
	return models.DlsiteListResult{
		Kind: q.Kind, Site: q.Site, Term: q.Term, Order: q.Order,
		Page: q.Page, Pages: q.Page, Items: []models.DlsiteItem{}, CachedAt: now,
	}
}

func dlsiteHasNames(items []models.DlsiteItem) bool {
	for _, it := range items {
		if strings.TrimSpace(it.Name) != "" {
			return true
		}
	}
	return false
}

func (c *Client) enrichDlsiteAjax(site string, items []models.DlsiteItem) []models.DlsiteItem {
	ids := make([]string, 0, len(items))
	index := map[string]int{}
	for i, it := range items {
		id := dlsiteNormWorkNo(it.WorkNo)
		if id == "" {
			continue
		}
		ids = append(ids, id)
		index[id] = i
	}
	rawMap := c.fetchDlsiteAjax(site, ids)
	for id, raw := range rawMap {
		i, ok := index[id]
		if !ok {
			continue
		}
		items[i] = mergeDlsiteAjax(items[i], raw)
	}
	return items
}

func (c *Client) fetchDlsiteAjax(site string, ids []string) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	if len(ids) == 0 {
		return out
	}
	const batch = 50
	total := (len(ids) + batch - 1) / batch
	step := 0
	for i := 0; i < len(ids); i += batch {
		end := i + batch
		if end > len(ids) {
			end = len(ids)
		}
		step++
		noteDlsiteProgress("ajax", step, total, fmt.Sprintf("正在补全资料 %d/%d", step, total))
		part := c.fetchDlsiteAjaxBatch(site, ids[i:end])
		for k, v := range part {
			out[k] = v
		}
	}
	return out
}

func (c *Client) fetchDlsiteAjaxBatch(site string, ids []string) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	if len(ids) == 0 {
		return out
	}
	sites := []string{dlsiteSite(site)}
	for _, alt := range dlsiteSitesFor(ids[0]) {
		if alt != sites[0] {
			sites = append(sites, alt)
		}
	}
	params := url.Values{}
	params.Set("product_id", strings.Join(ids, ","))
	for _, s := range sites {
		rawURL := fmt.Sprintf("%s/%s/product/info/ajax", dlsiteOrigin, s)
		h := dlsiteJSONHeaders(s)
		// 同一页的补全分批只走主机节流，不再套浏览间隔。
		body, status, err := c.doGETExtra(browseContext(), rawURL, params, storeBrowserUA, "application/json", true, h)
		if isCanceled(err) {
			return out
		}
		if err != nil || status < 200 || status >= 300 || len(body) == 0 {
			continue
		}
		var m map[string]json.RawMessage
		if json.Unmarshal(body, &m) != nil || len(m) == 0 {
			continue
		}
		for k, v := range m {
			out[dlsiteNormWorkNo(k)] = v
		}
		if len(out) > 0 {
			return out
		}
	}
	return out
}

func dlsiteHTMLHeaders(site string) http.Header {
	h := http.Header{}
	h.Set("Cookie", "adultchecked=1; locale=zh_CN")
	h.Set("Referer", dlsiteOrigin+"/"+dlsiteSite(site)+"/")
	return h
}

func dlsiteJSONHeaders(site string) http.Header {
	h := dlsiteHTMLHeaders(site)
	h.Set("X-Requested-With", "XMLHttpRequest")
	return h
}

func (c *Client) fetchDlsiteHTML(rawURL, site string) ([]byte, error) {
	waitBrowseKind("dlsite")
	body, status, err := c.doGETExtra(browseContext(), rawURL, nil, storeBrowserUA, "text/html", true, dlsiteHTMLHeaders(site))
	if err != nil && status == 0 {
		return nil, err
	}
	if status == 429 {
		return nil, ErrRateLimited
	}
	if status < 200 || status >= 300 {
		return nil, ErrDlsiteUnavailable
	}
	return body, nil
}

func (c *Client) fetchDlsiteJSON(rawURL, site string) ([]byte, error) {
	waitBrowseKind("dlsite")
	body, status, err := c.doGETExtra(browseContext(), rawURL, nil, storeBrowserUA, "application/json", true, dlsiteJSONHeaders(site))
	if err != nil && status == 0 {
		return nil, err
	}
	if status == 429 {
		return nil, ErrRateLimited
	}
	if status < 200 || status >= 300 {
		return nil, ErrDlsiteUnavailable
	}
	return body, nil
}

func loadDlsiteListCache(q models.DlsiteListQuery) (models.DlsiteListResult, time.Time, bool) {
	dlsiteListMu.Lock()
	defer dlsiteListMu.Unlock()
	raw, err := os.ReadFile(dlsiteListFile())
	if err != nil {
		return models.DlsiteListResult{}, time.Time{}, false
	}
	var d dlsiteListCacheFile
	if json.Unmarshal(raw, &d) != nil || len(d.Pages) == 0 {
		return models.DlsiteListResult{}, time.Time{}, false
	}
	rec, ok := d.Pages[dlsiteListKey(q)]
	if !ok {
		return models.DlsiteListResult{}, time.Time{}, false
	}
	if len(rec.Result.Items) == 0 && q.Kind != "calendar" && q.Kind != "announce" && q.Kind != "search" {
		return models.DlsiteListResult{}, time.Time{}, false
	}
	at, ok := browseAge(rec.At)
	if !ok {
		return models.DlsiteListResult{}, time.Time{}, false
	}
	return rec.Result, at, true
}

func cloneDlsiteListResult(r models.DlsiteListResult) models.DlsiteListResult {
	out := r
	if r.Items != nil {
		out.Items = append([]models.DlsiteItem{}, r.Items...)
	}
	if r.Days != nil {
		out.Days = append([]models.DlsiteCalDay(nil), r.Days...)
	}
	if r.Seasons != nil {
		out.Seasons = append([]models.DlsiteAnnounceSeason(nil), r.Seasons...)
	}
	return out
}

func saveDlsiteListCacheAsync(q models.DlsiteListQuery, result models.DlsiteListResult) {
	noteDlsiteProgress("cache", 0, 1, "正在写入缓存…")
	qCopy := q
	resCopy := cloneDlsiteListResult(result)
	go func() {
		saveDlsiteListCache(qCopy, resCopy)
		noteDlsiteProgress("cache", 1, 1, "")
	}()
}

func saveDlsiteListCache(q models.DlsiteListQuery, result models.DlsiteListResult) {
	dlsiteListMu.Lock()
	defer dlsiteListMu.Unlock()
	if os.MkdirAll(settings.ConfigDir(), 0o755) != nil {
		return
	}
	d := dlsiteListCacheFile{Version: 1, Pages: map[string]dlsiteListCacheRec{}}
	if raw, err := os.ReadFile(dlsiteListFile()); err == nil {
		_ = json.Unmarshal(raw, &d)
	}
	if d.Pages == nil {
		d.Pages = map[string]dlsiteListCacheRec{}
	}
	d.Pages[dlsiteListKey(q)] = dlsiteListCacheRec{At: result.CachedAt, Result: result}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(dlsiteListFile(), raw, 0o600)
}
