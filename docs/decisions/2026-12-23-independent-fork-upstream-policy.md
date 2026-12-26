# 独立 fork 与上游的关系及协作流程

本文件记录本仓库作为独立二次开发 fork 与上游的关系，以及日常开发、发版、上游同步的标准流程。与 `AGENTS.md`（及中文镜像）保持一致；若两者冲突，以 `AGENTS.md` 为准并同步修订。

## 一、与上游的关系

| 维度 | 说明 |
|---|---|
| 上游 | `qier222/YesPlayMusic`（MIT），Go/MyGo 版桌面音乐播放器 |
| 本仓库 | `loiyan9527/YesPlayMusic`，独立二次开发版本，不再是上游的跟踪分支 |
| 代码构成 | 播放/队列/引擎/插件/缓存/网络等底座沿用上游；自有产品层包括三态播放模式、123pan WebDAV 官方插件、自绘托盘菜单、桌面歌词、定位当前播放、fork 更新源等 |
| Git 形态 | 仅 `origin` 一个远程，不添加 `upstream`；分支为 `dev`（开发）与 `main`（本地镜像），标签 `v3.0.0`–`v3.2.2`；历史保留与上游的共同祖先（`2fcde2f`），**未重写为单条初始提交** |
| 署名与许可 | MIT 版权行（`LICENSE`）、上游作者与贡献者署名均保留；`author` 为 `loiyan9527` |
| 约束 | 上游只读：不添加 `upstream` 远程、不向上游写分支/标签/PR、不 merge 上游分支；分发走自己的 GitHub Release |

**关键推论**：本仓库与上游有共同祖先，但按规范**不** `git merge` 上游分支——那会把上游已清理或已改动的 UI、命令、文案整包带回来，破坏本仓库的产品层。上游更新只视为「代码来源」，按范围挑选底座改动手工移植。

## 二、日常开发 → 提交 → 发版

1. **建分支**：`git checkout dev && git pull --rebase && git checkout -b feat/xxx`
2. **开发与验证**（在 `mygo/` 下）：`go vet ./...`、`go test -race ./...`，以及六个平台交叉编译（`CGO_ENABLED=0 GOOS=darwin|linux|windows GOARCH=amd64|arm64 go build .`）；改动的 Go 文件跑 `gofmt -w`；测试实例带 `YPM_MUTE=1`。
3. **提交规范**：Conventional Commits，英文 `type(scope): summary`，摘要祈使句、不超过 72 字符、不加句号，原因不明显时空一行写正文。对应 `AGENTS.md`。
4. **合并**：合并回 `dev` 时保持线性历史（`git rebase` / `git merge --ff-only`），删除临时分支。
5. **发版**：
   - 只改 `mygo/system.go` 的 `appVersion`（`mygo/scripts/package.sh` 与 `TestThePackagesTakeTheAppsVersion` 都依赖它）
   - 打包：`mygo/scripts/package.sh windows-x64|windows-arm64|macos-arm64|macos-x64|linux-x64|linux-arm64`
   - 敏感信息检查：确认文档与测试中没有真实主机、账号、本机路径
   - 提交 → `git tag vX.Y.Z && git push origin dev vX.Y.Z`
   - GitHub Release 上传对应平台的 setup / portable 产物，正文用中英双语（见 `docs/releasing.md` / `releasing.zh-CN.md`）

## 三、上游更新后的同步流程

**不要**在本仓库添加 `upstream` remote，也不要 merge 上游分支。在**另一个临时目录**单独 clone 上游做参考：

```bash
git clone https://github.com/qier222/YesPlayMusic.git /tmp/ypm-upstream
cd /tmp/ypm-upstream && git log --oneline -30   # 看上游最近改了什么
```

按范围挑选合入：

1. **值得同步的**：`mygo/internal/app/playback/`、`mygo/internal/player/`、`mygo/internal/plugin/`、`mygo/internal/app/online/`、`mygo/internal/cache/`、`mygo/internal/net/` 等传输、重试、连接、安全修复、依赖与 schema 兼容更新
2. **不要同步的**：上游 UI 布局与主题的整包改动、`mygo/internal/ui/l10n/arb/` 全量文案、`landing/` 官网文案（除非本仓库需要对应更新）
3. 用文件对比工具把上游底座改动**手工移植**到本仓库对应文件，保持自有产品层（如 `widget.PlayMode`、`officialPlugins()`、自绘托盘菜单、fork 更新源 `platform.Repo` / `about.ReleasesPage`）不被破坏
4. 跑全量 `go vet` / `go test -race` / 六平台交叉编译 + 打包验收
5. 若上游新增了 i18n 键或改动了 `.arb` 结构，按 `AGENTS.md` 的「无硬编码文案、17 种语言同步」规则补齐
6. 确认 `LICENSE` 与上游署名仍完整

## 四、分发与多电脑使用

- 唯一分发渠道：**本仓库 GitHub Release**（`https://github.com/loiyan9527/YesPlayMusic/releases`），用户提供 Windows x64 setup / portable 等产物
- 内置更新检测指向 fork 仓库（`mygo/internal/platform/release.go` 的 `Repo` 与 `mygo/internal/app/about/updater.go` 的 `ReleasesPage`），不指向上游
- 官网下载页从本仓库最新正式 Release 读取产物，不为每次发版重新部署
