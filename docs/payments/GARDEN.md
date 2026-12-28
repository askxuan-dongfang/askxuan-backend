# 问玄·十方的托管、账号和心意

园区由问玄信众 H5 托管。访客入场只允许游览、合掌和礼拜等浏览互动。心意、账号资料、语音及管理功能仍由相应服务复核身份。家庭体验使用平台模拟收款。园区的数据不写入寺院目录、预约或寺院结算。

## 数据迁移

在已有的问玄·十方站点先应用 [供奉陈列与敬香](../../scripts/db/20261218_garden_exhibit.sql) 及 [可选 Google 账号关联](../../scripts/db/20261218_google_customer.sql)。它们只新建表。原有订单缺少新的展示记录时按模拟、私密处理。新站需先有 [问玄·十方订单](../../scripts/db/20261217_garden_simulation.sql)、[问玄账号](../../scripts/db/20260915_email_identity.sql) 和基础收银台数据结构。

供奉到期、撤回或退款后，用当前订单状态决定可见性。改变展示范围会换新分享编号。旧数据不会因升级被主动展示。应用回退应保留新表、现有账本和之后产生的记录，不重新初始化数据库。

## 身份

- 问玄网关仅为指定的访客登录 POST 路径放行到认证服务。邮箱验证码登录仅用于已验证的信众账号，沿用原图形验证码和邮箱发送限额。登录、注册、重置与 Google 关联操作各用各的验证码。测试使用内存发件箱。
- Google 可选。设置认证服务的 `AUTH_GOOGLE_WEB_CLIENT_ID` 前，在自己的控制台登记 HTTPS 来源。未配置时不注册登录端点，不加载第三方脚本。发起登录时绑定浏览器和一次性校验值，服务端核验签发方、接收方、签名、有效期和已验证邮箱。首次关联还要验证问玄原注册邮箱，按 Google 主体编号和问玄用户编号保存唯一绑定。解除时需该邮箱的专用验证码。切换登录方式不创建另一个园区账号。[Google 身份校验指南](https://developers.google.com/identity/gsi/web/guides/verify-google-id-token)
- 客户端的展示和登录按钮不授予管理权限。Google 身份服务、邮箱投递、支付商的外部实测各自记录，不以本地替身结果代替。

### 信众 iOS 端的可选 Google 登录

1. 保持网页客户端配置，在同一 Google 项目为信众 App 单独登记 iOS OAuth 客户端，关联发布包标识 `com.dongfang.customer`。按 [Google 的 iOS 配置说明](https://developers.google.com/identity/sign-in/ios/start-integrating) 获取客户端 ID 和对应的反向 URL Scheme。
2. 在认证服务环境中设置 `AUTH_GOOGLE_IOS_CLIENT_ID` 为该 iOS 客户端 ID。将同一值写入 App 构建设置 `ASKXUAN_GOOGLE_IOS_CLIENT_ID`，并把反向 Scheme 写入 `ASKXUAN_GOOGLE_CALLBACK_SCHEME`。两项均为公开标识，App 不保存 OAuth 客户端密钥。
3. `GET /api/v1/auth/options` 在网页登录已启用、且 iOS ID 独立有效时才返回非空 `googleIOSClientId`。App 确认它与包内 `GIDClientID`、反向 Scheme 一致才显示入口。撤去 iOS ID 可单独关闭移动端入口。撤去网页 ID 会同时关闭两端。
4. 信众在系统默认浏览器授权，依照 [Google 原生应用授权码流程](https://developers.google.com/identity/protocols/oauth2/native-app) 使用 PKCE 与 `state`，回调为反向 Scheme 加 `:/oauth2redirect`。App 访问 `/api/v1/auth/google/start` 和 `/api/v1/auth/google/finish` 时指定 `channel=ios`，使用独立的受众、一次性校验值及安全 Cookie。网页保留原请求格式。服务需经 HTTPS 提供，代理应透传 Cookie。
5. 在隔离账号上分别验证首次关联、回到 App、已关联登录、取消或超时、解除关联及网页登录。测试不得记录验证码、授权码、令牌或 Cookie。服务单测使用本地签发的合成身份，不访问 Google。

## 心意与陈列

所有支付接口位于 `/api/v1/payments` 下，仅登录信众调用。

| 方法和路径 | 结果 |
|---|---|
| GET `/garden` | 服务端目录、模式、本人订单、展示范围和提醒状态。 |
| POST `/garden/orders` | 按项目、殿位和请求号建单。需要展示时明确选 public 或 link，后者限追思牌位。 |
| POST `/checkout/quote`、`/checkout`、`/checkout/status` | 由平台核价和确认状态。回跳只展示已查到的记录。 |
| GET `/garden/hall?site=21` | 返回本分区有效公开供奉，不包含订单号、用户编号、生卒日期、价格或凭证。钟声限新事件。 |
| POST `/garden/visit` | 按分享编号查看或敬香。以登录信众和殿堂所在地日期去重。 |
| POST `/garden/orders/action` | 本人调整范围、提醒、装束和订单。仅模拟模式提供模拟失败与模拟退款。 |

款项归平台，不产生寺院或法师应付。供奉资料只用于选定展示范围。公开钟声跨同一分区的房间，客户端首次载入不重放历史事件。纪念日提醒在站内显示，用户可以手动导入日历，未自动发送短信或邮件。

## 收款模式

家庭站保持 `Provider: mock`、`Stripe.Enabled: false`、`Stripe.Live: false`。问玄·十方金额以人民币分记账，不让客户端决定单价、收款人或渠道。请勿向源码、客户端或验收记录写入密钥。

可选 Stripe 链路默认没有开放项目。即使平台已启用银行卡，问玄·十方也仅展示 `Stripe.GardenSKUs` 明确列出的项目。模拟、测试、实收的订单分开，测试回执仅进演示账。真实退款走已有平台审批与原路退款流程。启用卡支付前需要现有的 [Checkout 结构](../../scripts/db/20261216_stripe_checkout.sql) 和[财务核验列权限](../../scripts/db/20261218_garden_finance_read.sql)。家庭模拟站无需额外读取卡支付数据。

由商户先确认经营范围和项目准入、收款地区、结算币种、价格及退款安排，尤其核对低价项目是否达到[最低收款金额](https://docs.stripe.com/currencies#minimum-and-maximum-charge-amounts)。如启用 `Stripe.GardenAdaptivePricing`，符合条件的 Checkout 才会按当地币种展示，仍以集成币种复核支付结果。[Stripe 自适应定价](https://docs.stripe.com/payments/currencies/localize-prices/adaptive-pricing)和[履约说明](https://docs.stripe.com/checkout/fulfillment)可供联调参考。
