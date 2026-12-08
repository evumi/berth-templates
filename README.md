# Berth templates

English | [简体中文](README.zh-CN.md)

App templates for [Berth](https://github.com/evumi/berth), kept outside the panel binary. Each
template is `templates/<id>.yaml`, in the same format as Berth's embedded
`internal/panel/templates/catalog/*.yaml` (compose templates, `databases` with `env_prefix` and
`bind`, `variables`, `rollouts`).

| id | App | Databases |
|---|---|---|
| `magpie` | [yetone/magpie](https://github.com/yetone/magpie) AI gateway and console | none |
| `sluice` | [evumi/sluice](https://github.com/evumi/sluice) metered AI API gateway and console | Managed PostgreSQL `DATABASE` and Redis, each new or existing |
| `sub2api` | [Wei-Shaw/sub2api](https://github.com/Wei-Shaw/sub2api) AI API subscription relay | Managed PostgreSQL `DATABASE` (session pool) and Redis `REDIS`, each new or existing |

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
`validate/external_catalog_test.go` into a Berth checkout for one `go test` run, then removes it.
It loads every template with Berth's loader and installs it into an in-memory store: with new
databases, and with every bindable database bound to an existing one in the project. It also
checks that `dist/catalog.json` loads into exactly the same templates.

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
- Run `scripts/validate.sh` before opening a pull request.

## License

Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
