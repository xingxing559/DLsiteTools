<p align="center">
  <img src="docs/images/logo.png" width="112" height="112" alt="DLsiteTools">
</p>

<h1 align="center">DLsiteTools</h1>

<p align="center">读取 DLsite 公开商品页，浏览新作、日历、预告、排行和作品详情。无需登录，不含已购列表。</p>

<p align="center">
  <a href="https://github.com/xingxing559/DLsiteTools/releases/latest"><strong>下载 Windows x64 版</strong></a> ·
  <a href="#快速上手">快速上手</a> ·
  <a href="#源码构建">源码构建</a> ·
  <a href="https://github.com/xingxing559/DLsiteTools/issues">反馈问题</a>
</p>

## 界面预览

**排行**：按日榜、周榜、月榜、总榜浏览作品，卡片显示封面、折扣、评分、社团、番号和价格。

![排行榜](docs/images/screenshot-ranking.png)

**日历**：选择日期查看当天发售的作品，月历上会标出有发售作品的日期。

![发售日历](docs/images/screenshot-calendar.png)

**搜索**：输入关键词搜索作品，可切换排序方式。

![搜索结果](docs/images/screenshot-search.png)

**作品详情**：点击作品查看介绍、标签、样张、价格和发售信息，可复制链接或前往 DLsite 页面。

![作品详情](docs/images/screenshot-detail.png)

**网络设置**：在右上角 **代理** 中选择系统代理、自定义代理或直连，并设置请求超时、测试连接。

![网络设置](docs/images/screenshot-network-settings.png)

**深色模式**：右上角可在浅色和深色之间切换。

![深色模式排行榜](docs/images/screenshot-ranking-dark.png)

## 快速上手

1. 在 [Releases](https://github.com/xingxing559/DLsiteTools/releases/latest) 下载 `DLsiteTools.exe`，放到可写目录后直接运行。程序使用 Microsoft Edge WebView2 运行时。
2. 首次启动需确认年满 18 岁。确认后才会加载 DLsite 数据。默认站点是成人同人 `maniax`。
3. 左上角选择站点，再切换 **新作**、**日历**、**预告**、**排行**、**搜索** 或 **查号**。点作品可查看详情和样张。
4. 右上角可切换深色 / 浅色，**代理** 可改系统代理、自定义 `http` / `socks5` 或直连。**关于** 里可以查看版本、仓库地址并检查更新。

启动后会检查 GitHub 最新 Release。发现新版本后必须更新，更新完成前不能继续使用。

## 浏览与查询

| 想做什么 | 在哪里操作 |
| --- | --- |
| 换站点或分类 | 顶部选择成人同人、全年龄同人、商业、电子书、女性向或全年龄游戏，再点对应分类。 |
| 按日期看发售 | 打开 **日历** 或 **预告**，选择日期或预告方式后刷新。 |
| 搜索或查番号 | 打开 **搜索** 输入关键词，或打开 **查号** 输入 `RJ` / `VJ` 等番号。按 `Ctrl+F` 可聚焦搜索框。 |
| 看作品详情 | 点击列表中的作品，查看介绍、样张、价格和发售信息。可复制番号，或用浏览器打开官网。 |
| 避免封面太显眼 | 点工具栏 **防社死**，封面会模糊，悬停可看原图。 |
| 网络访问失败 | 打开右上角 **代理**，确认系统代理、自定义代理或直连，必要时点 **测试代理连接**。 |

配置和缓存写在 `%AppData%\DLsiteTools`：`network.json`、`dlsite_lists.json`、`dlsite_products.json`，解析失败时还会留下 `parse-miss/` 样本。与 SteamTools 的数据目录分开，两个应用可以同时运行。

> [!IMPORTANT]
> 本工具只读取 DLsite 公开商品页，不会登录账号，也不包含已购列表。默认分区含成人内容，仅限年满 18 岁使用。页面结构来自公开网页，可能变更或限流。

## 联系

作者：兴兴  
仓库：[https://github.com/xingxing559/DLsiteTools](https://github.com/xingxing559/DLsiteTools)

## 源码构建

<details>
<summary>Windows · Go 1.25+、Node.js 22+、npm、Wails 2.12</summary>

在仓库根目录运行：

```powershell
wails build
```

前端使用 Vue 和 Vite，构建结果由 Go 嵌入可执行文件。产物是 `build/bin/DLsiteTools.exe`。

开发时可运行：

```powershell
wails dev
```

运行测试：

```powershell
go test ./...
npm --prefix frontend test
```

推送到 `main` 或打开 Pull Request 时，GitHub Actions 会跑测试并编译 Windows 程序。推送 `v*` tag 时，会创建 Release，并附上 `DLsiteTools.exe` 和 `SHA256SUMS`。

</details>
