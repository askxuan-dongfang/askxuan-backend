# 一万人混合压测与应用接管

从后端仓库根目录运行。Docker 需要 MySQL、Redis、RabbitMQ、Nginx 和 Ubuntu，Go 需要本项目的依赖。入口只监听本机 18586 端口，数据库只映射到本机随机端口。合成用户、测试密钥和固定测试数据仅用于本目录的专用 Compose 项目。

```sh
export CAPACITY_BUILD_DIR="$(mktemp -d)"
bash scripts/drills/capacity/build.sh
docker compose -p askxuan-capacity -f scripts/drills/capacity/compose.yaml up -d db cache queue
python3 scripts/drills/capacity/prepare.py
docker compose -p askxuan-capacity -f scripts/drills/capacity/compose.yaml up -d blue green amber edge
bash scripts/drills/capacity/run.sh 10000
```

默认 60 秒逐渐加入用户，满载运行 180 秒，强制结束蓝节点，再由另外两个节点承载相同流量 180 秒。结束后恢复蓝节点。可通过 `CAPACITY_RAMP` 和 `CAPACITY_HOLD` 指定时长。默认将每阶段的双向发信和订单提交分布在前 40 秒，期间持续拉取聊天和材料数据。设 `CAPACITY_WRITE_SPREAD=0s` 可测集中提交。三个节点的业务代码使用统一的预发配置，数据库、会话 Redis 和 RabbitMQ 独立。跨架构环境可设置 `CAPACITY_MYSQL_IMAGE`、`CAPACITY_DATA_VOLUME` 和 `CAPACITY_REDIS_IMAGE` 选择本机架构的镜像和专用数据卷。

10% 的访客进入多人园区并移动。10% 的信众各自在自己的咨询里与同一位大师收发文字，并确认已读。40% 查看同一活动详情。40% 检查 DIY 材料，其中每 20 人有一人提交订单并重试。每名登录用户独立查询来电，等待期间照常点击页面。要验证已开启通话的 H5，给三个节点设置隔离环境的 `CAPACITY_TURN_URLS` 和 `CAPACITY_TURN_SECRET`，重新创建应用节点，以 `CAPACITY_RING_PROBES=true bash scripts/drills/capacity/run.sh 10000` 运行。每个满载阶段都会让大师和信众互相呼叫一次，由收件人核对邀请并拒接。音视频媒体和支付渠道需另外验收。

H5 发送 `?wait=1`，收到空响应后隔 3 秒再查，关闭通话的部署可返回 30 秒间隔。设 `CAPACITY_CALL_WAIT=false` 可以复测旧客户端的即时查询。压测端对业务和来电请求统一使用 12 秒超时。来电邀请的 `observedMs` 从呼叫开始计到收件人在接口中看到邀请。

程序逐阶段统计成功完成业务的独立用户数、业务错误、延迟、园区节点和重连。0 为进场，1 为故障前三节点满载，cut 为发出停机命令到停止确认及跨界请求，2 为故障后。`chat.send` 单独计发送耗时，`chat.exchange` 计信众发送、大师读取和回复、信众读取和确认已读五个步骤。`chat.poll` 计增量拉取。合并项 `chat` 包含整轮交流和拉取，统计错误数时应避免重复累加。延迟分桶宽度为 10 毫秒，另记最长耗时及最后一个成功用户的确认时间。压测端和被测服务共享宿主机。园区压测用单个源 IP，测试入口启用全站连接数上限，公网的单 IP 限制可在部署配置中查看。

压测端默认允许最多与用户数相同的并行 HTTP 连接，园区 WebSocket 单独计数。可设 `CAPACITY_HTTP_CONNECTIONS=512` 复现早期连接池设置。报告记录 HTTP 连接上限和结束时每个园区节点实际承载的人数。

`finalLiveParkSockets` 是停止客户端前的活跃连接数。`finalParkOwners` 记录每个用户最后一次收到的房间归属。`stoppedParkOwner` 取自进场前直接连接蓝节点时返回的真实房间欢迎消息。若发生错误，`firstErrorUnixMs` 和 `lastErrorUnixMs` 给出该阶段该动作首次及最后一次错误的 Unix 毫秒时间。

输出位于 `$CAPACITY_BUILD_DIR/mixed-*`。通过要求故障前满载、切换期间及故障后三个阶段均无业务或来电查询错误，四个模块的所有用户都在故障前满载和切换后完成各自的动作。开启来电探测时，双向邀请均须成功。园区须实际发生重连，进场前通过一次独立的园区连接读取蓝节点的房间归属，结束采样前全部园区长连接须分布在另外两个存活节点，原节点的连接数须为零。另一个独立检查直接查询 MySQL，核对每阶段双方收信、已读、订单编号、买家和库存。重新检查可以运行 `python3 scripts/drills/capacity/verify.py "$CAPACITY_BUILD_DIR/具体运行目录"`。聊天实时推送依赖部署环境的 OpenIM，演练使用持久消息和 HTTP 补拉。
