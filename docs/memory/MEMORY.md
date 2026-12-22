# 项目长期记忆

## 仓库与开发模式（2026-12-21）

用户自己的 GitHub fork 是主要开发仓库，源作者仓库只作为上游同步来源：

- `https://github.com/loiyan9527/YesPlayMusic` ← 上游 `https://github.com/qier222/YesPlayMusic.git`
- `https://github.com/loiyan9527/ypm-plugin-webdav` ← 上游 `https://github.com/qier222/ypm-plugin-webdav.git`
- `https://github.com/loiyan9527/ypm-plugin-lingaiyuelx` ← 上游 `https://github.com/Linmord/ypm-plugin-lingaiyuelx.git`

同步原则：`origin` = 用户自己的 fork，`upstream` = 源作者仓库（只读，绝不推送）。2026-12-21 起采用 dev 分支开发模式：`main`/`master` 保留为上游镜像，只快进；所有自有改动放 `dev`，同步时 `git fetch upstream` → 主分支快进 → `git switch dev && git rebase main` → push 到 `origin dev`。不在用户仓库里直接 merge 上游产生合并提交。
- 三个仓库的 `upstream` 远程均已设置 `pushurl = DISABLE`，并安装 `.git/hooks/pre-push` 钩子（拦截 remote 名为 upstream 或 URL 含 qier222/Linmord 的推送），手动和脚本触发都无法推送到上游。AGENTS.md 中英双语也已写明该规则。

已为三个仓库配置 `upstream` 远程：
- `D:/WorkSpace/Project-demo/ypm-plugin-webdav-publish`：upstream 默认分支 `main`，dev 分支领先 3 个提交，无落后，已推送到 origin/dev。
- `D:/WorkSpace/Project-demo/ypm-plugin-lingaiyuelx`：upstream 默认分支 `master`。2026-12-21 已 rebase 上游 3 个提交（`f0c0c8a release: v1.0.0`、`032483b docs`、`94b5440 docs: adopt MITNC-1.0 license`），解决 `providers/qq/api.js`、`README.md`、`plugin.json` 冲突；本地功能提交保留，版本沿用上游 `1.0.0`。修复两个测试对上游新增模块的 mock 并已提交 `18c83b4 test: 适配上游模块调整`。当前 dev 领先 4、落后 0，工作区干净，已推送到 origin/dev。
- `D:/WorkSpace/Project-demo/YesPlayMusic`：已 `git init -b main`、配置 origin/upstream，并成功 `git fetch origin main` + `git reset --mixed origin/main`。2026-12-21 10:50 重试 `git fetch upstream` 成功，上游 main 为 `2fcde2f`（3.2.0 之后）。已创建并切换到 `dev`，把 AGENTS.md / docs 规范提交为 `0171f26`，解决与 3.2 版 AGENTS 的冲突后 rebase 到 upstream/main，现 dev 为 `bd69db0`（领先 upstream 1）。本地 main 已快进到 `2fcde2f`（与 upstream 一致）。2026-12-21 11:13 代理恢复后已成功推送：`origin/main` = `2fcde2f`，`origin/dev` = `882aba2`，本地与远端一致。
- 上游 `qier222/YesPlayMusic` 已发布 **3.2.0**（2026-12-19），相对用户 fork 有大量更新（Go/MyGo 原生界面、文件夹浏览、艺人头像卡片、歌词字体/独立歌词源/译文显示、播放链接过期续签、播放控制权限等）。插件 API 破坏性变化：3.2.0 起 Artists 页只调用 `followedArtists`，不再请求 `library({kind:'artists'})`；Follow 按钮还需 `followArtist`。`ypm-plugin-webdav-publish` 目前未实现这两个接口，升级 3.2 后艺人页会为空（播放不受影响）；`ypm-plugin-lingaiyuelx` 的 `plugin.json` 已声明 `minAppVersion: 3.2.0` 且无艺人导航。

## AI 文档与路径规范（2026-12-21 用户要求）

- AI 行为统一由根目录 `AGENTS.md` / `AGENTS.zh-CN.md` 规范，两份必须同步。
- AI 产出的人工可读文档统一放在根目录 `docs/` 下，按功能分目录：`plans/`、`tasks/`、`prototypes/`、`research/`、`decisions/`；文件名 `YYYY-MM-DD-<short-topic>.md`。这些目录已创建并带 `.gitkeep`。
- 不在根目录或源码目录散落 AI 规划类 Markdown。
- 未经用户明确授权，不得自行创建提交或推送；迭代期间改动保留在工作区，等用户授权后再提交。
- 所有 AI 工具统一使用 `docs/memory/` 作为记忆目录；根目录 `.workbuddy-ai/` 是指向 `docs/` 的目录联接，使平台工具仍可通过 `.workbuddy-ai/memory/` 访问同一份记忆，不作为人工文档目录。

## 插件目录整理（2026-12-21）

- 已删除工作区冗余目录 `D:/WorkSpace/Project-demo/yesplaymusic.123pan`（旧 v0.1.2 开发副本）。
- 保留 `D:/WorkSpace/Project-demo/ypm-plugin-webdav-publish` 作为唯一开发/发布目录（v0.1.3，插件 ID `yesplaymusic.123pan`）。
- `test/` 和 `tools/` 已从旧目录迁入发布仓库，当前为未跟踪文件（未提交）；其中含账号信息的 `test/_verify-data/` 缓存（42MB）未保留，可重新生成。
- 实际安装目录 `%APPDATA%\YesPlayMusic\plugins\yesplaymusic.123pan\` 是普通复制，内容与发布版一致，不受工作区删除影响；如需边改边生效，可改为指向发布仓库的软链接。
