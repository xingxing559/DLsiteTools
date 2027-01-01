package dlsite

import (
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"DLsiteTools/internal/models"
)

const (
	dlsiteOrigin = "https://www.dlsite.com"
	dlsiteImgCDN = "https://img.dlsite.jp"
)

var (
	dlsiteEmptySearchRe      = regexp.MustCompile(`(?i)<div\b[^>]*\bid=["']search_result_list["'][^>]*>\s*<div\b[^>]*\bclass=["']work_not_found["']`)
	dlsiteWorkNoRe           = regexp.MustCompile(`(?i)\b((?:RJ|RE|VJ|VE|BJ)\d{6,})\b`)
	dlsiteProductIDRe        = regexp.MustCompile(`(?i)(?:product_id/|product_id=|data-list_item_product_id="|data-product[_-]?id="|workno=)((?:RJ|RE|VJ|VE|BJ)\d{6,})`)
	dlsiteWorkLinkRe         = regexp.MustCompile(`(?i)product_id/((?:RJ|RE|VJ|VE|BJ)\d{6,})\.html`)
	dlsiteMakerIDRe          = regexp.MustCompile(`(?i)maker_id/([A-Z]{2}\d+)\.html`)
	dlsiteMakerNameRe        = regexp.MustCompile(`(?is)maker_id/[A-Z]{2}\d+\.html[^>]*>([^<]+)`)
	dlsiteWorkNameRe         = regexp.MustCompile(`(?is)(?:class="work_name"[^>]*>[\s\S]{0,400}?|alt=")([^"<]{1,200})`)
	dlsiteTitleAttrRe        = regexp.MustCompile(`(?i)\btitle="([^"]+)"`)
	dlsiteAltRe              = regexp.MustCompile(`(?i)\balt="([^"]+)"`)
	dlsitePageRe             = regexp.MustCompile(`(?i)(?:/page/|page_no=)(\d+)`)
	dlsiteTagRe              = regexp.MustCompile(`(?s)<[^>]+>`)
	dlsiteGA4IDRe            = regexp.MustCompile(`(?i)data-product_id="((?:RJ|RE|VJ|VE|BJ)\d{6,})"`)
	dlsiteGA4NameRe          = regexp.MustCompile(`(?i)data-work_name="([^"]*)"`)
	dlsiteGA4MakerRe         = regexp.MustCompile(`(?i)data-maker_id="([^"]*)"`)
	dlsiteGA4TypeRe          = regexp.MustCompile(`(?i)data-work_type="([^"]*)"`)
	dlsiteGA4PriceRe         = regexp.MustCompile(`(?i)data-price="(\d+)"`)
	dlsiteGA4OrigRe          = regexp.MustCompile(`(?i)data-official_price="(\d+)"`)
	dlsiteAgeAttrRe          = regexp.MustCompile(`(?i)data-age-category="(\d+)"`)
	dlsiteCalDayRe           = regexp.MustCompile(`(?is)<p class="([^"]*)">\s*(?:<a href="[^"]*date/([0-9]{4}-[0-9]{2}-[0-9]{2})[^"]*"[^>]*>)?\s*<span class="day">(\d+)</span>`)
	dlsiteCalMonthRe         = regexp.MustCompile(`class="mini_calendar"`)
	dlsiteAnnounceDayRe      = regexp.MustCompile(`(?i)announce/list/day/=/year/(\d+)/mon/(\d+)/day/(\d+)`)
	dlsiteAnnounceHeadRe     = regexp.MustCompile(`(?i)(?:work_update|予告開始作品|预告开始作品)[^0-9]{0,40}(\d{4})年(\d{1,2})月(\d{1,2})日`)
	dlsiteAnnounceMonthRe    = regexp.MustCompile(`(?i)work_update[^0-9]{0,20}(\d{4})年(\d{1,2})月`)
	dlsiteAnnounceSeasonRe   = regexp.MustCompile(`(?i)announce/list/=/year/\d+/mon/\d+/season/(\d+)[^>]*>\s*([^<(]+?)(?:&nbsp;|\s)*\((\d+)`)
	dlsiteAnnounceOnSeasonRe = regexp.MustCompile(`(?i)ana_tab on[\s\S]{0,200}season/(\d+)`)
	dlsiteAnnounceTotalRe    = regexp.MustCompile(`(?i)work_update[\s\S]{0,80}\((\d+)`)
	dlsiteAnnounceSelectRe   = regexp.MustCompile(`(?i)class="select"[^>]*>\s*(\d{1,2})月(\d{1,2})日`)
	dlsiteExpectedDateRe     = regexp.MustCompile(`(?is)class="expected_date"[^>]*>\s*([^<]+)`)
	dlsiteWorkPriceRe        = regexp.MustCompile(`(?is)class="work_price"[^>]*>\s*([\d,]+)`)
	dlsiteImgSrcRe           = regexp.MustCompile(`(?i)<img[^>]+(?:src|data-src)="([^"]+_img_main[^"]*)"`)
	dlsiteCurrencyPriceRe    = regexp.MustCompile(`data-currency_price='(\{[^']+\})'`)
	dlsiteRMBPriceRe         = regexp.MustCompile(`(?i)([\d]+(?:\.\d+)?)\s*(?:<i[^>]*>)?\s*(?:&nbsp;|\s)*RMB`)
	dlsiteOffRe              = regexp.MustCompile(`(?i)(\d+)\s*%OFF`)
	dlsiteStarRe             = regexp.MustCompile(`star_rating\s+star_(\d+)`)
	dlsiteDLCountRe          = regexp.MustCompile(`_dl_count_[A-Z0-9]+">([^<]+)`)
)

