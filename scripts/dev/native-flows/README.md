# Apple 客户端本机联调

在后端仓根运行。本地需要 Python 3.10 以上、Go 工作区工具链和已缓存依赖、Ruby YAML、本机 Docker Unix socket，以及 [run.py](run.py) 列出的五个缓存镜像。工具不会下载镜像或 Go 包。请先看磁盘和内存余量，Xcode 多个模拟器并行时建议先完成服务构建。

```sh
python3 -B scripts/dev/native-flows/run.py --seed
```

启动器编译 20 个 Go 服务，创建全新 MySQL、Redis、RabbitMQ、MinIO 和 Mailpit。自动使用随机凭据、专属容器标签和临时目录，所有宿主机端口只绑定 127.0.0.1。服务走静态内网路由，OpenIM、直播、外部模型、银行卡与真实邮件渠道未配置。模拟收银只接受 mock。文件、回执和测试邮箱在临时环境中。默认 Go 端口为原端口加 20000，网关为 `http://127.0.0.1:28080/api/v1`。

数据库按仓库初始化脚本、分库脚本及后续迁移创建。脚本处理了初始化表已存在的历史列，先安装角色版本字段再执行对应授权。仅装载演示目录中的标准标签。测试库的[附加字段权限](test-grants.sql)用于用户注册和审核通过建档，不会对既有数据库运行。凭据、会话、原始服务日志不可写入仓库或验收记录。

## 会话与操作

终端出现 Ready 后，将同一终端最后打印的 `NATIVE_FLOW_LAB` 路径作为环境变量导出到测试终端。该路径属于当前运行，停止后失效。开发配置的 API 须指向本机网关。

- `customer` 和 `flowscustomer` 是隔离买家。另有积分验收买家 `marketsample`、营销管理员 `rewardadmin` 和商城独立买家 `mgmtuser`。平台、商城、寺院、师傅及委托岗分别为 `platform`、`shop`、`temple`、`master`、`reader` 和 `empty`。管理端脚本另用 `mgmtplatform` 与 `mgmttemple`，两组数据操作要分订单。
- `masterapp` 和 `templeapp` 是申请人。初始为草稿。注册使用真实认证代码和本地 SMTP，图形验证码使用开发环境专用的 Redis 样例，未测试识别验证码。
- 每个角色的 `角色.login` 仅含当前测试登录响应 data。需要经过客户端登录接口时，用下列命令生成 `platform.input`。请求包含一次性验证码，三分钟有效，重复运行获取下一份。角色名可替换。

```sh
python3 -B scripts/dev/native-flows/lab.py input platform
```

启用 `--seed` 时，[业务样例](flows.py)为 T001 的 M001 创建已付款咨询和两笔待接单预约，另有两笔全寺执行预约。`ui.json`、`api.json`、`temple-ui.json` 和 `temple-mgmt.json` 各自记录本机订单编号。买家还有一条已保存的合成地址及可模拟结算的待付款商品，见 `shop-ui.json`。所有交易和预约均经过现有 API。

[身份回归](onboarding.py)会为 `masterjob`、`templejob` 两个合成申请人依次验证私有证明、跨账号拒绝、草稿、退回、重新提交、审核、重复审核拒绝、旧会话失效、新权限和历史。证明文件为本机 PDF 格式样例，无真实人员资料。管理端另有 `mgrmaster`、`mgrtemple` 两个已提交样例用于独立审批。

[营销回归](marketing.py)只为专用买家设定 64 个初始积分，其余操作走业务 API。核对券种起止时间、领取库存、重复请求、兑换取消恢复、转盘和奖池的扣减、订单领取、模拟发货、确认与审计，最后 58 分，流水净变动 -6 分。不会调用外部物流或发送真实奖品。这些 API 检查不能替代实际设备点击、第三方授权和真实媒体回放。

结束时用 Ctrl-C 退出启动器，或在已导出当前运行路径的终端执行 `touch "$NATIVE_FLOW_LAB/stop"`。启动器仅关闭本次子进程和逐一核对过名称、编号与随机标签的自动移除容器，清除临时文件。不要把任何测试会话保存在个人设备上。

## 可选检查

