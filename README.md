# Berth templates

English | [简体中文](README.zh-CN.md)

App templates for [Berth](https://github.com/evumi/berth), kept outside the panel binary. Each
template is `templates/<id>.yaml`, in the same format as Berth's embedded
`internal/panel/templates/catalog/*.yaml` (compose templates, `databases` with `env_prefix` and
`bind`, `variables`, `rollouts`).

| id | App | Databases and storage |
|---|---|---|
| `activepieces` | [Activepieces](https://www.activepieces.com) Open-source no-code workflow automation with a flow builder, webhooks and hundreds of integrations | Managed PostgreSQL (session pool) and Redis; no volume |
| `actual-budget` | [Actual Budget](https://actualbudget.org) Local-first personal finance and budgeting app; this is its sync server | none; 1 volume |
| `affine` | [AFFiNE](https://affine.pro) Block-based workspace that combines docs, whiteboards and databases | Managed Redis, bundled postgres container; 3 volumes |
| `anythingllm` | [AnythingLLM](https://github.com/Mintplex-Labs/anything-llm) Chat workspace over your own documents, with built-in retrieval (RAG) | none; 1 volume |
| `appsmith` | [Appsmith](https://www.appsmith.com) Low-code platform for building internal tools, dashboards and admin panels on top of databases and APIs (Community Edition) | none; 1 volume |
| `audiobookshelf` | [Audiobookshelf](https://www.audiobookshelf.org) Audiobook and podcast server with a web player and mobile apps | none; 3 volumes |
| `authentik` | [authentik](https://goauthentik.io) Identity provider and single sign-on (OIDC, SAML, LDAP, proxy) with a web admin interface | Managed PostgreSQL (session pool); 2 volumes |
| `bookstack` | [BookStack](https://www.bookstackapp.com) Wiki and documentation platform organised as shelves, books, chapters and pages | Managed MySQL; 2 volumes |
| `calcom` | [Cal.com](https://cal.com) Scheduling and booking pages (open source Calendly alternative) | Managed PostgreSQL (session pool); no volume |
| `casdoor` | [Casdoor](https://casdoor.org) Identity and access management with single sign-on (OAuth 2.0, OIDC, SAML, CAS, LDAP) | none; 1 volume |
| `changedetection` | [changedetection.io](https://github.com/dgtlmoon/changedetection.io) Website change monitor with alerts | none; 1 volume |
| `chatwoot` | [Chatwoot](https://www.chatwoot.com) Open-source customer support inbox for live chat, email and social channels (Community Edition) | Managed Redis, bundled postgres container; 2 volumes |
| `cloudreve` | [Cloudreve](https://cloudreve.org) Self-hosted file manager and cloud drive with sharing, WebDAV, previews and multiple storage back ends | none; 1 volume |
| `code-server` | [code-server](https://github.com/coder/code-server) VS Code in the browser, with an editor, extensions and a terminal that runs inside the container | none; 1 volume |
| `directus` | [Directus](https://directus.io) Open-source headless CMS and data platform that wraps a SQL database with an instant REST and GraphQL API and an admin app | Managed PostgreSQL (session pool) and Redis; 1 volume |
| `docker-registry` | [Docker Registry](https://distribution.github.io/distribution/) Private container image registry (CNCF Distribution v3) | none; 1 volume |
| `docmost` | [Docmost](https://docmost.com) Collaborative wiki and documentation tool with spaces, real-time editing and comments | Managed PostgreSQL (session pool) and Redis; 1 volume |
| `docuseal` | [DocuSeal](https://www.docuseal.com) Open-source document signing | Managed PostgreSQL (session pool); 1 volume |
| `drawio` | [draw.io](https://github.com/jgraph/drawio) Diagram editor (flowcharts, UML, network and architecture diagrams) served by the official draw.io image | none; no volume |
| `etherpad` | [Etherpad](https://etherpad.org) Etherpad, a real-time collaborative text editor | Managed PostgreSQL (session pool); no volume |
| `excalidraw` | [Excalidraw](https://github.com/excalidraw/excalidraw) Virtual whiteboard for hand-drawn style diagrams, served as a static web app | none; no volume |
| `firefly-iii` | [Firefly III](https://www.firefly-iii.org) Personal finance manager for accounts, budgets, bills and reports | Managed PostgreSQL (session pool); 1 volume |
| `flowise` | [Flowise](https://github.com/FlowiseAI/Flowise) Visual builder for LLM agents and chat flows | none; 1 volume |
| `forgejo` | [Forgejo](https://forgejo.org) Forgejo, the community-governed self-hosted Git forge: repositories, pull requests, issues, packages, Actions settings and a web UI | Managed PostgreSQL (session pool); 1 volume |
| `freshrss` | [FreshRSS](https://freshrss.org) Self-hosted RSS and Atom feed reader with a web interface and a Google Reader compatible API for mobile apps | none; 2 volumes |
| `ghost` | [Ghost](https://ghost.org) Ghost publishing platform for blogs, newsletters and memberships | Managed MySQL; 1 volume |
| `gitea` | [Gitea](https://about.gitea.com) Self-hosted Git service with repositories, pull requests, issues, packages and a web UI | Managed PostgreSQL (session pool); 1 volume |
| `glitchtip` | [GlitchTip](https://glitchtip.com) Open-source, Sentry-compatible error tracking | Managed PostgreSQL (session pool) and Redis; no volume |
| `gotify` | [Gotify](https://gotify.net) Self-hosted push notification server with a web app, a REST API and a live WebSocket stream | none; 1 volume |
| `grafana` | [Grafana](https://grafana.com/oss/grafana/) Dashboards and alerting for metrics, logs and other data sources (open-source edition) | none; 1 volume |
| `healthchecks` | [Healthchecks](https://healthchecks.io) Cron job and scheduled task monitoring | Managed PostgreSQL (session pool); no volume |
| `hedgedoc` | [HedgeDoc](https://hedgedoc.org) HedgeDoc, a collaborative real-time Markdown editor (stable 1.x line) | Managed PostgreSQL (session pool); 1 volume |
| `homarr` | [Homarr](https://homarr.dev) Customisable dashboard for your services, with boards, widgets and integrations | none; 1 volume |
| `homepage` | [Homepage](https://gethomepage.dev) Customisable start page with service tiles, bookmarks and widgets, configured by YAML files kept in the volume (settings.yaml, services.yaml, bookmarks.yaml, widgets.yaml) | none; 1 volume |
| `hoppscotch` | [Hoppscotch](https://hoppscotch.io) Open-source API client (REST, GraphQL, WebSocket, SSE) with team workspaces | Managed PostgreSQL (session pool); no volume |
| `immich` | [Immich](https://immich.app) Self-hosted photo and video library with mobile backup, face recognition and smart (CLIP) search | Managed Redis, bundled postgres container; 3 volumes |
| `infisical` | [Infisical](https://infisical.com) Open-source secrets manager for teams, with projects, environments, access control and audit logs | Managed PostgreSQL (session pool) and Redis; no volume |
| `it-tools` | [IT-Tools](https://github.com/CorentinTh/it-tools) A collection of handy developer and IT utilities (encoders, hashes, converters, generators, network calculators) in one web page | none; no volume |
| `jellyfin` | [Jellyfin](https://jellyfin.org) Media server for movies, shows, music and photos with a web player and apps | none; 3 volumes |
| `jupyterlab` | [JupyterLab](https://jupyter.org) JupyterLab for a single user, from the official Jupyter Docker Stacks minimal-notebook image (Python, the classic notebook and a terminal) | none; 1 volume |
| `kanboard` | [Kanboard](https://kanboard.org) Kanban project management | none; 2 volumes |
| `keycloak` | [Keycloak](https://www.keycloak.org) Identity and access management with single sign-on, OpenID Connect, OAuth 2.0 and SAML | Managed PostgreSQL (session pool); 1 volume |
| `librechat` | [LibreChat](https://github.com/danny-avila/LibreChat) Self-hosted ChatGPT-style chat UI for many model providers, with agents, presets and multi-user sign-in | Managed MongoDB, bundled meilisearch container; 3 volumes |
| `linkding` | [linkding](https://github.com/sissbruecker/linkding) Self-hosted bookmark manager with tags, search, page archives and a REST API | none; 1 volume |
| `linkwarden` | [Linkwarden](https://linkwarden.app) Bookmark manager that saves each link with a screenshot, PDF and readable copy so pages survive link rot | Managed PostgreSQL (session pool); 1 volume |
| `listmonk` | [listmonk](https://listmonk.app) Self-hosted newsletter and mailing list manager with a web console, campaigns, templates and analytics | Managed PostgreSQL (session pool); 1 volume |
| `litellm` | [LiteLLM Proxy](https://github.com/BerriAI/litellm) OpenAI-format gateway in front of 100+ model providers, with virtual keys, budgets and spend tracking | Managed PostgreSQL (session pool); no volume |
| `magpie` | [yetone/magpie](https://github.com/yetone/magpie) AI gateway and console | none |
| `mailpit` | [Mailpit](https://mailpit.axllent.org) Email testing tool with a web inbox, a REST API and an SMTP sink that catches every message and delivers none | none; 1 volume |
| `matomo` | [Matomo](https://matomo.org) Matomo web analytics | Managed MySQL; 1 volume |
| `mattermost` | [Mattermost](https://mattermost.com) Team chat with channels, threads, file sharing and integrations (Team Edition, open source) | Managed PostgreSQL (session pool); 4 volumes |
| `mealie` | [Mealie](https://mealie.io) Self-hosted recipe manager and meal planner | Managed PostgreSQL (session pool); 1 volume |
| `mediawiki` | [MediaWiki](https://www.mediawiki.org) MediaWiki, the wiki engine behind Wikipedia (1.47) | Managed MySQL; 2 volumes |
| `meilisearch` | [Meilisearch](https://www.meilisearch.com) Typo-tolerant full-text search engine with a REST API (needs a 3 GB memory limit on Berth volumes) | none; 1 volume |
| `metabase` | [Metabase](https://www.metabase.com) Open-source business intelligence and dashboards | Managed PostgreSQL (session pool); no volume |
| `miniflux` | [Miniflux](https://miniflux.app) Minimalist, fast self-hosted RSS and Atom feed reader with a REST API and Fever / Google Reader compatible clients | Managed PostgreSQL (session pool); no volume |
| `n8n` | [n8n](https://n8n.io) Workflow automation with a visual editor, webhooks and hundreds of integrations | Managed PostgreSQL (session pool); 1 volume |
| `navidrome` | [Navidrome](https://www.navidrome.org) Music streaming server with a web player and Subsonic-compatible apps | none; 2 volumes |
| `new-api` | [New API](https://github.com/QuantumNous/new-api) Unified AI gateway and asset management console with OpenAI-compatible APIs, channels, tokens, quotas and billing | none; 1 volume |
| `nextcloud` | [Nextcloud](https://nextcloud.com) Self-hosted file sync and share platform with WebDAV, calendar, contacts and an app store | Managed PostgreSQL (session pool) and Redis; 1 volume |
| `nocodb` | [NocoDB](https://nocodb.com) Open-source Airtable alternative - a spreadsheet-style interface over your data | Managed PostgreSQL (session pool); 1 volume |
| `node-red` | [Node-RED](https://nodered.org) Flow-based programming editor for wiring APIs, devices and services together | none; 1 volume |
| `ntfy` | [ntfy](https://ntfy.sh) Simple HTTP-based push notification server | none; 1 volume |
| `odoo` | [Odoo](https://www.odoo.com) Odoo Community, the open-source business suite (CRM, sales, accounting, inventory and more apps you install from the Apps menu) | Managed PostgreSQL (session pool); 1 volume |
| `open-webui` | [Open WebUI](https://github.com/open-webui/open-webui) Self-hosted chat interface for OpenAI-compatible APIs | none; 1 volume |
| `openobserve` | [OpenObserve](https://openobserve.ai) Observability platform for logs, metrics and traces with OTLP over HTTP and gRPC (gRPC for services in the same project) | none; 1 volume |
| `outline` | [Outline](https://www.getoutline.com) Team knowledge base and wiki with real-time collaborative editing | Managed PostgreSQL (session pool) and Redis; 1 volume |
| `paperless-ngx` | [Paperless-ngx](https://docs.paperless-ngx.com) Document management system that scans, OCRs, tags and archives your documents | Managed PostgreSQL (session pool) and Redis; 3 volumes |
| `photoprism` | [PhotoPrism](https://www.photoprism.app) Photo library with automatic indexing, search and maps | none; 2 volumes |
| `planka` | [Planka](https://planka.app) Kanban boards for teams, with real-time updates | Managed PostgreSQL (session pool); 1 volume |
| `plausible` | [Plausible Analytics](https://plausible.io) Privacy-friendly, cookie-free web analytics (Community Edition) | Managed PostgreSQL (session pool), bundled clickhouse container; 2 volumes |
| `pocket-id` | [Pocket ID](https://pocket-id.org) Passkey-only OpenID Connect provider with no passwords | none; 1 volume |
| `pocketbase` | [PocketBase](https://pocketbase.io) Open-source backend in one process - SQLite database, auth, file storage, realtime API and an admin dashboard | none; 1 volume |
| `privatebin` | [PrivateBin](https://privatebin.info) PrivateBin, a zero-knowledge pastebin | none; 1 volume |
| `qdrant` | [Qdrant](https://qdrant.tech) Qdrant vector database with a REST API (over HTTPS) for similarity search | none; 1 volume |
| `redmine` | [Redmine](https://www.redmine.org) Redmine, the project management and issue tracking web app (7.0) | Managed PostgreSQL (session pool); 1 volume |
| `rocketchat` | [Rocket.Chat](https://rocket.chat) Team chat with channels, direct messages, threads, file sharing and a REST/real-time API | Managed MongoDB; no volume |
| `rsshub` | [RSSHub](https://github.com/DIYgod/RSSHub) Turns sites without a feed into RSS/Atom feeds with thousands of ready-made routes (open /, then build feed URLs such as /github/issue/DIYgod/RSSHub) | none; no volume |
| `searxng` | [SearXNG](https://docs.searxng.org) Privacy-respecting metasearch engine that queries many search engines for you and shows combined results without tracking | none; 1 volume |
| `shlink` | [Shlink](https://shlink.io) Shlink, a self-hosted URL shortener with visit statistics | Managed PostgreSQL (session pool); no volume |
| `siyuan` | [SiYuan](https://b3log.org/siyuan) Privacy-first block-based note-taking and knowledge base (SiYuan, 思源笔记) served as a web app | none; 1 volume |
| `sluice` | [evumi/sluice](https://github.com/evumi/sluice) metered AI API gateway and console | Managed PostgreSQL `DATABASE` and Redis, each new or existing |
| `stirling-pdf` | [Stirling PDF](https://github.com/Stirling-Tools/Stirling-PDF) Web toolkit for PDFs - merge, split, rotate, compress, convert images, sign, redact and more | none; 2 volumes |
| `sub2api` | [Wei-Shaw/sub2api](https://github.com/Wei-Shaw/sub2api) AI API subscription relay | Managed PostgreSQL `DATABASE` (session pool) and Redis `REDIS`, each new or existing |
| `triliumnext` | [Trilium Notes](https://github.com/TriliumNext/Trilium) Hierarchical note-taking application with rich text, code and diagram notes, a web app and desktop and mobile sync | none; 1 volume |
| `twenty` | [Twenty](https://twenty.com) Open-source CRM for people, companies, deals and tasks | Managed PostgreSQL (session pool) and Redis; 1 volume |
| `typesense` | [Typesense](https://typesense.org) Fast typo-tolerant search engine with an HTTP API | none; 1 volume |
| `umami` | [Umami](https://umami.is) Simple, privacy-friendly web analytics | Managed PostgreSQL (session pool); no volume |
| `verdaccio` | [Verdaccio](https://verdaccio.org) Private npm registry and caching proxy for npmjs | none; 1 volume |
| `vikunja` | [Vikunja](https://vikunja.io) To-do and project management with lists, kanban, gantt and table views | none; 1 volume |
| `wallabag` | [wallabag](https://wallabag.org) Read-it-later service that saves the readable content of web pages | Managed PostgreSQL (session pool); 2 volumes |
| `wikijs` | [Wiki.js](https://js.wiki) Wiki with a visual and Markdown editor, page history, search and permissions | Managed PostgreSQL (session pool); 1 volume |
| `windmill` | [Windmill](https://www.windmill.dev) Workflow and script engine: write scripts in TypeScript, Python, Go, Bash, SQL and more, chain them into flows and run them from a web UI, schedules or webhooks | Managed PostgreSQL (session pool); no volume |
| `wordpress` | [WordPress](https://wordpress.org) The WordPress publishing platform and CMS | Managed MySQL; 1 volume |
| `zitadel` | [ZITADEL](https://zitadel.com) Identity platform with single sign-on, OIDC, OAuth 2.0, SAML, passkeys and a management API | Managed PostgreSQL (session pool); no volume |

Sluice uses managed PostgreSQL through Berth’s transaction pool and Redis. Its `/data` volume holds only console-installed upgrades, the usage spill used while the database is unreachable and temporary uploads, all safe to share between the old and new copy, so deployments are blue-green without downtime. Existing libSQL installations require a separate data migration; updating the catalog does not convert their database.

Sub2API uses managed PostgreSQL with `pool_mode: session` and managed Redis. Both can be
created new or bound to an existing database. Existing PostgreSQL must already have session
pooling saved **and deployed** before binding; the installer verifies its serving proxies and
does not change a shared service's pool mode. Bound PostgreSQL gets an isolated database and
role. The app maps `DATABASE_NAME` to `DATABASE_DBNAME` at startup so both installation modes
use the correct database, and limits its pool to 20 open / 5 idle connections.

This requires Berth's PostgreSQL session-pooling support.
Sub2API's lib/pq driver and session advisory locks must not use transaction pooling. A database
restart or primary switch can disconnect sessions; the application must reconnect and reacquire
locks. Catalog updates do not modify existing services or convert a previous ordinary PostgreSQL
image service into a managed database.

The app retries failed startup up to three times inside the same container, preserving its
published port during initial migrations. Stop signals are forwarded, permanent failure
remains an error, and readiness still requires a real successful `/health` response.

## Validate

Templates are checked by Berth itself: `scripts/validate.sh` copies
`validate/external_catalog_test.go` into the Berth checkout's test package for one `go test` run
through a `-overlay` file (the checkout is never written to).
It loads every template with Berth's loader and installs it into an in-memory store: with new
databases, and with every bindable database bound to an existing one in the project. It also
checks that the built `catalog.json` loads into exactly the same templates. The catalog is built
into a temporary directory unless `BERTH_DIST_DIR` is set (CI sets it to `dist`).

```bash
scripts/validate.sh ../berth
```

## Publish

`go run ./cmd/build -o dist` writes `dist/catalog.json` (deterministic, no timestamps) and its
digest. On every push to `main` that validates, CI uploads it to R2 the same way Berth publishes
releases:

- `<R2_PUBLIC_URL>/<prefix>/v1/catalog/<sha256>.json`: immutable, content addressed.
- `<R2_PUBLIC_URL>/<prefix>/v1/latest.json`: `no-store` pointer
  `{schema, sha256, size, path, commit, published_at}`, written last.

`catalog.json` is `{"schema": 1, "templates": [...]}`. Each entry is its YAML template converted to
JSON with the same keys, so a reader decodes it with yaml.v3 into Berth's `templates.Template`
and runs the same validation as the embedded catalog.

CI runs as one job on GitHub-hosted Ubuntu runners (`ubuntu-24.04`), so the uploaded catalog
is the one that job validated. CI settings: variables `R2_ACCOUNT_ID`, `R2_BUCKET`,
`R2_PUBLIC_URL` (HTTPS custom domain), optional `R2_PREFIX` (default `berth-templates`) and
`BERTH_REF` (default `main`); secrets `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, and optional
`BERTH_READ_TOKEN` (only needed when validating against a private `evumi/berth` repository).

## Adding a template

- Pin images by digest (`repo@sha256:...`) with the version in a comment; never a floating tag.
- Every variable needs English and Chinese descriptions.
- An app reads a bound database's values from `<env_prefix>_HOST`, `_PORT`, `_USER`, `_PASSWORD`,
  `_NAME`, `_URL` (Redis also `_DB`) at runtime; `${...}` in compose is empty for a bound
  database. Choose the prefix so these are the names the app reads, or map them when the
  process starts.
- For a new database the split fields must still reach the linked service under those names:
  `environment` needs keys literally named `<env_prefix>_HOST`, `_PORT` and `_PASSWORD` (always
  for mysql and mongodb; for postgres and redis whenever the compose references them).
  `${<env_prefix>_URL}` may feed any variable name. In one sentence: with `env_prefix: PG`, the
  linked service's own `environment` must contain `PG_HOST: ${PG_HOST}` (and `PG_PORT`,
  `PG_PASSWORD`); `DB_HOST: ${PG_HOST}` alone is not enough, because Berth injects a database's
  values by those literal names. The MongoDB URL has no database name: build
  your own URI when the app should not use `test`.
- A `rollouts` entry needs a `strategy` (`recreate` for anything with a volume or start-up
  migrations); `health_path` alone is rejected. Every service needs a port (`ports` or `expose`).
- Volumes cannot be mounted under system directories such as `/etc` or `/usr`. A new volume takes
  the owner of its mount path in the image, so for a non-root image mount it at a directory that
  exists in the image and belongs to that user. Two services never share a volume.
- An app is deployed at the same moment as its databases, and a database's hostname does not
  resolve until it is up: wait for it in the command when the image allows a wrapper.
- Berth sets `PORT` to the service's port, sends the health probe with the node address as
  `Host`, and appends the real client address to `X-Forwarded-For` (trust the rightmost entry).
- Validate one template with `scripts/validate.sh ../berth <id> [<id> ...]`: the whole catalog is
  still loaded and built, but the per-template checks run only for the named ids. Without ids every
  template is checked, as CI does. Runs are independent, so several can run at once against one
  Berth checkout. `BERTH_TEMPLATES_DIR=<dir>` validates another directory of templates.
- Run `scripts/validate.sh` before opening a pull request, and deploy the template on a real
  panel: validation does not start a container.

## License

Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