func dlsiteSite(site string) string {
	switch strings.ToLower(strings.TrimSpace(site)) {
	case "home", "books", "soft", "pro", "girls", "appx":
		return strings.ToLower(strings.TrimSpace(site))
	default:
		return "maniax"
	}
}

func dlsiteKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "ranking":
		return "ranking"
	case "search":
		return "search"
	case "circle":
		return "circle"
	case "lookup":
		return "lookup"
	case "calendar":
		return "calendar"
	case "announce":
		return "announce"
	default:
		return "new"
	}
}

func dlsiteOrder(order string) string {
	switch strings.ToLower(strings.TrimSpace(order)) {
	case "dl_d", "rate", "price":
		return strings.ToLower(strings.TrimSpace(order))
	default:
		return "release"
	}
}

func dlsiteRankTerm(term string) string {
	switch strings.ToLower(strings.TrimSpace(term)) {
	case "day", "month", "total", "year":
		return strings.ToLower(strings.TrimSpace(term))
	default:
		return "week"
	}
}

func dlsitePage(n int) int {
	if n < 1 {
		return 1
	}
	return n
}

func dlsiteDate(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 10 {
		if t, err := time.Parse("2006-01-02", s[:10]); err == nil {
			return t.Format("2006-01-02")
		}
	}
	return time.Now().Format("2006-01-02")
}

func dlsiteMonth(date string) string {
	date = dlsiteDate(date)
	if len(date) >= 7 {
		return date[:7]
	}
	return time.Now().Format("2006-01")
}

func dlsiteShiftDate(date string, days int) string {
	t, err := time.Parse("2006-01-02", dlsiteDate(date))
	if err != nil {
		return dlsiteDate("")
	}
	return t.AddDate(0, 0, days).Format("2006-01-02")
}

func dlsiteCategory(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "game", "comic", "illust", "voice", "etc":
		return strings.ToLower(strings.TrimSpace(s))
	default:
		return ""
	}
}

func dlsiteNormWorkNo(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	m := dlsiteWorkNoRe.FindStringSubmatch(s)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

func dlsiteParseWorkNos(s string) []string {
	seen := map[string]bool{}
	out := make([]string, 0)
	for _, part := range strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\n' || r == '\t' || r == ';' || r == '、'
	}) {
		id := dlsiteNormWorkNo(part)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func dlsitePrefix(workno string) string {
	workno = dlsiteNormWorkNo(workno)
	if len(workno) < 2 {
		return ""
	}
	return workno[:2]
}

func dlsiteSitesFor(workno string) []string {
	switch dlsitePrefix(workno) {
	case "VJ", "VE":
		return []string{"pro"}
	case "BJ":
		return []string{"books"}
	default:
		return []string{"maniax", "home"}
	}
}

func dlsiteImageDir(workno string) string {
	switch dlsitePrefix(workno) {
	case "BJ":
		return "books"
	case "VJ", "VE":
		return "professional"
	default:
		return "doujin"
	}
}

func dlsiteBucket(workno string) string {
	workno = dlsiteNormWorkNo(workno)
	if len(workno) < 8 {
		return workno
	}
	prefix, digits := workno[:2], workno[2:]
	n, err := strconv.Atoi(digits)
	if err != nil || n <= 0 {
		return workno
	}
	bucket := ((n-1)/1000 + 1) * 1000
	return prefix + fmt.Sprintf("%0*d", len(digits), bucket)
}

func dlsiteCoverURL(workno string) string {
	workno = dlsiteNormWorkNo(workno)
	if workno == "" {
		return ""
	}
	return fmt.Sprintf("%s/resize/images2/work/%s/%s/%s_img_main_240x240.jpg", dlsiteImgCDN, dlsiteImageDir(workno), dlsiteBucket(workno), workno)
}

func dlsiteWorkURL(site, workno string) string {
	site, workno = dlsiteSite(site), dlsiteNormWorkNo(workno)
	if workno == "" {
		return ""
	}
	return fmt.Sprintf("%s/%s/work/=/product_id/%s.html", dlsiteOrigin, site, workno)
}

func dlsiteAnnounceURL(site, workno string) string {
	site, workno = dlsiteSite(site), dlsiteNormWorkNo(workno)
	if workno == "" {
		return ""
	}
	return fmt.Sprintf("%s/%s/announce/=/product_id/%s.html", dlsiteOrigin, site, workno)
}

func dlsiteAnnounceDate(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 10 {
		if t, err := time.Parse("2006-01-02", s[:10]); err == nil {
			return t.Format("2006-01-02")
		}
	}
	return ""
}

func dlsiteAbsURL(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "//") {
		return "https:" + s
	}
	if strings.HasPrefix(s, "/") {
		return dlsiteImgCDN + s
	}
	return s
}

