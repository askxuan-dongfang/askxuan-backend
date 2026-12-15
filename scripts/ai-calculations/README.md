# 问玄专题计算与回归

本目录用于构建可复核的离线表和跨引擎验算。家服 AI 进程只读取 Go 二进制内的只读数据，并向内部太卜服务请求排盘。用户输入不会转发给第三方计算站或参与跨引擎测试。独立紫微斗数 Pro 不在本次范围。

## 复现步骤

从后端仓库根目录执行。在单独的临时目录创建环境，使用 Python 3.11 以上和支持权限模式的 Node 22 以上版本。构建表时需要 OpenCC，三引擎对照还需要 lunar_python、tzdata 和相邻目录中编译好的问玄太卜。环境中若已下载相应文件，prepare.py 只比对校验值。

```sh
work=$(mktemp -d)
python3 -m venv "$work/venv"
"$work/venv/bin/python" -m pip install lunar_python==1.5.0 opencc-python-reimplemented==0.1.7 tzdata
python3 scripts/ai-calculations/prepare.py "$work"
"$work/venv/bin/python" scripts/ai-calculations/build_data.py "$work"
(cd ../ai-module-skills/taibu && pnpm install --frozen-lockfile --ignore-scripts && pnpm -C packages/core build)
"$work/venv/bin/python" scripts/ai-calculations/crosscheck.py "$work"
(cd services/infrastructure/ai-service && go test ./...)
```

- [锁定的文件与摘要](sources.json)覆盖 [风水 3.2.1](https://github.com/voidforall/fengshui.skill)、[PiPiName](https://github.com/NanBox/PiPiName)、[Numerologist](https://github.com/FANzR-arch/Numerologist_skills) 和 [命语 2.2.0](https://github.com/Brhiza/mingyu/releases/tag/v2.2.0)。更新来源需检查许可、输入格式与边界结果，重新生成表并查看差异。保留 [风水许可](LICENSE-wind) 和 [姓名许可](LICENSE-names)。
- 飞星表覆盖 9 个元运、24 个向和两种排法，按南上北下排列。下卦沿用偏离中线小于 4.5° 的原规则。只有用户明选替卦才使用替星，偏离须大于 3° 且小于 6°。两个区间重合处按用户选择计算。八宅按坐山取宅卦。年、月紫白按立春分年、寅月为一月，调用方须输入对应年和节气月。未提供的信息留空。只提供传统盘面，不推断现实吉凶。
- 起名只在单姓、复姓且未给定候选的创建模式启用。用 PiPiName 的同句顺序配对算法，从《诗经》《论语》《楚辞》中核验给定的备选字对。保留简体句和篇名。在线按指定书目、偏好中的用字、避用字过滤并稳定排序，最多 3 个候选。重新核验读音、康熙和现代笔画、五格。非商标或重名数据库。
- 对照工具默认比较三组虚构钟表时间。八字核对四柱，紫微核对命身宫和五行局，奇门核对四柱、阴阳遁局数、值符星和值使门。传入 `--http` 可对照自己部署的太卜内网端点。出现差异时退出码为 1，保留各自结果并核对历法口径，不用多数票改算用户报告。

## 家服启用

先部署支持 26 项计算与方法读取的问玄太卜，确认旧接口与新增详查均能调用。再更新 AI 服务并设置 `AI_TAIBU_V4_ENABLED=true`。该开关控制报告追加详查和新写作要求，默认关闭。姓名和风水内置表随新版 AI 服务生效。大陆工作日过滤只支持已核验的 2026 和 2027 年，需新版黄历提供放假、调休、周末或工作日字段。保留原有周一至周五的独立筛选。

公开技能仍使用后台已发布的技能清单。详查作为正式报告的固定计算步骤，使用已确认参数。流年参考日期、紫微重点宫位等作为可选字段补入现有表单。六爻按原本卦和变卦查爻。合盘使用两个独立的出生时间和地点。个人报告显示筛选结果与图表，方法指南、工具调用原文和内部校验记录不直接对外展示。

合成真实模型验收代码以 `calculation_acceptance` 构建标记隔离，普通 go test 和生产二进制不运行。显式设置 `WX_CALC_TEST=synthetic`、`WX_TOPICS`（逗号分隔）和 `AI_TAIBU_V4_ENABLED=true` 后才能执行。使用服务的已发布配置和真实模型，消耗模型额度，报告进度写入模拟数据库，测试不会发起支付。掌心图来自 `WX_PALM` 指定的合成测试图。可用 `WX_SYNTHETIC_OUT` 指定仅测试人员可访问的目录，仅保存合成问题、标题、摘要、正文及展示图表。
