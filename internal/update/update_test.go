package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"DLsiteTools/internal/version"
)

func TestCompare(t *testing.T) {
	if Compare("0.1.1", "0.1.0") <= 0 {
		t.Fatal("0.1.1 should be newer than 0.1.0")
	}
	if Compare("v0.1.0", "0.1.0") != 0 {
		t.Fatal("v prefix should be ignored")
	}
	if Compare("0.1.0", "0.2.0") >= 0 {
		t.Fatal("0.1.0 should be older than 0.2.0")
	}
}

func TestParseChecksum(t *testing.T) {
	sum, ok := parseChecksum("abc\n0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef  DLsiteTools.exe\n", "DLsiteTools.exe")
	if !ok || sum != "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef" {
		t.Fatalf("parseChecksum = %q %v", sum, ok)
	}
}

func TestCheckDetectsNewerRelease(t *testing.T) {
	oldVersion := version.Version
	oldURL := latestURL
	oldDo := httpDo
	t.Cleanup(func() {
		version.Version = oldVersion
		latestURL = oldURL
		httpDo = oldDo
	})
	version.Version = "0.1.0"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/atom+xml")
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <entry>
    <link rel="alternate" type="text/html" href="https://github.com/xingxing559/DLsiteTools/releases/tag/v0.1.1"/>
    <title>v0.1.1</title>
    <content type="html">&lt;p&gt;fixes&lt;/p&gt;</content>
  </entry>
</feed>`))
	}))
	t.Cleanup(srv.Close)
	latestURL = srv.URL
	httpDo = srv.Client().Do

	info, err := Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !info.Available || info.Latest != "0.1.1" || info.Current != "0.1.0" {
		t.Fatalf("unexpected info: %+v", info)
	}
}

func TestParseAtomRelease(t *testing.T) {
	rel, err := parseAtomRelease([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <entry>
    <link rel="alternate" type="text/html" href="https://github.com/xingxing559/DLsiteTools/releases/tag/v0.1.1"/>
    <title>v0.1.1</title>
    <content type="html">&lt;p&gt;fixes&lt;/p&gt;</content>
  </entry>
</feed>`))
	if err != nil {
		t.Fatal(err)
	}
	if rel.TagName != "v0.1.1" || rel.Body != "fixes" {
		t.Fatalf("unexpected release: %+v", rel)
	}
	if len(rel.Assets) != 2 || !strings.HasSuffix(rel.Assets[0].BrowserDownloadURL, "/v0.1.1/DLsiteTools.exe") {
		t.Fatalf("unexpected assets: %+v", rel.Assets)
	}
}

func TestPlainNotesKeepsLines(t *testing.T) {
	cases := []struct{ name, raw, want string }{
		{
			"模板",
			"<p><strong>新增</strong></p>\n<ul>\n<li>深色模式</li>\n<li>仓库地址</li>\n</ul>\n<p><strong>修复</strong></p>\n<ul>\n<li>价格 &lt;日元&gt; 改为人民币</li>\n</ul>",
			"新增\n- 深色模式\n- 仓库地址\n\n修复\n- 价格 <日元> 改为人民币",
		},
		{"换行标签", "第一行<br>第二行<br/>第三行", "第一行\n第二行\n第三行"},
		{"行内标签", `<p>see <a href="https://example.com">link</a>, <code>x</code></p>`, "see link, x"},
		{"空内容", "", ""},
	}
	for _, c := range cases {
		if got := plainNotes(c.raw); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

func TestReplaceExecutable(t *testing.T) {
	dir := t.TempDir()
	current := filepath.Join(dir, "DLsiteTools.exe")
	downloaded := filepath.Join(dir, "new.exe")
	if err := os.WriteFile(current, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(downloaded, []byte("new"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := replaceExecutable(current, downloaded); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(current)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new" {
		t.Fatalf("current = %q", got)
	}
	old, err := os.ReadFile(current + ".old")
	if err != nil {
		t.Fatal(err)
	}
	if string(old) != "old" {
		t.Fatalf("old = %q", old)
	}
}