func dlsiteListURL(q models.DlsiteListQuery) string {
	site := dlsiteSite(q.Site)
	page := dlsitePage(q.Page)
	switch dlsiteKind(q.Kind) {
	case "ranking":
		return fmt.Sprintf("%s/%s/ranking/%s", dlsiteOrigin, site, dlsiteRankTerm(q.Term))
	case "search":
		kw := url.PathEscape(strings.TrimSpace(q.Term))
		return fmt.Sprintf("%s/%s/fsr/=/keyword/%s/order/%s/page/%d", dlsiteOrigin, site, kw, dlsiteOrder(q.Order), page)
	case "circle":
		id := strings.ToUpper(strings.TrimSpace(q.Term))
		if page <= 1 {
			return fmt.Sprintf("%s/%s/circle/profile/=/maker_id/%s.html", dlsiteOrigin, site, id)
		}
		return fmt.Sprintf("%s/%s/circle/profile/=/maker_id/%s/page/%d", dlsiteOrigin, site, id, page)
	case "calendar":
		return dlsiteCalendarURL(q)
	case "announce":
		return dlsiteAnnounceListURL(q)
	default:
		u := fmt.Sprintf("%s/%s/new/=/work_type_category/game", dlsiteOrigin, site)
		if page > 1 {
			u += fmt.Sprintf("/page/%d", page)
		}
		return u
	}
}

func dlsiteAnnounceMode(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "release", "rank7", "rank30", "rankall":
		return strings.ToLower(strings.TrimSpace(s))
	default:
		return "day"
	}
}

func dlsiteAnnounceRank(mode string) bool {
	switch dlsiteAnnounceMode(mode) {
	case "rank7", "rank30", "rankall":
		return true
	default:
		return false
	}
}

func dlsiteAnnounceSeason(s string) string {
	switch strings.TrimSpace(s) {
	case "11", "21":
		return strings.TrimSpace(s)
	default:
		return "01"
	}
}

func dlsiteAnnounceMonth(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 7 {
		if t, err := time.Parse("2006-01", s[:7]); err == nil {
			return t.Format("2006-01")
		}
	}
	return ""
}

func dlsiteAnnounceListURL(q models.DlsiteListQuery) string {
	site := dlsiteSite(q.Site)
	if dlsiteAnnounceRank(q.Mode) {
		term := "week"
		switch dlsiteAnnounceMode(q.Mode) {
		case "rank30":
			term = "month"
		case "rankall":
			term = "total"
		}
		return fmt.Sprintf("%s/%s/ranking/announce/%s", dlsiteOrigin, site, term)
	}
	if dlsiteAnnounceMode(q.Mode) == "release" {
		month := dlsiteAnnounceMonth(q.Date)
		season := dlsiteAnnounceSeason(q.Season)
		page := dlsitePage(q.Page)
		if month == "" {
			if page <= 1 {
				return fmt.Sprintf("%s/%s/announce/list", dlsiteOrigin, site)
			}
			return fmt.Sprintf("%s/%s/announce/list/=/page/%d", dlsiteOrigin, site, page)
		}
		t, _ := time.Parse("2006-01", month)
		u := fmt.Sprintf("%s/%s/announce/list/=/year/%d/mon/%02d/season/%s", dlsiteOrigin, site, t.Year(), int(t.Month()), season)
		if page > 1 {
			u += fmt.Sprintf("/page/%d", page)
		}
		return u
	}
	date := dlsiteAnnounceDate(q.Date)
	if date == "" {
		return fmt.Sprintf("%s/%s/announce/list/day", dlsiteOrigin, site)
	}
	t, _ := time.Parse("2006-01-02", date)
	return fmt.Sprintf("%s/%s/announce/list/day/=/year/%d/mon/%02d/day/%02d", dlsiteOrigin, site, t.Year(), int(t.Month()), t.Day())
}

