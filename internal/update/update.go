package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"DLsiteTools/internal/httpx"
	"DLsiteTools/internal/settings"
	"DLsiteTools/internal/version"
)

const (
	repoOwner     = "xingxing559"
	repoName      = "DLsiteTools"
	assetName     = "DLsiteTools.exe"
	checksumName  = "SHA256SUMS"
	latestFeed    = "https://github.com/" + repoOwner + "/" + repoName + "/releases.atom"
	downloadBase  = "https://github.com/" + repoOwner + "/" + repoName + "/releases/download/"
	downloadLimit = 80 << 20
)

// Info 是一次更新检查的结果。
type Info struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	Available bool   `json:"available"`
	Notes     string `json:"notes"`
	URL       string `json:"url"`
}

type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type latestRelease struct {
	TagName string         `json:"tag_name"`
	HTMLURL string         `json:"html_url"`
	Body    string         `json:"body"`
	Assets  []releaseAsset `json:"assets"`
}

var (
	latestURL = latestFeed
	httpDo    = defaultDo
	tagRe     = regexp.MustCompile(`(?i)/releases/tag/([^/?#]+)`)
	htmlTagRe = regexp.MustCompile(`(?s)<[^>]*>`)

	listItemRe = regexp.MustCompile(`(?i)<li(?:\s[^>]*)?>`)
	blockTagRe = regexp.MustCompile(`(?i)</?(?:p|br|ul|ol|li|div|h[1-6])(?:\s[^>]*)?/?>`)
)

type atomFeed struct {
	Entries []atomEntry `xml:"entry"`
}

