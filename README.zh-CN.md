# Berth 模版

[English](README.md) | 简体中文

[Berth](https://github.com/evumi/berth) 的应用模版，独立于面板二进制维护。每个模版是
`templates/<id>.yaml`，格式与 Berth 内置的 `internal/panel/templates/catalog/*.yaml` 相同（compose
模版、带 `env_prefix` 和 `bind` 的 `databases`、`variables`、`rollouts`）。

| id | 应用 | 数据库 |
|---|---|---|
| `magpie` | [yetone/magpie](https://github.com/yetone/magpie) AI 网关与控制台 | 无 |
| `sluice` | [evumi/sluice](https://github.com/evumi/sluice) 计量计费 AI API 网关与控制台 | 托管 PostgreSQL `DATABASE` 和 Redis，均可新建或绑定已有 |
| `sub2api` | [Wei-Shaw/sub2api](https://github.com/Wei-Shaw/sub2api) AI API 订阅中转 | 托管 PostgreSQL `DATABASE`（会话池）和 Redis `REDIS`，均可新建或绑定已有实例 |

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

模版由 Berth 自身校验：`scripts/validate.sh` 把 `validate/external_catalog_test.go` 临时复制进
Berth 检出目录跑一次 `go test`，结束后删除。它用 Berth 的加载器读取每个模版，并安装到内存存储中：
一次全部新建数据库，一次把所有可绑定的数据库绑定到项目内已有的数据库。同时检查
`dist/catalog.json` 加载出的模版与 YAML 完全一致。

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
- 提交 PR 前运行 `scripts/validate.sh`。

## 许可证

Apache-2.0。详见 [LICENSE](LICENSE) 和 [NOTICE](NOTICE)。