func dlsiteLooksLikeAnnounce(body string) bool {
	return strings.Contains(body, "announce/list") ||
		strings.Contains(body, "ranking/announce") ||
		strings.Contains(body, "予告開始") ||
		strings.Contains(body, "预告开始") ||
		strings.Contains(body, "発売予定") ||
		strings.Contains(body, "予告ランキング") ||
		strings.Contains(body, "ana_work_wrapper")
}

func dlsiteCalendarURL(q models.DlsiteListQuery) string {
	site := dlsiteSite(q.Site)
	date := dlsiteDate(q.Date)
	month := dlsiteMonth(date)
	u := fmt.Sprintf("%s/%s/new/=/date/%s/cdate/%s", dlsiteOrigin, site, date, month)
	if cat := dlsiteCategory(q.Category); cat != "" {
		u += "/work_type_category/" + cat
	}
	return u + "/show_layout/2"
}

func dlsiteLooksLikeCalendar(body string) bool {
	return strings.Contains(body, "mini_calendar") ||
		strings.Contains(body, "n_worklist") ||
		strings.Contains(body, "発売カレンダー") ||
		strings.Contains(body, "发售日历")
}

func dlsiteSearchFallbackURL(q models.DlsiteListQuery) string {
	kw := url.PathEscape(strings.TrimSpace(q.Term))
	return fmt.Sprintf("%s/%s/fsr/=/language/jp/keyword/%s/order/%s/per_page/30/page/%d",
		dlsiteOrigin, dlsiteSite(q.Site), kw, dlsiteOrder(q.Order), dlsitePage(q.Page))
}

func dlsiteMaxPage(body string) int {
	max := 1
	for _, m := range dlsitePageRe.FindAllStringSubmatch(body, -1) {
		n, _ := strconv.Atoi(m[1])
		if n > max {
			max = n
		}
	}
	return max
}

func parseDlsiteListHTML(body, site string) []models.DlsiteItem {
	if items := parseDlsiteWorklistItems(body, site); len(items) > 0 {
		return items
	}
	if items := parseDlsiteChunkItems(body, site, "search_result_img_box_inner"); len(items) > 0 {
		return items
	}
	if items := parseDlsiteChunkItems(body, site, "work_1col_thumb"); len(items) > 0 {
		return items
	}
	ids := parseDlsiteWorkIDs(body)
	out := make([]models.DlsiteItem, 0, len(ids))
	seen := map[string]bool{}
	for i, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		item := dlsiteFillHTMLMeta(dlsiteHTMLMeta(body, id, site), dlsiteWindow(body, id))
		item.Rank = i + 1
		out = append(out, item)
	}
	return out
}

func parseDlsiteChunkItems(body, site, marker string) []models.DlsiteItem {
	parts := strings.Split(body, marker)
	if len(parts) < 2 {
		return nil
	}
	out := make([]models.DlsiteItem, 0, len(parts)-1)
	seen := map[string]bool{}
	for _, part := range parts[1:] {
		item := dlsiteWorklistMeta(part, site)
		if item.WorkNo == "" || seen[item.WorkNo] {
			continue
		}
		seen[item.WorkNo] = true
		item.Rank = len(out) + 1
		out = append(out, item)
	}
	return out
}

func parseDlsiteCalendarItems(body, site string) []models.DlsiteItem {
	return parseDlsiteWorklistItems(body, site)
}

func parseDlsiteAnnounceRankHTML(body, site string) []models.DlsiteItem {
	parts := strings.Split(body, `class="work_1col_thumb"`)
	if len(parts) < 2 {
		return nil
	}
	out := make([]models.DlsiteItem, 0, len(parts)-1)
	seen := map[string]bool{}
	for _, part := range parts[1:] {
		id := dlsiteNormWorkNo(hikariFirst(dlsiteWorkLinkRe, part))
		if id == "" {
			id = dlsiteNormWorkNo(hikariFirst(dlsiteProductIDRe, part))
		}
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		item := dlsiteHTMLMeta(part, id, site)
		item.Rank = len(out) + 1
		item.URL = dlsiteAnnounceURL(site, id)
		if rel := dlsitePlain(hikariFirst(dlsiteExpectedDateRe, part)); rel != "" {
			item.Release = rel
		}
		item = dlsiteFillHTMLMeta(item, part)
		if strings.Contains(part, "未定") && item.Price == "" {
			item.Price = "未定"
		} else if price, _ := strconv.Atoi(strings.ReplaceAll(hikariFirst(dlsiteWorkPriceRe, part), ",", "")); price > 0 && item.Price == "" {
			item.Price = dlsiteFormatJPY(price)
		}
		if img := dlsiteAbsURL(hikariFirst(dlsiteImgSrcRe, part)); strings.HasPrefix(img, "http") {
			item.Image = img
		}
		out = append(out, item)
	}
	return out
}

