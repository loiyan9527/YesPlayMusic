# AGENTS.md

[English](AGENTS.md) | 简体中文

- 应用是 `mygo/` 下的 Go 版（基于 [MyGo](https://github.com/egoist/mygo)），Flutter 版已在 3.2 删除。见 [mygo/README.md](mygo/README.md)。
- 验证（在 `mygo/` 下）：`go vet ./...` 和 `go test -race ./...` 都必须通过，且各平台都要能编译（`CGO_ENABLED=0 GOOS=darwin|linux|windows GOARCH=amd64|arm64 go build .`）。用 `gofmt -w` 格式化改动的 Go 文件。测试实例带 `YPM_MUTE=1` 启动。
- 构建：Go 1.27.3 或更新版本（见 `mygo/go.mod`）；开发时在 `mygo/` 下运行 `go run .`，打包用 `mygo/scripts/package.sh macos-arm64|macos-x64|windows-x64|windows-arm64|linux-x64|linux-arm64`。libmpv 在运行时加载：macOS 用 Homebrew 的 `mpv`，Linux 用 `libmpv2`，Windows 把 `libmpv-2.dll` 放在 exe 旁边。
- 版本号只写在 `mygo/system.go` 的 `appVersion`；`mygo/scripts/package.sh` 从这里读取（`TestThePackagesTakeTheAppsVersion` 会检查）。
- 应用不内置在线音乐源：所有在线音乐源都由插件提供（见[插件开发指南](docs/plugins.zh-CN.md)）。新增源操作时，更新 `mygo/internal/plugin/source.go`（`Op` 常量和 `Source`）、`mygo/internal/model` 中的模型、`mygo/internal/app/online` 中的缓存请求和文档。

## AI 工作区约定

- `AGENTS.md`（及其中文镜像 `AGENTS.zh-CN.md`）是 AI 行为的唯一规范来源，两份文件必须保持同步。
- AI 产出的人工可读文档统一放在根目录 `docs/` 下，并按功能分子目录：
  - `docs/plans/`：实施方案、路线图、迁移计划
  - `docs/tasks/`：任务拆解、清单、进度记录
  - `docs/prototypes/`：原型、线框图、设计草图
  - `docs/research/`：调研笔记、上游/版本更新调查
  - `docs/decisions/`：架构决策记录与技术选型
- 文件名用 `YYYY-MM-DD-<简短主题>.md`，主题用小写短横线命名。面向用户/产品的文档遵循现有中英双语规则；内部 AI 笔记可用中文。
- 不要在项目根目录或源码目录里散落 AI 规划用的 Markdown 文件；需要记录时更新 `docs/` 下对应分类的文件。
- 所有 AI 工具统一使用 `docs/memory/` 作为记忆目录；根目录的 `.workbuddy-ai/` 是指向 `docs/` 的目录联接，使平台工具仍可通过 `.workbuddy-ai/memory/` 访问同一份记忆。不要把它当作人工文档目录。
- 本仓库是 `qier222/YesPlayMusic` 的独立二次开发 fork，不是上游的跟踪分支。不要添加 `upstream` 远程，也不要 merge 上游分支；上游只作代码来源，挑选底座改动手工移植。禁止向上游推送（`pre-push` 钩子会拦截）。开发在 `dev` 分支进行。见[独立 fork 与上游关系及协作流程](docs/decisions/2026-12-23-independent-fork-upstream-policy.md)。
- 未经用户明确授权，不得自行创建提交或推送；迭代期间改动保留在工作区，等用户说可以提交时再提交。
- 发布流程和所需的 Secrets 见[发布流程](docs/releasing.zh-CN.md)。
- 保持提交历史线性，不创建合并提交。更新分支时用 `git rebase main`，不要用 `git merge main`；合入 `main` 时用 `git merge --ff-only <branch>`（失败则先变基）。拉取用 `git pull --rebase`。
- 提交消息和代码注释用英文写。
- 提交消息遵循 Conventional Commits：`type(scope): summary`，例如 `fix(plugin): handle timeout when source is offline`。类型：`feat` `fix` `docs` `refactor` `perf` `test` `chore` `build` `ci`。范围可省略；建议用模块名（`player`、`plugin`、`music`、`cache`、`net`、`ui`、`l10n`、`mcp`、`landing`）。摘要用祈使句，不超过 72 个字符，不加句号。原因不明显时，空一行写正文，Issue 引用放在最后（`Fixes #123`）。破坏性变更用 `!` 标记（`feat(plugin)!: ...`），并加上 `BREAKING CHANGE:` 页脚。
- 不要硬编码界面文案。在同一改动中，把每个键加入 `mygo/internal/ui/l10n/arb/app_zh.arb`（模板，需要 `@description`）和所有其他 `.arb` 文件，并在 `mygo/internal/ui/l10n/keys.go` 加上对应函数；`go test ./internal/ui/l10n` 会检查。不要让任何语言静默回退。
- `app_zh_Hant.arb` 使用台湾、香港的用词，不要逐字转换简体中文（例如用「影片」不用「視頻」，用「設定」不用「設置」）。
- `landing/src/i18n/zh.ts` 与 `en.ts` 保持同步，改一份时也要改另一份。
- 布局不要按中文长度定死。德语和俄语文案可能长两到三倍，按钮和菜单需要放得下，或能妥善截断。
- 日期、数字和时长用 `mygo/internal/ui/l10n/format.go` 里的函数按当前语言区域格式化，不要拼接字符串。
- 发布说明用中英文写；用报告者使用的语言回复 Issue。
- 官网在 `landing/`（Astro + React，静态站点）。使用 Node 24：运行 `cd landing && npm install && npm run dev`，用 `npm test` 测试，用 `npm run build` 构建（输出到 `landing/dist`）。页面在 `/zh/` 和 `/en/`；`/` 由 `landing/worker/index.js` 重定向（先看 `lang` Cookie，再看 `Accept-Language`，默认 en）。用 `npm run deploy` 部署（Cloudflare Worker `yesplaymusic-landing`，静态资源，自定义域名 yesplaymusic.0xtangerine.com；需要 `wrangler login`）。文案在 `landing/src/i18n/{zh,en}.ts`；下载链接由 `landing/src/lib/site.ts` 从 GitHub 最新正式版获取。
