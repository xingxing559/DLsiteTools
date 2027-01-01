package dlsite

import (
	"encoding/json"
	"strings"
	"testing"

	"DLsiteTools/internal/models"
)

func TestDlsiteBucket(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"RJ01234567", "RJ01235000"},
		{"RJ01379611", "RJ01380000"},
		{"rj01234567", "RJ01235000"},
	}
	for _, tc := range tests {
		if got := dlsiteBucket(tc.in); got != tc.want {
			t.Errorf("dlsiteBucket(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDlsiteParseWorkNos(t *testing.T) {
	got := dlsiteParseWorkNos("rj01234567, VJ123456; BJ000001 无效")
	if len(got) != 3 || got[0] != "RJ01234567" || got[1] != "VJ123456" || got[2] != "BJ000001" {
		t.Fatalf("parse work nos: %#v", got)
	}
}

func TestParseDlsiteListHTML(t *testing.T) {
	body := `
<li class="search_result_img_box_inner" data-list_item_product_id="RJ01234567">
  <dl>
    <dt class="search_img">
      <a href="https://www.dlsite.com/maniax/work/=/product_id/RJ01234567.html">
        <img alt="夜のボイス" src="//img.dlsite.jp/resize/images2/work/doujin/RJ01235000/RJ01234567_img_main_240x240.jpg" />
      </a>
    </dt>
    <dd class="work_name"><a href="https://www.dlsite.com/maniax/work/=/product_id/RJ01234567.html">夜のボイス</a></dd>
    <dd class="maker_name"><a href="https://www.dlsite.com/maniax/circle/profile/=/maker_id/RG38133.html">某社团</a></dd>
  </dl>
</li>
<li class="search_result_img_box_inner" data-list_item_product_id="RJ01379611">
  <a href="https://www.dlsite.com/maniax/work/=/product_id/RJ01379611.html" title="第二作"></a>
</li>`
	items := parseDlsiteListHTML(body, "maniax")
	if len(items) != 2 {
		t.Fatalf("len=%d", len(items))
	}
	if items[0].WorkNo != "RJ01234567" || !strings.Contains(items[0].Name, "ボイス") {
		t.Fatalf("first: %+v", items[0])
	}
	if items[0].MakerID != "RG38133" || items[0].Maker != "某社团" {
		t.Fatalf("maker: %+v", items[0])
	}
	if items[1].WorkNo != "RJ01379611" {
		t.Fatalf("second: %+v", items[1])
	}
	if !strings.Contains(items[0].Image, "RJ01235000") {
		t.Fatalf("cover: %s", items[0].Image)
	}
}

func TestMergeDlsiteAjax(t *testing.T) {
	raw := json.RawMessage(`{
		"work_name": "标题",
		"maker_name": "Circle",
		"maker_id": "RG1",
		"price": 1100,
		"official_price": 2200,
		"discount_rate": 50,
		"is_sale": true,
		"rate_average_2dp": 4.5,
		"dl_count": "12,345",
		"age_category": 3,
		"work_type_string": "ボイス・ASMR",
		"regist_date": "2024-01-02 00:00:00",
		"site_id": "maniax"
	}`)
	got := mergeDlsiteAjax(models.DlsiteItem{WorkNo: "RJ01234567"}, raw)
	if got.Name != "标题" || got.Price != "¥1,100" || got.Original != "¥2,200" || got.Discount != "-50%" {
		t.Fatalf("price fields: %+v", got)
	}
	if got.Rating != "4.5" || got.DLCount != "12,345" || got.Age != "18禁" || !got.OnSale {
		t.Fatalf("meta: %+v", got)
	}
}

func TestMergeDlsiteAjaxCNYPrice(t *testing.T) {
	raw := json.RawMessage(`{
		"work_name": "标题",
		"price": 1980,
		"official_price": 2200,
		"discount_rate": 10,
		"is_sale": true,
		"currency_price": {"JPY": 1980, "CNY": 81.18979960881279},
		"currency_official_price": {"JPY": 2200, "CNY": 90.21088845423643},
		"locale_price": {"zh_CN": 81.19},
		"locale_official_price": {"zh_CN": 90.21}
	}`)
	got := mergeDlsiteAjax(models.DlsiteItem{WorkNo: "RJ01477406"}, raw)
	if got.Price != "81.19 RMB" || got.Original != "90.21 RMB" || got.Discount != "-10%" {
		t.Fatalf("cny price: %+v", got)
	}
}

func TestDlsiteCalendarURL(t *testing.T) {
	got := dlsiteListURL(models.DlsiteListQuery{
		Kind: "calendar", Site: "maniax", Date: "2027-01-01", Category: "game",
	})
	want := "https://www.dlsite.com/maniax/new/=/date/2027-01-01/cdate/2027-01/work_type_category/game/show_layout/2"
	if got != want {
		t.Fatalf("url=%s", got)
	}
	all := dlsiteListURL(models.DlsiteListQuery{Kind: "calendar", Site: "maniax", Date: "2027-01-01"})
	if strings.Contains(all, "work_type_category") {
		t.Fatalf("all categories should omit filter: %s", all)
	}
	news := dlsiteListURL(models.DlsiteListQuery{Kind: "new", Site: "maniax", Page: 1})
	if news != "https://www.dlsite.com/maniax/new/=/work_type_category/game" {
		t.Fatalf("new url=%s", news)
	}
	newsPage := dlsiteListURL(models.DlsiteListQuery{Kind: "new", Site: "maniax", Page: 2})
	if newsPage != "https://www.dlsite.com/maniax/new/=/work_type_category/game/page/2" {
		t.Fatalf("new page url=%s", newsPage)
	}
	latest := dlsiteListURL(models.DlsiteListQuery{Kind: "announce", Site: "maniax"})
	if latest != "https://www.dlsite.com/maniax/announce/list/day" {
		t.Fatalf("announce latest=%s", latest)
	}
	dated := dlsiteListURL(models.DlsiteListQuery{Kind: "announce", Site: "maniax", Date: "2026-12-30"})
	if dated != "https://www.dlsite.com/maniax/announce/list/day/=/year/2026/mon/12/day/30" {
		t.Fatalf("announce dated=%s", dated)
	}
	release := dlsiteListURL(models.DlsiteListQuery{Kind: "announce", Site: "maniax", Mode: "release"})
	if release != "https://www.dlsite.com/maniax/announce/list" {
		t.Fatalf("announce release=%s", release)
	}
	season := dlsiteListURL(models.DlsiteListQuery{
		Kind: "announce", Site: "maniax", Mode: "release", Date: "2027-01", Season: "11", Page: 2,
	})
	if season != "https://www.dlsite.com/maniax/announce/list/=/year/2027/mon/01/season/11/page/2" {
		t.Fatalf("announce season=%s", season)
	}
	rank := dlsiteListURL(models.DlsiteListQuery{Kind: "announce", Site: "maniax", Mode: "rank7"})
	if rank != "https://www.dlsite.com/maniax/ranking/announce/week" {
		t.Fatalf("announce rank=%s", rank)
	}
}

func TestParseDlsiteAnnounceHTML(t *testing.T) {
	body := `
<h3 class="work_update">2026年12月31日&nbsp;予告開始作品&nbsp;<span>&nbsp;(1本)</span></h3>
<p class="select">12月31日(1本)</p>
<a href="https://www.dlsite.com/maniax/announce/list/day/=/year/2026/mon/12/day/30">12月30日(80本)</a>
<div class="n_worklist_item" data-rec-impression="true">
  <a href="https://www.dlsite.com/maniax/announce/=/product_id/RJ01816611.html">
    <img alt="预告作品 [某社团]" src="//img.dlsite.jp/resize/images2/ana/doujin/RJ01817000/RJ01816611_ana_img_main_240x240.jpg">
  </a>
  <dt class="work_name">
    <span class="expected_date">2027年01月05日 発売予定</span>
    <a href="https://www.dlsite.com/maniax/announce/=/product_id/RJ01816611.html">预告作品</a>
  </dt>
  <dd class="maker_name"><a href="https://www.dlsite.com/maniax/circle/profile/=/maker_id/RG66192.html">某社团</a></dd>
  <dd class="work_price_wrap"><span class="work_price">990<i>円</i></span></dd>
  <div data-product_id="RJ01816611" data-is_ana="1"></div>
</div>`
	items := parseDlsiteAnnounceItems(body, "maniax")
	if len(items) != 1 || items[0].WorkNo != "RJ01816611" || items[0].Name == "" {
		t.Fatalf("items=%+v", items)
	}
	if !strings.Contains(items[0].URL, "/announce/=/product_id/RJ01816611.html") {
		t.Fatalf("url=%s", items[0].URL)
	}
	if items[0].MakerID != "RG66192" || items[0].Price != "¥990" {
		t.Fatalf("meta=%+v", items[0])
	}
	if !strings.Contains(items[0].Release, "2027年01月05日") {
		t.Fatalf("release=%s", items[0].Release)
	}
	kept := mergeDlsiteAjax(items[0], json.RawMessage(`{"is_ana":true,"regist_date":"2026-12-31 00:00:00","sales_date":"2027-01-05"}`))
	if kept.Release != items[0].Release {
		t.Fatalf("announce release overwritten: %s", kept.Release)
	}
	if parseDlsiteAnnounceDate(body) != "2026-12-31" {
		t.Fatalf("date=%s", parseDlsiteAnnounceDate(body))
	}
	days := parseDlsiteAnnounceDays(body, "2026-12-31")
	if len(days) < 2 {
		t.Fatalf("days=%+v", days)
	}
}

func TestParseDlsiteAnnounceReleaseHTML(t *testing.T) {
	body := `
<h2 class="calyear now">2027年</h2>
<li class="ana_tab on"><a href="https://www.dlsite.com/maniax/announce/list/=/year/2027/mon/01/season/01">上旬&nbsp;(878本)</a></li>
<li class="ana_tab"><a href="https://www.dlsite.com/maniax/announce/list/=/year/2027/mon/01/season/11">中旬&nbsp;(260本)</a></li>
<li class="ana_tab last"><a href="https://www.dlsite.com/maniax/announce/list/=/year/2027/mon/01/season/21">下旬&nbsp;(277本)</a></li>
<h3 class="work_update">2027年01月上旬&nbsp;発売予定作品&nbsp;<span>&nbsp;(878本)</span></h3>
<a href="https://www.dlsite.com/maniax/announce/list/=/year/2027/mon/01/season/01/page/9">最後へ</a>`
	if parseDlsiteAnnounceMonth(body) != "2027-01" {
		t.Fatalf("month=%s", parseDlsiteAnnounceMonth(body))
	}
	if parseDlsiteAnnounceSeason(body) != "01" {
		t.Fatalf("season=%s", parseDlsiteAnnounceSeason(body))
	}
	seasons := parseDlsiteAnnounceSeasons(body)
	if len(seasons) != 3 || seasons[0].Count != 878 || seasons[1].ID != "11" {
		t.Fatalf("seasons=%+v", seasons)
	}
	if parseDlsiteAnnounceTotal(body, 0) != 878 {
		t.Fatalf("total=%d", parseDlsiteAnnounceTotal(body, 0))
	}
	if dlsiteMaxPage(body) != 9 {
		t.Fatalf("pages=%d", dlsiteMaxPage(body))
	}
}

func TestParseDlsiteAnnounceRankHTML(t *testing.T) {
	body := `
<table class="ranking_worklist">
<tr>
<td class="work_1col_thumb">
  <a href="https://www.dlsite.com/maniax/announce/=/product_id/RJ01757515.html">
    <img src="//img.dlsite.jp/modpub/images2/ana/doujin/RJ01758000/RJ01757515_ana_img_main.jpg" alt="排行作品 [某社团]">
  </a>
</td>
<td>
  <dl class="work_1col">
    <dt class="work_name">
      <p class="expected_date">2027年01月08日 発売予定</p>
      <a href="https://www.dlsite.com/maniax/announce/=/product_id/RJ01757515.html">排行作品</a>
    </dt>
    <dd class="maker_name"><span class="publisher"><a href="https://www.dlsite.com/maniax/circle/profile/=/maker_id/RG72041.html">某社团</a></span></dd>
    <dd class="work_price_wrap"><span class="work_price undecided">未定</span></dd>
  </dl>
</td>
</tr>
</table>`
	items := parseDlsiteAnnounceRankHTML(body, "maniax")
	if len(items) != 1 || items[0].WorkNo != "RJ01757515" || items[0].Rank != 1 {
		t.Fatalf("items=%+v", items)
	}
	if !strings.Contains(items[0].Release, "2027年01月08日") || items[0].Maker != "某社团" {
		t.Fatalf("meta=%+v", items[0])
	}
	if items[0].Price != "未定" {
		t.Fatalf("price=%s", items[0].Price)
	}
}

func TestParseDlsiteCalendarHTML(t *testing.T) {
	body := `
<div class="n_worklist_item" data-age-category="3">
  <div hidden class="ga4_event_item_RJ01477406" data-product_id="RJ01477406" data-work_name="日历作品" data-maker_id="RG45597" data-work_type="RPG" data-price="1980" data-official_price="2200"></div>
  <dt class="work_name"><a href="https://www.dlsite.com/maniax/work/=/product_id/RJ01477406.html" title="日历作品">日历作品</a></dt>
  <dd class="maker_name"><a href="https://www.dlsite.com/maniax/circle/profile/=/maker_id/RG45597.html">某社团</a></dd>
</div>
<div class="n_worklist_item" data-age-category="3">
  <div hidden data-product_id="RJ01743470" data-work_name="第二部" data-maker_id="RG41088" data-price="1540" data-official_price="2200"></div>
</div>
<div class="mini_calendar">
  <p class="exist daynow"><a href="https://www.dlsite.com/maniax/new/=/date/2027-01-01/cdate/2027-01/work_type_category/game/show_layout/2"><span class="day">1</span></a></p>
  <p class=""><span class="day">2</span></p>
</div>
<a href="https://www.dlsite.com/maniax/work/=/product_id/RJ09999999.html">侧栏推荐</a>`
	items := parseDlsiteCalendarItems(body, "maniax")
	if len(items) != 2 {
		t.Fatalf("len=%d items=%+v", len(items), items)
	}
	if items[0].WorkNo != "RJ01477406" || items[0].Name != "日历作品" || items[0].Maker != "某社团" {
		t.Fatalf("first: %+v", items[0])
	}
	if items[0].Price != "¥1,980" || items[0].Original != "¥2,200" || items[0].Age != "18禁" {
		t.Fatalf("price/age: %+v", items[0])
	}
	if items[1].WorkNo != "RJ01743470" || items[1].MakerID != "RG41088" {
		t.Fatalf("second: %+v", items[1])
	}
	days := parseDlsiteCalDays(body, "2027-01-01")
	if len(days) != 31 || !days[0].HasItems || days[1].HasItems {
		t.Fatalf("days=%+v", days)
	}
}

func TestParseDlsiteHTMLCNYPrice(t *testing.T) {
	body := `
<div class="n_worklist_item" data-age-category="3">
  <div hidden data-product_id="RJ01477406" data-work_name="日历作品" data-maker_id="RG45597" data-price="1980" data-official_price="2200"></div>
  <div data-vue-component="currency-price" data-currency_price='{"JPY":1980,"CNY":81.18979960881279}'></div>
  <div data-vue-component="currency-price" data-currency_price='{"JPY":2200,"CNY":90.21088845423643}'></div>
  <span class="icon_campaign type_sale">10%OFF</span>
  <div class="star_rating star_50 mini">(98)</div>
  <div class="work_dl">售出数:&nbsp;<span class="_dl_count_RJ01477406">5,469</span></div>
</div>`
	items := parseDlsiteCalendarItems(body, "maniax")
	if len(items) != 1 {
		t.Fatalf("len=%d", len(items))
	}
	if items[0].Price != "81.19 RMB" || items[0].Original != "90.21 RMB" || items[0].Discount != "-10%" {
		t.Fatalf("cny price: %+v", items[0])
	}
	if items[0].Rating != "5" || items[0].DLCount != "5,469" {
		t.Fatalf("rating/sales: %+v", items[0])
	}
}

func TestParseDlsiteRankingRMBPrice(t *testing.T) {
	body := `
<td class="work_1col_thumb">
  <a href="https://www.dlsite.com/maniax/work/=/product_id/RJ01804149.html">
    <img alt="排行作品 [某社团]" src="//img.dlsite.jp/modpub/images2/work/doujin/RJ01805000/RJ01804149_img_main.jpg">
  </a>
</td>
<td>
  <dl class="work_1col">
    <dt class="work_name"><a href="https://www.dlsite.com/maniax/work/=/product_id/RJ01804149.html">排行作品</a></dt>
    <dd class="maker_name"><a href="https://www.dlsite.com/maniax/circle/profile/=/maker_id/RG01092111.html">某社团</a></dd>
    <dd class="work_price_wrap">
      <span class="work_price discount">2,376<i>&nbsp;JPY</i></span>
      <span class="strike">2,970<i>&nbsp;JPY</i></span>
      <span class="work_price">97.43<i>&nbsp;RMB</i></span>
      <span class="strike">121.78<i>&nbsp;RMB</i></span>
      <span class="icon_campaign type_sale">20%OFF</span>
    </dd>
    <div class="star_rating star_50">(246)</div>
  </dl>
</td>`
	items := parseDlsiteListHTML(body, "maniax")
	if len(items) != 1 || items[0].WorkNo != "RJ01804149" {
		t.Fatalf("items=%+v", items)
	}
	if items[0].Price != "97.43 RMB" || items[0].Original != "121.78 RMB" || items[0].Discount != "-20%" {
		t.Fatalf("rmb price: %+v", items[0])
	}
}

func TestParseDlsiteProductJSON(t *testing.T) {
	raw := []byte(`[{
		"workno": "RJ01234567",
		"work_name": "详细标题",
		"maker_name": "Circle",
		"maker_id": "RG38133",
		"site_id": "maniax",
		"intro_s": "<p>简介一段</p>",
		"genres": [{"name": "ASMR"}, {"name": "癒やし"}],
		"creators": {"voice_by": [{"name": "CV子"}], "illust_by": [{"name": "画师"}]},
		"image_main": {"url": "//img.dlsite.jp/modpub/images2/work/doujin/RJ01235000/RJ01234567_img_main.jpg"}
	}]`)
	got, ok := parseDlsiteProductJSON(raw, "maniax", "RJ01234567")
	if !ok || got.Name != "详细标题" || got.MakerID != "RG38133" {
		t.Fatalf("product: %+v ok=%v", got, ok)
	}
	if got.Intro != "简介一段" {
		t.Fatalf("intro: %q", got.Intro)
	}
	if len(got.Genres) != 2 || got.VoiceBy[0] != "CV子" {
		t.Fatalf("lists: %+v", got)
	}
	if !strings.HasPrefix(got.Image, "https://") {
		t.Fatalf("image: %s", got.Image)
	}
}