func parseDlsiteAnnounceItems(body, site string) []models.DlsiteItem {
	items := parseDlsiteWorklistItems(body, site)
	parts := strings.Split(body, `class="n_worklist_item"`)
	byID := map[string]string{}
	for _, part := range parts[1:] {
		id := dlsiteNormWorkNo(hikariFirst(dlsiteProductIDRe, part))
		if id == "" {
			id = dlsiteNormWorkNo(hikariFirst(dlsiteWorkLinkRe, part))
		}
		if id != "" {
			byID[id] = part
		}
	}
	for i, item := range items {
		item.URL = dlsiteAnnounceURL(site, item.WorkNo)
		if chunk := byID[item.WorkNo]; chunk != "" {
			item = dlsiteFillHTMLMeta(item, chunk)
			if rel := dlsitePlain(hikariFirst(dlsiteExpectedDateRe, chunk)); rel != "" {
				item.Release = rel
			}
			if strings.Contains(chunk, "未定") && item.Price == "" {
				item.Price = "未定"
			} else if price, _ := strconv.Atoi(strings.ReplaceAll(hikariFirst(dlsiteWorkPriceRe, chunk), ",", "")); price > 0 && item.Price == "" {
				item.Price = dlsiteFormatJPY(price)
			}
			if img := dlsiteAbsURL(hikariFirst(dlsiteImgSrcRe, chunk)); strings.HasPrefix(img, "http") {
				item.Image = img
			}
		}
		items[i] = item
	}
	return items
}

func parseDlsiteAnnounceDate(body string) string {
	if m := dlsiteAnnounceHeadRe.FindStringSubmatch(body); len(m) == 4 {
		return fmt.Sprintf("%s-%02s-%02s", m[1], pad2(m[2]), pad2(m[3]))
	}
	return ""
}