type atomEntry struct {
	Title   string   `xml:"title"`
	Link    atomLink `xml:"link"`
	Content string   `xml:"content"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
}

func defaultDo(req *http.Request) (*http.Response, error) {
	return httpx.DoTimeout(req, 2*time.Minute)
}

// Check 查询 GitHub 最新 Release，并和当前版本比较。
func Check(ctx context.Context) (Info, error) {
	info := Info{Current: version.Current()}
	rel, err := fetchLatest(ctx)
	if err != nil {
		return info, err
	}
	info.Latest = version.Normalize(rel.TagName)
	info.Notes = strings.TrimSpace(rel.Body)
	info.URL = rel.HTMLURL
	info.Available = Compare(info.Latest, info.Current) > 0
	return info, nil
}

// Apply 下载最新安装包，校验后替换当前程序并重新启动。
func Apply(ctx context.Context) error {
	exe, err := currentExecutable()
	if err != nil {
		return err
	}
	if !strings.EqualFold(filepath.Base(exe), assetName) {
		return fmt.Errorf("开发模式不能自动替换程序")
	}
	rel, err := fetchLatest(ctx)
	if err != nil {
		return err
	}
	latest := version.Normalize(rel.TagName)
	if Compare(latest, version.Current()) <= 0 {
		return fmt.Errorf("当前已是最新版本")
	}
	asset, ok := findAsset(rel.Assets, assetName)
	if !ok {
		return fmt.Errorf("最新版本没有 %s", assetName)
	}
	if asset.Size > downloadLimit {
		return fmt.Errorf("更新包过大")
	}
	dir := filepath.Join(settings.ConfigDir(), "update")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := filepath.Join(dir, "DLsiteTools.exe.download")
	if err := downloadFile(ctx, asset.BrowserDownloadURL, tmp); err != nil {
		return err
	}
	defer os.Remove(tmp)
	if sumAsset, ok := findAsset(rel.Assets, checksumName); ok {
		want, err := fetchChecksum(ctx, sumAsset.BrowserDownloadURL, assetName)
		if err != nil {
			return err
		}
		got, err := fileSHA256(tmp)
		if err != nil {
			return err
		}
		if !strings.EqualFold(got, want) {
			return fmt.Errorf("更新包校验失败")
		}
	}
	return replaceAndRestart(exe, tmp, restart)
}

func replaceAndRestart(exe, tmp string, start func(string) error) error {
	if err := replaceExecutable(exe, tmp); err != nil {
		return err
	}
	if err := start(exe); err != nil {
		return restoreExecutable(exe, err)
	}
	return nil
}

// Cleanup 删除上次更新留下的旧程序。
func Cleanup() {
	exe, err := currentExecutable()
	if err != nil {
		return
	}
	_ = os.Remove(exe + ".old")
}

// Compare 比较两个版本号。a > b 返回 1，a < b 返回 -1，相等返回 0。
func Compare(a, b string) int {
	ap := splitVersion(a)
	bp := splitVersion(b)
	n := len(ap)
	if len(bp) > n {
		n = len(bp)
	}
	for i := 0; i < n; i++ {
		av, bv := 0, 0
		if i < len(ap) {
			av = ap[i]
		}
		if i < len(bp) {
			bv = bp[i]
		}
		if av > bv {
			return 1
		}
		if av < bv {
			return -1
		}
	}
	return 0
}

func splitVersion(v string) []int {
	v = version.Normalize(v)
	if v == "" {
		return nil
	}
	parts := strings.Split(v, ".")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		n := 0
		for _, c := range p {
			if c < '0' || c > '9' {
				break
			}
			n = n*10 + int(c-'0')
		}
		out = append(out, n)
	}
	return out
}

func fetchLatest(ctx context.Context) (latestRelease, error) {
	var rel latestRelease
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return rel, err
	}
	req.Header.Set("Accept", "application/atom+xml, application/xml, text/xml")
	req.Header.Set("User-Agent", "DLsiteTools/"+version.Current())
	resp, err := httpDo(req)
	if err != nil {
		return rel, fmt.Errorf("检查更新失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return rel, statusError("检查更新失败", resp)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return rel, fmt.Errorf("检查更新失败: %w", err)
	}
	rel, err = parseAtomRelease(body)
	if err != nil {
		return rel, err
	}
	return rel, nil
}

func parseAtomRelease(body []byte) (latestRelease, error) {
	var feed atomFeed
	var rel latestRelease
	if err := xml.Unmarshal(body, &feed); err != nil {
		return rel, fmt.Errorf("检查更新失败: %w", err)
	}
	if len(feed.Entries) == 0 {
		return rel, fmt.Errorf("检查更新失败: 没有版本号")
	}
	entry := feed.Entries[0]
	tag := strings.TrimSpace(entry.Title)
	if m := tagRe.FindStringSubmatch(entry.Link.Href); len(m) == 2 {
		tag = m[1]
	}
	if tag == "" {
		return rel, fmt.Errorf("检查更新失败: 没有版本号")
	}
	rel.TagName = tag
	rel.HTMLURL = entry.Link.Href
	rel.Body = plainNotes(entry.Content)
	rel.Assets = []releaseAsset{
		{Name: assetName, BrowserDownloadURL: downloadBase + tag + "/" + assetName},
		{Name: checksumName, BrowserDownloadURL: downloadBase + tag + "/" + checksumName},
	}
	return rel, nil
}

func plainNotes(raw string) string {
	// 源码里的换行没有意义，只按块级标签分行。
	text := strings.Join(strings.Fields(raw), " ")
	text = listItemRe.ReplaceAllString(text, "\n- ")
	text = blockTagRe.ReplaceAllString(text, "\n")
	text = htmlTagRe.ReplaceAllString(text, "")
	text = html.UnescapeString(text)
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.Join(strings.Fields(line), " ")
		if line == "" || line == "-" {
			continue
		}
		// 分类标题前空一行。
		if len(lines) > 0 && !strings.HasPrefix(line, "- ") && strings.HasPrefix(lines[len(lines)-1], "- ") {
			lines = append(lines, "")
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func statusError(prefix string, resp *http.Response) error {
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		return fmt.Errorf("%s: GitHub 访问受限，请稍后再试", prefix)
	}
	return fmt.Errorf("%s: HTTP %d", prefix, resp.StatusCode)
}

func findAsset(assets []releaseAsset, name string) (releaseAsset, bool) {
	for _, a := range assets {
		if strings.EqualFold(a.Name, name) && a.BrowserDownloadURL != "" {
			return a, true
		}
	}
	return releaseAsset{}, false
}

func downloadFile(ctx context.Context, rawURL, dest string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "DLsiteTools/"+version.Current())
	req.Header.Set("Accept", "application/octet-stream")
	resp, err := httpDo(req)
	if err != nil {
		return fmt.Errorf("下载更新失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return statusError("下载更新失败", resp)
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	n, err := io.Copy(f, io.LimitReader(resp.Body, downloadLimit+1))
	if err != nil {
		return fmt.Errorf("下载更新失败: %w", err)
	}
	if n > downloadLimit {
		return fmt.Errorf("更新包过大")
	}
	return f.Sync()
}

func fetchChecksum(ctx context.Context, rawURL, name string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "DLsiteTools/"+version.Current())
	resp, err := httpDo(req)
	if err != nil {
		return "", fmt.Errorf("下载校验文件失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", statusError("下载校验文件失败", resp)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if err != nil {
		return "", err
	}
	sum, ok := parseChecksum(string(body), name)
	if !ok {
		return "", fmt.Errorf("校验文件里没有 %s", name)
	}
	return sum, nil
}

func parseChecksum(text, name string) (string, bool) {
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		file := strings.TrimPrefix(fields[len(fields)-1], "*")
		if strings.EqualFold(filepath.Base(file), name) && len(fields[0]) == 64 {
			return strings.ToLower(fields[0]), true
		}
	}
	return "", false
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func currentExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return exe, nil
}

func replaceExecutable(current, downloaded string) error {
	old := current + ".old"
	// 回滚失败后，重试不能覆盖唯一的旧版本。
	if _, err := os.Lstat(old); err == nil {
		return fmt.Errorf("上次更新的备份仍在 %s，请先确认程序版本再重试", old)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("无法检查旧版本: %w", err)
	}
	if err := os.Rename(current, old); err != nil {
		return fmt.Errorf("无法替换当前程序: %w", err)
	}
	if err := copyFile(downloaded, current); err != nil {
		return restoreExecutable(current, fmt.Errorf("无法写入新程序: %w", err))
	}
	return nil
}

func restoreExecutable(current string, cause error) error {
	old := current + ".old"
	if err := os.Rename(old, current); err != nil {
		return fmt.Errorf("%w；自动恢复失败，请检查备份 %s: %w", cause, old, err)
	}
	return fmt.Errorf("%w；已恢复旧版本", cause)
}

func copyFile(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}
