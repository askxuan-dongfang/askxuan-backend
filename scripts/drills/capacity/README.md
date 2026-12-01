# 一万人混合压测与应用接管

从后端仓库根目录运行。Docker 需要 MySQL、Redis、RabbitMQ、Nginx 和 Ubuntu，Go 需要本项目的依赖。入口只监听本机 18586 端口，数据库只映射到本机随机端口。合成用户、测试密钥和固定测试数据仅用于本目录的专用 Compose 项目。

```sh
export CAPACITY_BUILD_DIR="$(mktemp -d)"
bash scripts/drills/capacity/build.sh
docker compose -p askxuan-capacity -f scripts/drills/capacity/compose.yaml up -d db cache queue
python3 scripts/drills/capacity/prepare.py
docker compose -p askxuan-capacity -f scripts/drills/capacity/compose.yaml up -d blue green edge
bash scripts/drills/capacity/run.sh 10000
```

默认 60 秒逐渐加入用户，满载运行 90 秒，强制结束蓝节点，再由绿节点独立运行 90 秒。结束后恢复蓝节点。可通过 `CAPACITY_RAMP` 和 `CAPACITY_HOLD` 指定时长。默认将每阶段的双向发信和订单提交分布在前 40 秒，期间持续拉取聊天和材料数据。设 `CAPACITY_WRITE_SPREAD=0s` 可测集中提交。两端业务代码使用统一的预发配置，数据库、会话 Redis 和 RabbitMQ 独立。跨架构环境可设置 `CAPACITY_MYSQL_IMAGE`、`CAPACITY_DATA_VOLUME` 和 `CAPACITY_REDIS_IMAGE` 选择本机架构的镜像和专用数据卷。

10% 的访客进入多人园区并移动。10% 的信众各自在自己的咨询里与同一位大师收发文字，并确认已读。40% 查看同一活动详情。40% 检查 DIY 材料，其中每 20 人有一人提交订单并重试。登录用户查询来电，页面根据服务器返回的通话可用性决定下次查询时间。要覆盖开启通话时的 3 秒查询，给两个节点设置 `CAPACITY_TURN_URLS` 和 `CAPACITY_TURN_SECRET` 后重新创建应用节点。演练不产生音视频媒体流和支付交易。

程序逐阶段统计成功完成业务的独立用户数、业务错误、延迟、园区节点和重连。0 为进场，1 为双节点满载，cut 为发出停机命令到停止确认及跨界请求，2 为故障后。聊天耗时在首次收发时覆盖双方操作和已读确认，之后覆盖增量拉取。延迟分桶宽度为 10 毫秒，另记最长耗时及最后一个成功用户的确认时间。压测端和被测服务共享宿主机。园区压测用单个源 IP，测试入口启用全站连接数上限，公网的单 IP 限制可在部署配置中查看。

压测端默认允许最多与用户数相同的并行 HTTP 连接，园区 WebSocket 单独计数。可设 `CAPACITY_HTTP_CONNECTIONS=512` 复现早期连接池设置。报告记录 HTTP 连接上限和结束时每个园区节点实际承载的人数。

输出位于 `$CAPACITY_BUILD_DIR/mixed-*`。通过要求双节点满载没有业务错误，且四个模块的所有用户都在满载和切换后成功完成操作，故障后发生自动重连并且最终所有园区用户都在存活节点。另一个独立检查直接查询 MySQL，核对每阶段双方收信、已读、订单编号、买家和库存。故障期间的短暂失败仍计入报告。重新检查可以运行 `python3 scripts/drills/capacity/verify.py "$CAPACITY_BUILD_DIR/具体运行目录"`。聊天实时推送依赖部署环境的 OpenIM，演练使用持久消息和 HTTP 补拉。
