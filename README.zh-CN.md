# Berth 模版

[English](README.md) | 简体中文

[Berth](https://github.com/evumi/berth) 的应用模版，独立于面板二进制维护。每个模版是
`templates/<id>.yaml`，格式与 Berth 内置的 `internal/panel/templates/catalog/*.yaml` 相同（compose
模版、带 `env_prefix` 和 `bind` 的 `databases`、`variables`、`rollouts`）。

| id | 应用 | 数据库与存储 |
|---|---|---|
| `activepieces` | [Activepieces](https://www.activepieces.com) 开源无代码工作流自动化，提供流程编辑器、Webhook 和数百种集成 | 托管 PostgreSQL（会话池） 和 Redis；无数据卷 |
| `actual-budget` | [Actual Budget](https://actualbudget.org) 本地优先的个人财务与预算应用，此处运行的是它的同步服务器 | 无；1 个数据卷 |
| `affine` | [AFFiNE](https://affine.pro) 将文档、白板和数据库融为一体的块式工作空间 | 托管 Redis，自带 postgres 容器；3 个数据卷 |
| `anythingllm` | [AnythingLLM](https://github.com/Mintplex-Labs/anything-llm) 基于你自己文档的对话工作区，内置检索增强（RAG） | 无；1 个数据卷 |
| `appsmith` | [Appsmith](https://www.appsmith.com) 低代码平台（社区版），在数据库和 API 之上搭建内部工具、仪表盘和管理后台 | 无；1 个数据卷 |
| `audiobookshelf` | [Audiobookshelf](https://www.audiobookshelf.org) 有声书与播客服务器，带网页播放器和手机客户端 | 无；3 个数据卷 |
| `authentik` | [authentik](https://goauthentik.io) 身份提供方与单点登录平台（OIDC、SAML、LDAP、反向代理），带网页管理界面 | 托管 PostgreSQL（会话池）；2 个数据卷 |
| `bookstack` | [BookStack](https://www.bookstackapp.com) 按书架、书籍、章节和页面组织的 Wiki 与文档平台 | 托管 MySQL；2 个数据卷 |
| `calcom` | [Cal.com](https://cal.com) 日程安排与预约页面（开源的 Calendly 替代品） | 托管 PostgreSQL（会话池）；无数据卷 |
| `casdoor` | [Casdoor](https://casdoor.org) 身份与访问管理服务，支持单点登录（OAuth 2.0、OIDC、SAML、CAS、LDAP） | 无；1 个数据卷 |
| `changedetection` | [changedetection.io](https://github.com/dgtlmoon/changedetection.io) 网页变化监控与提醒工具 | 无；1 个数据卷 |
| `chatwoot` | [Chatwoot](https://www.chatwoot.com) 开源客服收件箱，支持网页在线聊天、邮件和社交渠道（社区版） | 托管 Redis，自带 postgres 容器；2 个数据卷 |
| `cloudreve` | [Cloudreve](https://cloudreve.org) 自托管网盘与文件管理器，支持分享、WebDAV、在线预览和多种存储后端 | 无；1 个数据卷 |
| `code-server` | [code-server](https://github.com/coder/code-server) 浏览器里的 VS Code，带编辑器、扩展市场和运行在容器内的终端 | 无；1 个数据卷 |
| `directus` | [Directus](https://directus.io) 开源的无头 CMS 和数据平台，为 SQL 数据库即时提供 REST、GraphQL 接口和管理后台 | 托管 PostgreSQL（会话池） 和 Redis；1 个数据卷 |
| `docker-registry` | [Docker Registry](https://distribution.github.io/distribution/) 私有容器镜像仓库（CNCF Distribution v3），镜像保存在存储卷里 | 无；1 个数据卷 |
| `docmost` | [Docmost](https://docmost.com) 协作式 Wiki 与文档工具，支持空间、实时协同编辑和评论 | 托管 PostgreSQL（会话池） 和 Redis；1 个数据卷 |
| `docuseal` | [DocuSeal](https://www.docuseal.com) 开源电子签约，可制作可填写的 PDF 模板，发送签署并保存已签文件 | 托管 PostgreSQL（会话池）；1 个数据卷 |
| `drawio` | [draw.io](https://github.com/jgraph/drawio) 图表编辑器（流程图、UML、网络与架构图），由官方 draw.io 镜像提供 | 无；无数据卷 |
| `etherpad` | [Etherpad](https://etherpad.org) Etherpad，多人实时协作的文本编辑器 | 托管 PostgreSQL（会话池）；无数据卷 |
| `excalidraw` | [Excalidraw](https://github.com/excalidraw/excalidraw) 手绘风格的虚拟白板，以静态网页形式提供 | 无；无数据卷 |
| `firefly-iii` | [Firefly III](https://www.firefly-iii.org) 个人财务管理，支持账户、预算、账单和报表 | 托管 PostgreSQL（会话池）；1 个数据卷 |
| `flowise` | [Flowise](https://github.com/FlowiseAI/Flowise) 可视化的 LLM 智能体与对话流程构建工具 | 无；1 个数据卷 |
| `forgejo` | [Forgejo](https://forgejo.org) Forgejo，由社区治理的自托管 Git 代码平台，提供代码仓库、合并请求、议题、软件包和 Web 界面 | 托管 PostgreSQL（会话池）；1 个数据卷 |
| `freshrss` | [FreshRSS](https://freshrss.org) 自托管的 RSS / Atom 订阅阅读器，带 Web 界面，并提供兼容 Google Reader 的 API 供手机客户端使用 | 无；2 个数据卷 |
| `ghost` | [Ghost](https://ghost.org) Ghost 博客、邮件订阅与会员发布平台 | 托管 MySQL；1 个数据卷 |
| `gitea` | [Gitea](https://about.gitea.com) 自托管 Git 服务，提供代码仓库、合并请求、议题、软件包和 Web 界面 | 托管 PostgreSQL（会话池）；1 个数据卷 |
| `glitchtip` | [GlitchTip](https://glitchtip.com) 开源、兼容 Sentry 的错误追踪服务 | 托管 PostgreSQL（会话池） 和 Redis；无数据卷 |
| `gotify` | [Gotify](https://gotify.net) 自托管的推送通知服务，提供网页端、REST API 和实时 WebSocket 消息流 | 无；1 个数据卷 |
| `grafana` | [Grafana](https://grafana.com/oss/grafana/) 指标、日志等数据的看板与告警工具（开源版） | 无；1 个数据卷 |
| `healthchecks` | [Healthchecks](https://healthchecks.io) 定时任务（cron）监控 | 托管 PostgreSQL（会话池）；无数据卷 |
| `hedgedoc` | [HedgeDoc](https://hedgedoc.org) HedgeDoc，支持多人实时协作的 Markdown 编辑器（稳定的 1.x 版本） | 托管 PostgreSQL（会话池）；1 个数据卷 |
| `homarr` | [Homarr](https://homarr.dev) 可自定义的服务导航面板，支持看板、小组件和各类集成 | 无；1 个数据卷 |
| `homepage` | [Homepage](https://gethomepage.dev) 可自定义的起始页，提供服务入口、书签和小组件，由数据卷中的 YAML 文件配置（settings.yaml、services.yaml、bookmarks.yaml、widgets.yaml） | 无；1 个数据卷 |
| `hoppscotch` | [Hoppscotch](https://hoppscotch.io) 开源 API 调试工具（REST、GraphQL、WebSocket、SSE），支持团队工作区 | 托管 PostgreSQL（会话池）；无数据卷 |
| `immich` | [Immich](https://immich.app) 自托管的照片和视频库，支持手机自动备份、人脸识别和智能（CLIP）搜索 | 托管 Redis，自带 postgres 容器；3 个数据卷 |
| `infisical` | [Infisical](https://infisical.com) 面向团队的开源机密管理服务，支持项目、环境、访问控制和审计日志 | 托管 PostgreSQL（会话池） 和 Redis；无数据卷 |
| `it-tools` | [IT-Tools](https://github.com/CorentinTh/it-tools) 开发者和运维常用的小工具合集（编码解码、哈希、格式转换、生成器、网络计算等），集中在一个网页里 | 无；无数据卷 |
| `jellyfin` | [Jellyfin](https://jellyfin.org) 影音媒体服务器，管理电影、剧集、音乐和照片，带网页播放器和客户端应用 | 无；3 个数据卷 |
| `jupyterlab` | [JupyterLab](https://jupyter.org) 面向单个用户的 JupyterLab，使用 Jupyter Docker Stacks 官方 minimal-notebook 镜像 （含 Python、经典 Notebook 和终端） | 无；1 个数据卷 |
| `kanboard` | [Kanboard](https://kanboard.org) 看板式项目管理 | 无；2 个数据卷 |
| `keycloak` | [Keycloak](https://www.keycloak.org) 身份与访问管理服务，支持单点登录、OpenID Connect、OAuth 2.0 和 SAML | 托管 PostgreSQL（会话池）；1 个数据卷 |
| `librechat` | [LibreChat](https://github.com/danny-avila/LibreChat) 自托管的类 ChatGPT 聊天界面，支持多家模型服务商，带 agent、预设和多用户登录 | 托管 MongoDB，自带 meilisearch 容器；3 个数据卷 |
| `linkding` | [linkding](https://github.com/sissbruecker/linkding) 自托管书签管理器，支持标签、搜索、网页存档和 REST API | 无；1 个数据卷 |
| `linkwarden` | [Linkwarden](https://linkwarden.app) 书签管理器，为每个链接保存截图、PDF 和可读版本，防止网页失效 | 托管 PostgreSQL（会话池）；1 个数据卷 |
| `listmonk` | [listmonk](https://listmonk.app) 自托管的邮件订阅和新闻通讯管理工具，带管理后台、群发活动、模板和统计 | 托管 PostgreSQL（会话池）；1 个数据卷 |
| `litellm` | [LiteLLM Proxy](https://github.com/BerriAI/litellm) 兼容 OpenAI 格式的统一网关，对接 100 多家模型服务商，支持虚拟密钥、预算和用量统计 | 托管 PostgreSQL（会话池）；无数据卷 |
| `magpie` | [yetone/magpie](https://github.com/yetone/magpie) AI 网关与控制台 | 无 |
| `mailpit` | [Mailpit](https://mailpit.axllent.org) 邮件测试工具，带网页收件箱、REST API 和 SMTP 接收端：收下所有邮件但不会真正投递 | 无；1 个数据卷 |
| `matomo` | [Matomo](https://matomo.org) Matomo 网站分析 | 托管 MySQL；1 个数据卷 |
| `mattermost` | [Mattermost](https://mattermost.com) 团队聊天工具（开源 Team Edition），支持频道、讨论串、文件共享和集成 | 托管 PostgreSQL（会话池）；4 个数据卷 |
| `mealie` | [Mealie](https://mealie.io) 自托管的菜谱管理与膳食计划工具 | 托管 PostgreSQL（会话池）；1 个数据卷 |
| `mediawiki` | [MediaWiki](https://www.mediawiki.org) MediaWiki，维基百科所用的维基引擎（1.47） | 托管 MySQL；2 个数据卷 |
| `meilisearch` | [Meilisearch](https://www.meilisearch.com) 容错全文搜索引擎，提供 REST API（在 Berth 数据卷上需要 3 GB 内存上限） | 无；1 个数据卷 |
| `metabase` | [Metabase](https://www.metabase.com) 开源商业智能与数据看板工具 | 托管 PostgreSQL（会话池）；无数据卷 |
| `miniflux` | [Miniflux](https://miniflux.app) 极简、快速的自托管 RSS / Atom 订阅阅读器，提供 REST API，并兼容 Fever / Google Reader 客户端 | 托管 PostgreSQL（会话池）；无数据卷 |
| `n8n` | [n8n](https://n8n.io) 可视化工作流自动化，支持 Webhook 和数百种集成 | 托管 PostgreSQL（会话池）；1 个数据卷 |
| `navidrome` | [Navidrome](https://www.navidrome.org) 音乐流媒体服务器，带网页播放器并兼容 Subsonic 客户端 | 无；2 个数据卷 |
| `new-api` | [New API](https://github.com/QuantumNous/new-api) 统一的 AI 网关与资产管理平台，提供兼容 OpenAI 的接口、渠道、令牌、额度和计费 | 无；1 个数据卷 |
| `nextcloud` | [Nextcloud](https://nextcloud.com) 自托管的文件同步与分享平台，支持 WebDAV、日历、通讯录和应用商店 | 托管 PostgreSQL（会话池） 和 Redis；1 个数据卷 |
| `nocodb` | [NocoDB](https://nocodb.com) 开源的 Airtable 替代品，用类似电子表格的界面管理数据 | 托管 PostgreSQL（会话池）；1 个数据卷 |
| `node-red` | [Node-RED](https://nodered.org) 基于流程的可视化编程工具，用来连接 API、设备和各种服务 | 无；1 个数据卷 |
| `ntfy` | [ntfy](https://ntfy.sh) 基于 HTTP 的简单推送通知服务 | 无；1 个数据卷 |
| `odoo` | [Odoo](https://www.odoo.com) Odoo 社区版，开源企业管理套件（CRM、销售、会计、库存等，应用可在“应用”菜单中安装） | 托管 PostgreSQL（会话池）；1 个数据卷 |
| `open-webui` | [Open WebUI](https://github.com/open-webui/open-webui) 自托管的聊天界面，对接 OpenAI 兼容的 API | 无；1 个数据卷 |
| `openobserve` | [OpenObserve](https://openobserve.ai) 日志、指标和链路追踪的可观测性平台，支持 OTLP over HTTP 和 gRPC（gRPC 供同一项目里的服务使用） | 无；1 个数据卷 |
| `outline` | [Outline](https://www.getoutline.com) 团队知识库和 Wiki，支持多人实时协作编辑 | 托管 PostgreSQL（会话池） 和 Redis；1 个数据卷 |
| `paperless-ngx` | [Paperless-ngx](https://docs.paperless-ngx.com) 文档管理系统，可扫描、OCR、打标签并归档文档 | 托管 PostgreSQL（会话池） 和 Redis；3 个数据卷 |
| `photoprism` | [PhotoPrism](https://www.photoprism.app) 带自动索引、搜索和地图的照片库 | 无；2 个数据卷 |
| `planka` | [Planka](https://planka.app) 面向团队的看板工具，支持实时更新 | 托管 PostgreSQL（会话池）；1 个数据卷 |
| `plausible` | [Plausible Analytics](https://plausible.io) 注重隐私、不使用 Cookie 的网站统计（社区版） | 托管 PostgreSQL（会话池），自带 clickhouse 容器；2 个数据卷 |
| `pocket-id` | [Pocket ID](https://pocket-id.org) 仅支持通行密钥（passkey）、无需密码的 OpenID Connect 身份提供方 | 无；1 个数据卷 |
| `pocketbase` | [PocketBase](https://pocketbase.io) 单进程开源后端，内置 SQLite 数据库、用户认证、文件存储、实时 API 和管理后台 | 无；1 个数据卷 |
| `privatebin` | [PrivateBin](https://privatebin.info) PrivateBin，零知识的在线剪贴板 | 无；1 个数据卷 |
| `qdrant` | [Qdrant](https://qdrant.tech) Qdrant 向量数据库，通过 REST API（HTTPS）提供相似度搜索 | 无；1 个数据卷 |
| `redmine` | [Redmine](https://www.redmine.org) Redmine 项目管理与问题跟踪系统（7.0） | 托管 PostgreSQL（会话池）；1 个数据卷 |
| `rocketchat` | [Rocket.Chat](https://rocket.chat) 团队聊天：频道、私信、讨论串、文件分享，并提供 REST 与实时 API | 托管 MongoDB；无数据卷 |
| `rsshub` | [RSSHub](https://github.com/DIYgod/RSSHub) 把没有订阅源的网站变成 RSS/Atom 订阅，内置数千条现成路由（打开首页后按路由拼出订阅地址，如 /github/issue/DIYgod/RSSHub） | 无；无数据卷 |
| `searxng` | [SearXNG](https://docs.searxng.org) 注重隐私的元搜索引擎，替你查询多个搜索引擎并合并展示结果，不做追踪 | 无；1 个数据卷 |
| `shlink` | [Shlink](https://shlink.io) Shlink，自托管短链接服务，带访问统计 | 托管 PostgreSQL（会话池）；无数据卷 |
| `siyuan` | [SiYuan](https://b3log.org/siyuan) 注重隐私的块级笔记与知识库（思源笔记），以 Web 应用方式提供服务 | 无；1 个数据卷 |
| `sluice` | [evumi/sluice](https://github.com/evumi/sluice) 计量计费 AI API 网关与控制台 | 托管 PostgreSQL `DATABASE` 和 Redis，均可新建或绑定已有 |
| `stirling-pdf` | [Stirling PDF](https://github.com/Stirling-Tools/Stirling-PDF) PDF 网页工具箱，支持合并、拆分、旋转、压缩、图片转换、签名、涂黑等 | 无；2 个数据卷 |
| `sub2api` | [Wei-Shaw/sub2api](https://github.com/Wei-Shaw/sub2api) AI API 订阅中转 | 托管 PostgreSQL `DATABASE`（会话池）和 Redis `REDIS`，均可新建或绑定已有实例 |
| `triliumnext` | [Trilium Notes](https://github.com/TriliumNext/Trilium) 层级式笔记应用，支持富文本、代码和图表笔记，提供网页端以及桌面和移动端同步 | 无；1 个数据卷 |
| `twenty` | [Twenty](https://twenty.com) 开源 CRM，管理联系人、公司、商机和任务 | 托管 PostgreSQL（会话池） 和 Redis；1 个数据卷 |
| `typesense` | [Typesense](https://typesense.org) 快速、支持拼写容错的搜索引擎，提供 HTTP API | 无；1 个数据卷 |
| `umami` | [Umami](https://umami.is) 简洁、注重隐私的网站统计 | 托管 PostgreSQL（会话池）；无数据卷 |
| `verdaccio` | [Verdaccio](https://verdaccio.org) 私有 npm 仓库，同时可作为 npmjs 的缓存代理 | 无；1 个数据卷 |
| `vikunja` | [Vikunja](https://vikunja.io) 待办与项目管理工具，支持列表、看板、甘特图和表格视图 | 无；1 个数据卷 |
| `wallabag` | [wallabag](https://wallabag.org) 稍后阅读服务，保存网页的可读正文 | 托管 PostgreSQL（会话池）；2 个数据卷 |
| `wikijs` | [Wiki.js](https://js.wiki) 支持可视化与 Markdown 编辑、页面历史、搜索和权限管理的 Wiki | 托管 PostgreSQL（会话池）；1 个数据卷 |
| `windmill` | [Windmill](https://www.windmill.dev) 工作流与脚本引擎：用 TypeScript、Python、Go、Bash、SQL 等编写脚本，串成流程，并通过网页、定时任务或 Webhook 运行 | 托管 PostgreSQL（会话池）；无数据卷 |
| `wordpress` | [WordPress](https://wordpress.org) WordPress 内容发布平台与 CMS | 托管 MySQL；1 个数据卷 |
| `zitadel` | [ZITADEL](https://zitadel.com) 身份认证平台，支持单点登录、OIDC、OAuth 2.0、SAML、通行密钥和管理 API | 托管 PostgreSQL（会话池）；无数据卷 |

Sluice 使用 Berth 事务连接池后的托管 PostgreSQL 和 Redis。`/data` 卷只存放控制台安装的升级版本、数据库不可用时的调用记录溢出文件和上传临时文件，新旧两个实例可以同时挂载，因此部署使用蓝绿发布，不停机。已有 libSQL 实例需要单独迁移数据；更新模板目录不会自动转换数据库。

Sub2API 使用会话连接池模式（`pool_mode: session`）的托管 PostgreSQL 和托管 Redis，
两者均可新建或绑定已有实例。绑定已有 PostgreSQL 前，须先保存会话池模式并完成部署；
安装器会核验实际运行的代理，不会自动修改共享数据库的池模式。绑定 PostgreSQL 会分配
独立数据库和角色。应用启动时把 `DATABASE_NAME` 映射为 `DATABASE_DBNAME`，保证新建和
已有绑定都连接到正确数据库；应用连接池仍限制为 20 个打开连接、5 个空闲连接。

要求 Berth 已支持 PostgreSQL 会话池。
Sub2API 的 lib/pq 驱动和会话级 advisory lock 不能使用事务池。数据库重启或主库切换会
断开会话，应用须重新连接并获取锁。目录更新不修改已有服务，也不会把旧模板的普通
PostgreSQL 镜像服务自动转换为托管数据库。

应用在同一容器内最多重试启动三次，避免首次迁移超时后容器重启改变映射端口。
停止信号会转发，持续失败仍报错，就绪仍要求真实 `/health` 成功。

## 校验

模版由 Berth 自身校验：`scripts/validate.sh` 把 `validate/external_catalog_test.go` 通过
`go test -overlay` 加入 Berth 检出目录的测试包跑一次（不会写入该检出目录）。它用 Berth 的加载器读取每个模版，并安装到内存存储中：
一次全部新建数据库，一次把所有可绑定的数据库绑定到项目内已有的数据库。同时检查
构建出的 `catalog.json` 加载出的模版与 YAML 完全一致。目录默认构建到临时目录；设置
`BERTH_DIST_DIR` 可保留（CI 设为 `dist`）。

```bash
scripts/validate.sh ../berth
```

## 发布

`go run ./cmd/build -o dist` 生成 `dist/catalog.json`（确定性输出，不含时间戳）及其摘要。每次推送到
`main` 且校验通过后，CI 按 Berth 发布版本的同一方式上传到 R2：

- `<R2_PUBLIC_URL>/<prefix>/v1/catalog/<sha256>.json`：不可变，按内容寻址。
- `<R2_PUBLIC_URL>/<prefix>/v1/latest.json`：`no-store` 指针
  `{schema, sha256, size, path, commit, published_at}`，最后写入。

`catalog.json` 的结构是 `{"schema": 1, "templates": [...]}`。每一项是对应 YAML 模版按相同键转换成的
JSON，读取方用 yaml.v3 解码到 Berth 的 `templates.Template`，并执行与内置目录相同的校验。

CI 使用 GitHub 托管的 Ubuntu runner（`ubuntu-24.04`），在一个 job 内完成校验和发布，
确保上传的就是刚校验过的目录。CI 配置：变量 `R2_ACCOUNT_ID`、`R2_BUCKET`、
`R2_PUBLIC_URL`（HTTPS 自定义域名），可选 `R2_PREFIX`（默认 `berth-templates`）和
`BERTH_REF`（默认 `main`）；密钥 `R2_ACCESS_KEY_ID`、`R2_SECRET_ACCESS_KEY`，以及可选的
`BERTH_READ_TOKEN`（仅当 `evumi/berth` 为私有仓库时需要）。

## 新增模版

- 镜像按摘要固定（`repo@sha256:...`），版本写在注释里；不要使用浮动 tag。
- 每个变量都需要英文和中文描述。
- 应用在运行时从 `<env_prefix>_HOST`、`_PORT`、`_USER`、`_PASSWORD`、`_NAME`、`_URL`（Redis 另有
  `_DB`）读取绑定数据库的值；绑定已有数据库时，compose 中的 `${...}` 为空。选择前缀使这些名字正是应用
  读取的变量名，或在进程启动时做映射。
- 新建数据库时，拆分字段同样要以这些名字传给被关联的服务：`environment` 里需要有字面上名为
  `<env_prefix>_HOST`、`_PORT`、`_PASSWORD` 的键（mysql 和 mongodb 始终需要；postgres 和 redis 在
  compose 引用它们时需要）。`${<env_prefix>_URL}` 可以赋给任意变量名。一句话：`env_prefix: PG` 时，被关联服务自己的
  `environment` 必须有 `PG_HOST: ${PG_HOST}`（以及 `PG_PORT`、`PG_PASSWORD`）；只写
  `DB_HOST: ${PG_HOST}` 不够，因为 Berth 按这些字面名字注入数据库的值。MongoDB 的连接串不带数据库名，
  不希望应用使用 `test` 库时请自行拼接 URI。
- `rollouts` 的每一项都要写 `strategy`（有数据卷或启动时做迁移的用 `recreate`），只写 `health_path`
  会被拒绝。每个服务都要有端口（`ports` 或 `expose`）。
- 数据卷不能挂到 `/etc`、`/usr` 这类系统目录下。新卷会继承镜像中挂载路径的属主，所以非 root 镜像要把卷
  挂到镜像里已存在且属于该用户的目录。两个服务不会共享同一个卷。
- 应用和它的数据库同时部署，数据库启动前主机名解析不到：镜像允许包装启动命令时，请在命令里先等数据库。
- Berth 会把 `PORT` 设为服务端口；健康探测的 `Host` 是节点地址；真实客户端地址追加在
  `X-Forwarded-For` 末尾（取最右一个）。
- 只校验某个模版：`scripts/validate.sh ../berth <id> [<id> ...]`。整个目录仍会加载和构建，但逐模版的检查
  只对指定的 id 运行；不带 id 时检查全部（CI 如此）。各次运行互不影响，可以同时对同一个 Berth 检出目录
  运行多个。`BERTH_TEMPLATES_DIR=<目录>` 可校验另一个模版目录。
- 提交 PR 前运行 `scripts/validate.sh`，并在真实面板上部署一次：校验不会启动容器。

## 许可证

Apache-2.0。详见 [LICENSE](LICENSE) 和 [NOTICE](NOTICE)。