- 启动时加 `--seed` 会检查管理端菜单所需的 79 个角色读取组合，以及发起、审批、未知结果、查单、重试成功和重复请求等打款沙箱状态。
- 若要预置已完成状态，在同一测试终端执行 `python3 -B scripts/dev/native-flows/completed_samples.py --logo "$TEST_PNG"`，传入本机可公开的应用 PNG 图标。该命令仅推进本次 `ui.json` 预约和 `shop-ui.json` 商城单，通过师傅接单、附图回执、用户确认、模拟支付及物流形成未评价样例，`temple-ui.json` 留给寺院实操。
- `--seed` 另含[手串定稿回归](gallery.py)，覆盖设计、核价、订单重放、模拟收银、平台审核、作品发布、跨账号复制归属、制作、模拟发货与收货。
- `python3 -B scripts/dev/native-flows/moderation.py --logo "$TEST_PNG" --design-report` 使用传入的本地公开品牌 PNG 检查图文审核、评论、分组搜索和测试库中的设计举报。图文与投放在检查结束后下架。完成 `api.json` 和 `temple-mgmt.json` 两笔预约的评价后，可另行使用 `--reviews` 验证两笔独立评价举报的驳回、受理和公开可见性。
- 在 UI 或独立买家完成 `api.json` 对应的预约和确认回执之后，可以执行 `python3 -B scripts/dev/native-flows/finance.py`。仅检查该单的师傅和寺院模拟账本，重复提交只产生各一笔模拟提现。不会操作其他订单或真实账本。
- `python3 -B scripts/dev/native-flows/harness.py` 执行独立的 Go 测试目标。使用一次性的本机 OpenAI 兼容模拟响应和真实 Harness 预览评测逻辑，验证正常回复与调用前拒绝。测试仅保存临时库的预览结果，不改变生产供应商地址校验、线上版本或其他客户端的模型选择。请等后台当前评测结束再运行。
- 在 Mac 上可给启动命令追加 `--knowledge`。此选项使用本机已有的中文句向量模型及缓存的 WeKnora 0.9.1、DocReader、ParadeDB、Redis 和 Node 镜像，创建独立私网与临时数据。在 `127.0.0.1:35805` 提供受限的知识接口，在 `127.0.0.1:35806` 提供内部向量接口。首次初始化后关闭注册，应用继续用模拟对话模型。此项依赖本地 Xcode 与 Apple NaturalLanguage 资源，未配置生产 BGE、外部大模型与图谱组件。磁盘不足时启动器会停止测试。

## 关键词检索专项

[问玄部署清单](../../../deploy/weknora/compose.yaml)固定 WeKnora v0.9.1 和 ParadeDB 0.25.11 的镜像摘要。关闭生成问句时，旧检索条件在按 BM25 评分排序的查询中使用列比较及双竖线拼接，触发 SQLSTATE XX000。上游修复参考 [#5611](https://github.com/Tencent/WeKnora/commit/c0578c52f43494bd5a023d05954455b9b47cfc2c) 和 [#6326](https://github.com/Tencent/WeKnora/commit/ee0b7e628789213248c7cd5414cd4b1f3ededc33)。[可选补丁](keyword-v0.9.1.patch)只改变 PostgreSQL 关键词分支，向量检索保留原实现。沿用[上游许可](../../../deploy/weknora/LICENSE.upstream)。

```sh
python3 -B scripts/dev/native-flows/paradedb.py --source "$WEKNORA_SOURCE"
```

`WEKNORA_SOURCE` 指向拥有精确版本 Git 对象的本地源码仓。脚本核对提交和文件对象，取出副本在临时目录试用补丁，保留原工作区。添加 `--source-only` 仅验证补丁。省略 `--source` 仅跑 SQL 回归。

数据库检查在无网络、无宿主数据挂载的专属自动移除容器执行。检查版本、中文 BM25 索引、旧语句 XX000、修补后的首条命中、禁用资料过滤、跨库问句开关和空结果。

用 `python3 -B scripts/dev/native-flows/knowledge/retriever.py --source "$WEKNORA_SOURCE"` 可以在临时工作副本编译两个版本的上游 Go 检索包。脚本使用同一份上游回归测试、一次性数据库和 `127.0.0.1:35812` 端口。需要本地 Git 仓含上述 v0.9.1 与 #5611 对应的对象，以及本机缓存的 Go 包。缺少版本元数据时可加 `--fetch-metadata`，仅从官方模块代理下载 go.sum 锁定的 .mod 文件，合计上限 1 MiB。依赖包本体必须已在本机缓存。

上述检查不会替换 WeKnora 应用镜像或接触既有知识库。问玄仍使用原部署清单，需区分候选补丁在检索包的复测和部署后的完整业务验收。
