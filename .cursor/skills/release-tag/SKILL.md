---
name: release-tag
description: 为 DLsiteTools 升级版本号、按固定模板编写更新说明并创建和推送 v* 标签。在用户要求打标签、打 tag、发版、发布新版本或推送 release 时使用。
---

# 打标签发版

标签正文就是更新说明：推送 `v*` 标签后，`.github/workflows/release.yml` 会把它写进 GitHub Release，软件的「必须更新」弹窗也显示这段内容。读者是普通用户。

## 更新说明模板

```
vX.Y.Z

**新增**
- 新增了什么

**优化**
- 调整了什么

**修复**
- 修好了什么问题
```

规则：

- 第一行只写标签名，空一行后写正文。
- 分类只用「新增」「优化」「修复」，按此顺序，没有内容的分类整段删除。
- 每条一句话，不超过 30 字，写用户能感受到的变化；不写文件名、函数名、提交号。
- 总共最多 6 条，同类小改动合并。
- 测试、CI、重构、版本号等用户无感的改动不写。全部都是这类改动时，只在「优化」下写 `- 内部维护，功能无变化`。
- 只写 diff 里确实有的改动。
- 不要用 `#` 标题，`git tag` 会把 `#` 开头的行当注释删掉。

示例：

```
v0.1.4

**修复**
- 作品详情价格改为显示人民币，与列表一致
```

## 步骤

1. **确定范围**：`git fetch --tags`，用 `git describe --tags --abbrev=0` 取上一个标签，再看 `git log <上个标签>..HEAD`、`git diff <上个标签>` 和 `git status`（含未提交的改动）。没有任何改动时停下来告诉用户。
2. **确定版本号**：用户指定了就用指定的，否则补丁号加 1。
3. **改版本号**，共 4 个文件：
   - `internal/version/version.go`
   - `wails.json` 的 `productVersion`
   - `frontend/package.json`
   - `frontend/package-lock.json` 开头两处项目自身的 `version`，不要动依赖的版本
4. **测试**：在 `frontend` 下运行 `npm test` 和 `npm run build`，再在根目录运行 `go test ./...`。失败就停，不打标签。
5. **提交**：只暂存本次相关文件，提交信息沿用仓库现有的英文单句风格。
6. **写说明**：按模板用文件写入工具保存为 UTF-8 文件 `.git/TAG_NOTES.md`。不要用 `-m` 传中文，PowerShell 可能乱码。
7. **打标签并检查**：
   ```
   git tag -a vX.Y.Z -F .git/TAG_NOTES.md
   git tag -l --format="%(contents)" vX.Y.Z
   ```
   内容不对时，只要标签还没推送，就删掉本地标签重打。
8. **推送**：先 `git push origin main`，成功后再 `git push origin vX.Y.Z`。
9. **回复用户**：给出版本号、更新说明原文和 Release 链接 `https://github.com/xingxing559/DLsiteTools/releases/tag/vX.Y.Z`。

## 注意

- 已推送的标签不要移动或覆盖，有问题就发下一个补丁版本。软件是强制更新，旧版用户会立刻收到新版本。
- 提示 `Author identity unknown` 时，用 `git log -1 --format="%an %ae"` 的身份设置本次会话的 `GIT_AUTHOR_*` 和 `GIT_COMMITTER_*` 环境变量，不要改 git 配置。