func parseDlsiteAnnounceDays(body, date string) []models.DlsiteCalDay {
	seen := map[string]bool{}
	out := make([]models.DlsiteCalDay, 0)
	add := func(iso string) {
		iso = dlsiteAnnounceDate(iso)
		if iso == "" || seen[iso] {
			return
		}
		seen[iso] = true
		t, err := time.Parse("2006-01-02", iso)
		if err != nil {
			return
		}
		out = append(out, models.DlsiteCalDay{Date: iso, Day: t.Day(), HasItems: true})
	}
	add(date)
	add(parseDlsiteAnnounceDate(body))
	for _, m := range dlsiteAnnounceDayRe.FindAllStringSubmatch(body, -1) {
		add(fmt.Sprintf("%s-%02s-%02s", m[1], pad2(m[2]), pad2(m[3])))
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].Date > out[i].Date {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

func parseDlsiteAnnounceMonth(body string) string {
	if m := dlsiteAnnounceMonthRe.FindStringSubmatch(body); len(m) == 3 {
		return fmt.Sprintf("%s-%02s", m[1], pad2(m[2]))
	}
	return ""
}

func parseDlsiteAnnounceSeason(body string) string {
	if m := dlsiteAnnounceOnSeasonRe.FindStringSubmatch(body); len(m) == 2 {
		return dlsiteAnnounceSeason(m[1])
	}
	return ""
}

func parseDlsiteAnnounceSeasons(body string) []models.DlsiteAnnounceSeason {
	labels := map[string]string{"01": "上旬", "11": "中旬", "21": "下旬"}
	seen := map[string]bool{}
	out := make([]models.DlsiteAnnounceSeason, 0, 3)
	for _, m := range dlsiteAnnounceSeasonRe.FindAllStringSubmatch(body, -1) {
		id := dlsiteAnnounceSeason(m[1])
		if seen[id] {
			continue
		}
		seen[id] = true
		count, _ := strconv.Atoi(m[3])
		label := strings.TrimSpace(html.UnescapeString(m[2]))
		if label == "" {
			label = labels[id]
		}
		out = append(out, models.DlsiteAnnounceSeason{ID: id, Label: label, Count: count})
	}
	if len(out) == 0 {
		for _, id := range []string{"01", "11", "21"} {
			out = append(out, models.DlsiteAnnounceSeason{ID: id, Label: labels[id]})
		}
	}
	return out
}

func parseDlsiteAnnounceTotal(body string, fallback int) int {
	if m := dlsiteAnnounceTotalRe.FindStringSubmatch(body); len(m) == 2 {
		if n, _ := strconv.Atoi(m[1]); n > 0 {
			return n
		}
	}
	return fallback
}

func pad2(s string) string {
	if len(s) == 1 {
		return "0" + s
	}
	return s
}

func parseDlsiteWorklistItems(body, site string) []models.DlsiteItem {
	parts := strings.Split(body, `class="n_worklist_item"`)
	if len(parts) < 2 {
		return nil
	}
	out := make([]models.DlsiteItem, 0, len(parts)-1)
	seen := map[string]bool{}
	for _, part := range parts[1:] {
		item := dlsiteWorklistMeta(part, site)
		if item.WorkNo == "" || seen[item.WorkNo] {
			continue
		}
		seen[item.WorkNo] = true
		out = append(out, item)
	}
	return out
}

func dlsiteWorklistMeta(chunk, site string) models.DlsiteItem {
	id := dlsiteNormWorkNo(hikariFirst(dlsiteGA4IDRe, chunk))
	if id == "" {
		id = dlsiteNormWorkNo(hikariFirst(dlsiteProductIDRe, chunk))
	}
	if id == "" {
		id = dlsiteNormWorkNo(hikariFirst(dlsiteWorkLinkRe, chunk))
	}
	item := dlsiteHTMLMeta(chunk, id, site)
	item.Rank = 0
	item.Name = firstNonEmpty(html.UnescapeString(strings.TrimSpace(hikariFirst(dlsiteGA4NameRe, chunk))), item.Name)
	item.MakerID = firstNonEmpty(strings.ToUpper(strings.TrimSpace(hikariFirst(dlsiteGA4MakerRe, chunk))), item.MakerID)
	item.WorkType = firstNonEmpty(strings.TrimSpace(hikariFirst(dlsiteGA4TypeRe, chunk)), item.WorkType)
	price, _ := strconv.Atoi(hikariFirst(dlsiteGA4PriceRe, chunk))
	official, _ := strconv.Atoi(hikariFirst(dlsiteGA4OrigRe, chunk))
	if price > 0 {
		item.Price = dlsiteFormatJPY(price)
	}
	if official > price && price > 0 {
		item.Original = dlsiteFormatJPY(official)
		item.OnSale = true
		item.Discount = fmt.Sprintf("-%d%%", (official-price)*100/official)
	}
	if age, _ := strconv.Atoi(hikariFirst(dlsiteAgeAttrRe, chunk)); age > 0 {
		item.Age = dlsiteAgeLabel(age)
	}
	return dlsiteFillHTMLMeta(item, chunk)
}

func dlsiteFillHTMLMeta(item models.DlsiteItem, chunk string) models.DlsiteItem {
	if item.Maker == "" {
		item.Maker = dlsitePlain(hikariFirst(dlsiteMakerNameRe, chunk))
	}
	if item.MakerID == "" {
		item.MakerID = strings.ToUpper(strings.TrimSpace(hikariFirst(dlsiteMakerIDRe, chunk)))
	}
	cnys := dlsiteHTMLCNYPrices(chunk)
	if len(cnys) > 0 {
		item.Price = dlsiteFormatCNY(cnys[0])
		if len(cnys) > 1 && cnys[1] > cnys[0] {
			item.Original = dlsiteFormatCNY(cnys[1])
			item.OnSale = true
		}
	} else if item.Price == "" {
		price, _ := strconv.Atoi(hikariFirst(dlsiteGA4PriceRe, chunk))
		official, _ := strconv.Atoi(hikariFirst(dlsiteGA4OrigRe, chunk))
		if price <= 0 {
			price, _ = strconv.Atoi(strings.ReplaceAll(hikariFirst(dlsiteWorkPriceRe, chunk), ",", ""))
		}
		if price > 0 {
			item.Price = dlsiteFormatJPY(price)
		}
		if official > price && price > 0 {
			item.Original = dlsiteFormatJPY(official)
			item.OnSale = true
		}
	}
	if off := hikariFirst(dlsiteOffRe, chunk); off != "" {
		item.Discount = "-" + off + "%"
		item.OnSale = true
	} else if len(cnys) > 1 && cnys[1] > cnys[0] && cnys[0] > 0 {
		item.Discount = fmt.Sprintf("-%d%%", int((cnys[1]-cnys[0])*100/cnys[1]+0.5))
		item.OnSale = true
	}
	if star, _ := strconv.Atoi(hikariFirst(dlsiteStarRe, chunk)); star > 0 {
		item.Rating = dlsiteRatingText(float64(star) / 10)
	}
	if dl := strings.TrimSpace(hikariFirst(dlsiteDLCountRe, chunk)); dl != "" {
		item.DLCount = dl
	}
	return item
}

func dlsiteHTMLCNYPrices(chunk string) []float64 {
	out := make([]float64, 0, 2)
	for _, m := range dlsiteCurrencyPriceRe.FindAllStringSubmatch(chunk, -1) {
		if v := dlsiteCurrencyCNY(m[1]); v > 0 {
			out = append(out, v)
		}
	}
	if len(out) > 0 {
		return out
	}
	for _, m := range dlsiteRMBPriceRe.FindAllStringSubmatch(chunk, -1) {
		v, _ := strconv.ParseFloat(m[1], 64)
		if v > 0 {
			out = append(out, v)
		}
	}
	return out
}

func dlsiteCurrencyCNY(raw string) float64 {
	var m map[string]float64
	if json.Unmarshal([]byte(html.UnescapeString(raw)), &m) != nil {
		return 0
	}
	return m["CNY"]
}

func dlsiteAjaxCNY(currencyRaw, localeRaw json.RawMessage) float64 {
	if v := dlsiteJSONMapFloat(currencyRaw, "CNY"); v > 0 {
		return v
	}
	return dlsiteJSONMapFloat(localeRaw, "zh_CN")
}

func dlsiteJSONMapFloat(raw json.RawMessage, key string) float64 {
	if len(raw) == 0 {
		return 0
	}
	var m map[string]float64
	if json.Unmarshal(raw, &m) != nil {
		return 0
	}
	return m[key]
}

func dlsiteFormatCNY(v float64) string {
	if v <= 0 {
		return ""
	}
	return fmt.Sprintf("%.2f RMB", v)
}

func parseDlsiteCalDays(body, date string) []models.DlsiteCalDay {
	month := dlsiteMonth(date)
	exist := map[int]bool{}
	box := body
	if i := dlsiteCalMonthRe.FindStringIndex(body); i != nil {
		box = body[i[0]:]
	}
	for _, m := range dlsiteCalDayRe.FindAllStringSubmatch(box, -1) {
		day, _ := strconv.Atoi(m[3])
		if day < 1 {
			continue
		}
		if strings.Contains(m[1], "exist") || m[2] != "" {
			exist[day] = true
		}
	}
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return nil
	}
	last := t.AddDate(0, 1, -1).Day()
	out := make([]models.DlsiteCalDay, 0, last)
	for day := 1; day <= last; day++ {
		out = append(out, models.DlsiteCalDay{
			Date:     fmt.Sprintf("%s-%02d", month, day),
			Day:      day,
			HasItems: exist[day],
		})
	}
	return out
}

func parseDlsiteWorkIDs(body string) []string {
	matches := dlsiteProductIDRe.FindAllStringSubmatch(body, -1)
	if len(matches) == 0 {
		matches = dlsiteWorkLinkRe.FindAllStringSubmatch(body, -1)
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		id := dlsiteNormWorkNo(m[1])
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func dlsiteHTMLMeta(body, workno, site string) models.DlsiteItem {
	item := models.DlsiteItem{
		WorkNo: workno,
		URL:    dlsiteWorkURL(site, workno),
		Image:  dlsiteCoverURL(workno),
		Site:   site,
	}
	chunk := dlsiteWindow(body, workno)
	item.Name = firstNonEmpty(
		dlsitePlain(hikariFirst(dlsiteAltRe, chunk)),
		dlsitePlain(hikariFirst(dlsiteTitleAttrRe, chunk)),
		dlsitePlain(hikariFirst(dlsiteWorkNameRe, chunk)),
	)
	item.MakerID = strings.ToUpper(strings.TrimSpace(hikariFirst(dlsiteMakerIDRe, chunk)))
	item.Maker = dlsitePlain(hikariFirst(dlsiteMakerNameRe, chunk))
	return item
}

func dlsiteWindow(body, workno string) string {
	up := strings.ToUpper(body)
	idx := strings.Index(up, workno)
	if idx < 0 {
		return body
	}
	start := idx - 400
	if start < 0 {
		start = 0
	}
	end := idx + 2200
	if end > len(body) {
		end = len(body)
	}
	return body[start:end]
}

func dlsitePlain(s string) string {
	s = html.UnescapeString(dlsiteTagRe.ReplaceAllString(s, " "))
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimSpace(s)
}

func dlsiteFormatJPY(n int) string {
	if n <= 0 {
		return ""
	}
	s := strconv.Itoa(n)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return "¥" + b.String()
}

func dlsiteJSONText(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var n json.Number
	if json.Unmarshal(raw, &n) == nil {
		return strings.TrimSpace(n.String())
	}
	return strings.Trim(string(raw), `"' `)
}

func dlsiteJSONInt(raw json.RawMessage) int {
	s := strings.ReplaceAll(dlsiteJSONText(raw), ",", "")
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

func dlsiteJSONFloat(raw json.RawMessage) float64 {
	s := strings.ReplaceAll(dlsiteJSONText(raw), ",", "")
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

func dlsiteJSONBool(raw json.RawMessage) bool {
	s := strings.ToLower(dlsiteJSONText(raw))
	return s == "1" || s == "true" || s == "yes"
}

func dlsiteAgeLabel(n int) string {
	switch n {
	case 1:
		return "全年龄"
	case 2:
		return "R15"
	case 3:
		return "18禁"
	default:
		return ""
	}
}

func dlsiteRatingText(v float64) string {
	if v <= 0 {
		return ""
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
}

func mergeDlsiteAjax(item models.DlsiteItem, raw json.RawMessage) models.DlsiteItem {
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil {
		return item
	}
	get := func(keys ...string) json.RawMessage {
		for _, k := range keys {
			if v, ok := m[k]; ok {
				return v
			}
		}
		return nil
	}
	item.Name = firstNonEmpty(dlsiteJSONText(get("work_name")), item.Name)
	item.Maker = firstNonEmpty(dlsiteJSONText(get("maker_name")), item.Maker)
	item.MakerID = firstNonEmpty(strings.ToUpper(dlsiteJSONText(get("maker_id"))), item.MakerID)
	item.WorkType = firstNonEmpty(dlsiteJSONText(get("work_type_string")), dlsiteJSONText(get("work_type")), item.WorkType)
	regist := strings.TrimSpace(strings.Replace(dlsiteJSONText(get("regist_date")), " 00:00:00", "", 1))
	sales := strings.TrimSpace(strings.Replace(dlsiteJSONText(get("sales_date")), " 00:00:00", "", 1))
	if dlsiteJSONBool(get("is_ana")) {
		item.Release = firstNonEmpty(item.Release, sales, regist)
	} else {
		item.Release = firstNonEmpty(regist, item.Release)
	}
	if img := dlsiteAbsURL(dlsiteJSONText(get("work_image"))); img != "" {
		item.Image = img
	}
	if item.Image == "" {
		item.Image = dlsiteCoverURL(item.WorkNo)
	}
	price := dlsiteJSONInt(get("price"))
	official := dlsiteJSONInt(get("official_price"))
	cny := dlsiteAjaxCNY(get("currency_price"), get("locale_price"))
	origCNY := dlsiteAjaxCNY(get("currency_official_price"), get("locale_official_price"))
	if cny > 0 {
		item.Price = dlsiteFormatCNY(cny)
		if origCNY > cny {
			item.Original = dlsiteFormatCNY(origCNY)
		}
	} else {
		item.Price = dlsiteFormatJPY(price)
		if official > price && price > 0 {
			item.Original = dlsiteFormatJPY(official)
		}
	}
	disc := dlsiteJSONInt(get("discount_rate"))
	if disc > 0 {
		item.Discount = fmt.Sprintf("-%d%%", disc)
	}
	item.OnSale = dlsiteJSONBool(get("is_sale")) || dlsiteJSONBool(get("on_sale")) || disc > 0
	if rate := dlsiteJSONFloat(get("rate_average_2dp", "rate_average")); rate > 0 {
		item.Rating = dlsiteRatingText(rate)
	}
	if dl := dlsiteJSONText(get("dl_count")); dl != "" && dl != "0" {
		item.DLCount = dl
	}
	if age := dlsiteJSONInt(get("age_category")); age > 0 {
		item.Age = dlsiteAgeLabel(age)
	}
	if sid := dlsiteJSONText(get("site_id")); sid != "" {
		item.Site = dlsiteSite(sid)
		item.URL = dlsiteWorkURL(item.Site, item.WorkNo)
	}
	if dlsiteJSONBool(get("is_ana")) {
		item.URL = dlsiteAnnounceURL(item.Site, item.WorkNo)
	}
	if item.Price == "" && price == 0 && official == 0 {
		item.Price = "免费"
	}
	return item
}

func dlsiteGuessPages(kind string, page, count, parsed int) int {
	// 排行地址只区分周期，没有页码参数。
	if kind == "ranking" {
		return 1
	}
	if parsed > page {
		return parsed
	}
	if count >= 30 {
		return page + 1
	}
	if page < 1 {
		return 1
	}
	return page
}
