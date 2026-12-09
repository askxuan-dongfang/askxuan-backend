# 问玄 WeKnora 知识服务

固定 WeKnora v0.9.1，源码 `71c32af9273482e0dad013d0e3bea2f4d719516c`。`LICENSE.upstream` 保留上游 MIT 许可。Compose 固定应用、DocReader 和 ParadeDB v0.25.11-pg17 镜像摘要。知识接口代理绑定宿主机回环 18085，并经 `askxuan-net` 提供内部调用。数据库、Redis 和 DocReader 无宿主机端口。[上游版本说明](https://github.com/Tencent/WeKnora/releases/tag/v0.9.1)

应用与 DocReader 镜像按生产摘要固定。GitHub Actions 的后端镜像发布同时管理这两个镜像、内网许可、`config.yaml` 与 `builtin_models.yaml`。服务器使用原知识服务 Compose 项目，只更新本次变化的组件，并保存联合回滚配置。[发布接收器说明](../../scripts/ci/README.md#weknora-in-the-backend-image-release)

## 配置与启动

复制 `.env.example` 至 `.env`，生成私有随机 DB_PASSWORD、REDIS_PASSWORD、JWT_SECRET、32 字节 SYSTEM_AES_KEY、AI_EMBEDDING_KEY。配置只保存在服务端，不提交 Git。首次模型下载约 90MB，可预填 embedding 模型卷；长文嵌入分段加权。本地嵌入不会上传原文。

    docker compose -p askxuan-knowledge up -d --build

首次在仅回环访问条件下临时设置 DISABLE_REGISTRATION=false，执行 `python3 bootstrap.py`，脚本生成专用服务账号及独立工作空间、API 密钥，并生成 owner-readable 的 ai-service.env。随后重建 app 关闭注册；验证未认证 API 被拒绝。后续启动不得重复开放注册。

只将 ai-service.env 内变量添加至 AI 服务当前环境，保留已有模型配置、挂载、限额。AI_WEKNORA_URL/KEY/EMBEDDING_ID 缺失时管理台明确显示未配置。接口使用服务端 REST 适配，不开放任意代理、不安装外部 MCP。

## 数据与权限

MySQL 执行 `scripts/db/20260930_ai_weknora.sql`，同时依赖知识记忆迁移。生产 Harness 需开启 AI_AGENT_OPERATIONS_ENABLED=true；管理台完成库绑定、质量评测、发布和覆盖比例后才使用新策略。评测目前最多 100 条，按用例数分配时限，最多 30 分钟。

MySQL 保存库登记、文档审核和操作审计；WeKnora 保存文件、分块与索引。平台总管理员才可管理知识；普通用户仅通过已发布 Harness 间接只读检索。模型不能传入 owner、工作空间或库 ID。空知识库绑定范围为拒绝全部。

新库、新文档默认停用；解析完成后管理员预览原文并确认来源，再审核启用。重解析先撤销检索资格，完成后重新审核。删除先撤销，再删除引擎内容；若引擎失败，资料保持停用，用户可重试。历史报告保留当时的引用快照。

## 回滚与备份

先关闭智能体知识开关，回滚 AI 镜像与管理台静态资源。数据库迁移只新增表，回滚时保留。分别备份 MySQL 策略/审计、PostgreSQL、文件卷和私有配置；两边缺失不能只靠一份向量索引恢复。停用 Compose 不带 `-v`，不得删除持久卷。

### v0.8.2 存量引擎升级

这次变更同时升级 PostgreSQL 扩展。生产发布接收器只自动换同数据兼容的 App 和 DocReader 镜像，需要先在维护窗口完成迁移和运行时接管，随后再放行常规后端发布。接收器在提交后端、Web 或 H5 发布事务前独占 `/opt/askxuan/ci/publish.lock`，且要求至少 3 GiB 可用空间。迁移使用同一把锁，等待任何在途事务先完成，迁移锁释放后再触发接收器。暂停知识导入、审核等写入，等待文档和 Wiki 任务结束。先核对生产镜像、卷名、空闲磁盘、已登记的扩展及可恢复的服务器备份。[上游 ParadeDB 存量库升级](https://github.com/Tencent/WeKnora/blob/v0.9.1/website-docs/01-getting-started/06-paradedb-upgrade.md)

1. 从已审核提交准备 `compose.yaml`，提前拉取三个固定摘要。保留生产 `.env`、Compose、配置文件以及 AI 绑定所用私有环境，备份目录仅允许服务器运维读取。先停止知识接口代理（若原配置包含该服务）、App 和 DocReader。以旧 Postgres 导出 `pg_dumpall` 到卷之外，核对备份非空。停 Postgres、Redis 和 Neo4j 后再复制卷。
2. 把 `postgres`、`redis`、`files`、`neo4j` 复制到带统一后缀的新卷，保留原卷。`reader-tmp` 是解析中转目录，新卷可以为空。向保留原密钥的 `.env` 添加 `WEKNORA_VOLUME_SUFFIX=-v091-20261204`，安装审核版 Compose。对照 `docker compose -p askxuan-knowledge config --volumes`、各容器实际挂载以及备份，确认旧卷保持原样。
3. 先启动新 PostgreSQL，保持 App 停止。对安装了相关扩展的每个数据库执行对应 `ALTER EXTENSION`。确认 `pg_search` 和 `paradedb.version_info()` 均为 0.25.11，`vector` 为 0.8.4。然后重建 Redis、Neo4j、DocReader、App 和知识接口代理。用 `docker inspect` 确认 PostgreSQL、Redis、Neo4j 和文档文件确实挂载到克隆卷。使用既有服务账号检查 `/api/v1/system/info` 的引擎、解析器及迁移状态，确认版本为 0.9.1、数据库版本为 137、无 dirty 或 failed。用现有已审核资料验证关键词和向量命中、分块与源文档，核对嵌入模型、Wiki、图谱、AI 内网桥接、既有鉴权，再复验一份本次新导入的资料。
4. 验收通过后恢复写入，保留旧版本恢复材料，随后让常规后端发布接收器登记已运行的镜像和配置。失败时保持写入暂停，停止新 App、DocReader 和数据库，恢复原 Compose、`.env` 和挂载，再启动原版本。扩展迁移后的卷只供新版本使用，恢复原版请挂回原卷。写入恢复后如需回退，先处理切换后新增资料及审核记录的迁移。

卷复制可使用已经在运行的旧 Postgres 镜像作为工具。以下命令在旧存储停止后执行。示例的后缀必须和 `.env` 一致，并先以实际挂载核对 `from`。

```sh
project=askxuan-knowledge
suffix=-v091-20261204
copy_image=paradedb/paradedb:v0.22.6-pg17
for item in postgres redis files neo4j; do
  from="${project}_${item}"
  to="${from}${suffix}"
  docker volume inspect "$from" >/dev/null || exit 1
  docker volume create --label "com.docker.compose.project=$project" \
    --label "com.docker.compose.volume=$item" "$to" || exit 1
  docker run --rm --network none --user 0:0 --entrypoint sh \
    --mount "type=volume,source=$from,target=/old,readonly" \
    --mount "type=volume,source=$to,target=/new" "$copy_image" \
    -ec 'test -z "$(ls -A /new)"; cp -a /old/. /new/; chown --reference=/old /new; chmod --reference=/old /new' || exit 1
done
```

运行时 Compose 位于 `/opt/askxuan/runtime/weknora-20260930/deploy/weknora/compose.yaml`。备份和切换命令在同一个 root shell 内执行。使用审核版 Compose 完成镜像预拉取后，再锁住运行时目录的修改和容器切换。

```bash
exec 9>>/opt/askxuan/ci/publish.lock
flock -x 9
cd /opt/askxuan/runtime/weknora-20260930/deploy/weknora
compose=(docker compose --env-file .env -p askxuan-knowledge -f compose.yaml)
umask 077
backup=$(mktemp -d /opt/askxuan/backups/weknora-v091.XXXXXX)
install -m 600 .env compose.yaml config.yaml builtin_models.yaml "$backup/"
if "${compose[@]}" config --services | grep -Fxq knowledge-api; then
    "${compose[@]}" stop -t 90 knowledge-api
fi
"${compose[@]}" stop -t 90 app docreader
"${compose[@]}" exec -T postgres sh -ec 'pg_dumpall -U "$POSTGRES_USER"' > "$backup/weknora.sql"
test -s "$backup/weknora.sql"
"${compose[@]}" stop -t 90 postgres redis neo4j
```

完成上述卷复制后添加后缀，原子安装审核版 Compose，再执行以下命令。扩展查询针对问玄专用数据库，若还有其他库装有同类扩展，逐个升级已安装的扩展。

```bash
"${compose[@]}" up -d --no-deps --no-build --pull never --wait postgres
"${compose[@]}" exec -T postgres sh -ec 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v ON_ERROR_STOP=1' <<'SQL'
ALTER EXTENSION pg_search UPDATE;
ALTER EXTENSION vector UPDATE;
SELECT extname, extversion FROM pg_extension WHERE extname IN ('pg_search', 'vector');
SELECT * FROM paradedb.version_info();
SQL
"${compose[@]}" up -d --no-deps --no-build --pull never --force-recreate --wait redis neo4j docreader
"${compose[@]}" up -d --no-deps --no-build --pull never --force-recreate --wait app knowledge-api
```

验收期间维持发布锁。切回旧版本时，先用新 Compose 停止知识接口代理、App、DocReader、PostgreSQL、Redis 和 Neo4j，再恢复备份中的原 Compose、`.env` 和两份配置。用已保留的旧镜像和原卷重建服务。先启动存储和 DocReader，再启动 App 以及原配置中的知识接口代理（如果有）。复核实际挂载的原卷及知识接口后，再退出维护 shell 并交还发布锁。

## 范围

本次提供建库/改名说明/启停/删库、TXT/Markdown 文本、PDF/DOCX/XLSX/CSV 文件导入、处理状态、分页分块预览、出处编辑、重解析、审核与删除、混合检索测试和 Harness 引用。没有开放 URL 抓取、第三方数据源同步、Wiki 自动建设、独立 WeKnora Agent、沙箱、任意模型配置。扫描件和复杂版式仍需实样核对；不把解析成功等同文献内容正确。

## 2026-10 智能体工作台扩展

管理台现在提供三个工作区：知识与能力、智能体开发、调试与发布。只维护一个面向用户的问事智能体；不部署第二个 WeKnora 对话产品。Harness 的职责、技能/MCP 范围、知识库绑定、重排策略、上下文预算随版本冻结；调试、评测、发布、灰度、回滚和运行轨迹沿用现有统一机制。

- **模型与连接**：登记 Embedding / Rerank / KnowledgeQA、测试、编辑未使用模型、删除未使用模型。部署预置模型只读；已被草稿、历史版本或知识库绑定的模型不可改写，保留回滚依赖。端点或供应商变化请新建模型。密钥写入服务端，读取 DTO 不返回密钥；连接测试不返回上游请求预览。新增外部供应商需运维将其准确域名加入 WeKnora 出站许可。
- 首次从平台模型库选择已登记的大模型用于文档理解时，AI 服务建立内部连接并试跑。WeKnora 通过 `askxuan-ai-service:8098` 访问这条连接。部署前核对实际运行的出站许可包含该名称。供应商密钥和会话协议由 AI 服务处理。回滚到缺少内部连接的 AI 版本前，应将使用这些新绑定的摘要、实体抽取与 Wiki 改到可用连接。
- **Embedding**：当前预置 BAAI/bge-small-zh-v1.5、512 维，负责原文向量化。建库时选定，升级应建新库重建索引，然后在草稿中切换库并评测发布；不直接用新维度覆盖旧库。
- **Rerank**：预置 BAAI/bge-reranker-base 中文/英文 CPU 服务。混合检索取得候选后进行语义重排。草稿设置候选数 5–40、引用数 1–10、模型、严格失败/降级策略。运行检索结果记录 retrieval / rerankStatus / graphStatus。关闭重排恢复混合检索；图谱故障保留原文检索并标记降级。
- **知识库**：导入、解析、出处、审核、停用、重解析、删除、分块预览与检索测试。未审核资料不会进入 Harness；测试可选择重排及实体扩展。单个知识库实体页可绑定抽取模型并启停抽取，模型绑定通过 WeKnora 官方 initialization API 保留现有解析设置。
- **Wiki**：生成设置、任务状态、条目搜索、来源核对、条目引用图、新建编辑、归档、分页版本历史、版本预览恢复、结构检查、重建链接、可修复结构问题及内容问题状态管理。Wiki 内容不作为系统指令，Wiki 发布不自动放行原文。
- **Neo4j 实体图谱**：Docker 内网专用 Neo4j 2025.10.1 + APOC，独立持久卷、内存上限，不暴露公网端口。展示由文档抽取的实体/关系，可搜索、拖动、查看出处及原文分块；仅显示仍获审核的原文节点。Harness 根据实际引用分块查邻接实体，重查审核状态后返回。图谱说明模型抽取的文献关系，不证明传统观点为客观事实。

### 部署补充

`.env` 增加随机 `NEO4J_PASSWORD`，先按 `../ai-rerank/README.md` 填充离线模型卷。构建并启动 neo4j/rerank，健康后重建 app。AI 服务加入 `AI_NEO4J_HTTP=http://askxuan-weknora-neo4j:7474` 与同一私有 `AI_NEO4J_PASSWORD`。仅保存于受限运行环境，禁止输出或提交。

新文档在启用图谱后自动抽取；已有文档不会凭开关自动补图，需要逐项重解析并再次审核。请先验证代表样本，再分批处理存量。实体抽取与 Wiki 使用 KnowledgeQA 模型并消耗 token，按平台并发和预算限额运行。导入或解析成功不等于资料可用，需检查分块、Wiki 和图谱实际结果。

原“范围”段为首次集成记录；Wiki、模型管理、Neo4j 已纳入此扩展。仍未开放任意第三方 MCP 安装、WeKnora 自有 Agent/沙箱、外部数据源自动同步；问事由本平台 Harness 统一驱动。传统专业算法仍由已审核的技能/MCP 实现，知识图谱不能替代排盘或测量。

知识引擎监听容器回环端口 18086，业务服务通过 8080 上的 knowledge-api 访问认证、模型、文档、Wiki 与混合检索。该代理关闭了聊天和自定义智能体入口。更新 app 时同时重建 knowledge-api，以便两者共享当前网络命名空间。
