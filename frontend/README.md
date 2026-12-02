# RoomFlow Frontend

Vue 3 + TypeScript + Vite。顾客端和管理端独立启动、独立打包，共用基础组件和 API 客户端：

- 顾客端 `http://localhost:5173`：查找酒店、查看可订房型、下单、管理预订、账号设置
- 管理端 `http://localhost:5174`：管理者注册、创建自己的酒店、维护房型与客房、酒店设置、订单与入住退房

设计规范见 [`.omp/AGENTS.md`](.omp/AGENTS.md)，设计令牌在 `tokens.json`（与 `src/styles/base.css` 中的 CSS 变量一一对应）。

## 开发

```bash
npm install
npm run dev           # 顾客端 http://localhost:5173
# 另一个终端
npm run dev:manager   # 管理端 http://localhost:5174
```

两端的 `/api` 都代理到 `localhost:8080`，需要后端已启动（在项目根目录执行 `cd backend && go run ./cmd/server`）。

两端分别注册、登录，凭证互不覆盖；管理者账号无法从顾客入口登录，顾客账号也无法登录管理端。没有预置账号和酒店。

管理者首次注册后，从「我的酒店」创建酒店，录入酒店信息、房型和客房，再到酒店设置上架。一个账号可以创建多家酒店，只能管理自己的酒店和订单。顾客端只显示已上架酒店；没有已上架酒店时显示空状态。

后端端口被占用时，可用 `PORT=18080` 启动后端，并在启动前端的命令前设置
`API_PROXY_TARGET=http://127.0.0.1:18080`；顾客端和管理端均支持该代理地址。

## Agent 助手

两端所有页面右下角都有「Agent 助手」入口，未登录时引导到当前端登录。顾客可描述城市、入住退房日期、人数和偏好，查看多个真实方案、查询本人订单；管理者无需先选酒店即可打开，在酒店页面会附带当前酒店范围，也可取消该范围查询自己所属酒店。助手仅提供只读查询与预订草稿，不执行订单取消、编辑、入住退房或支付。

聊天消息和必要的酒店、房型、订单查询结果会发送到后端所配置的模型服务。请勿输入支付密码、密钥或其他不必要的敏感信息。会话仅保存在当前页面内存中，最多保留 16 条，刷新、退出或换账号会清空。可取消正在进行的查询。

后端使用 Eino，模型配置和密钥仅保留在后端；按后端 README 和 `.env.example` 配置并启动服务，前端无需模型密钥。未配置模型时，入口明确显示缺少配置，可在配置并重启后端后点击「重新检查」。原酒店浏览与预订不依赖模型。模型服务须支持 OpenAI 兼容接口的工具调用。

选择方案与酒店详情页的「预订」共用同一确认窗口：先读取实时库存和服务端报价草稿（不落订单、不锁库存），核对酒店、房型、日期、人数及总价，填写联系人和电话后，明确点击「确认预订」才创建订单。变更输入会使旧草稿失效；库存或价格冲突需重新获取报价并再次核对，不会自动重试下单。支付尚未接入。

## 脚本

| 命令 | 作用 |
|---|---|
| `npm run dev` | 顾客端开发服务器（5173） |
| `npm run dev:manager` | 管理端开发服务器（5174） |
| `npm run typecheck` | `vue-tsc --noEmit` |
| `npm run build` | 类型检查后分别构建两端 |
| `npm run build:customer` | 仅构建顾客端到 `dist/customer/` |
| `npm run build:manager` | 仅构建管理端到 `dist/manager/` |
| `npm run preview` | 预览顾客端构建（4173） |
| `npm run preview:manager` | 预览管理端构建（4174） |

部署时分别发布各自的构建目录，将页面请求回退到各自的 `index.html`，并将 `/api` 转发到后端。顾客端构建不包含管理端路由和页面，后续客户端可只使用顾客端构建。

## 结构

```
src/
├── api/            类型（types.ts）与 fetch 客户端（client.ts），对应后端 api/openapi.yaml
├── components/ui/  Button、Input、Select、Textarea、Tag、Table、Modal、Toast、Pagination、EmptyState、Loading
├── layouts/        SiteLayout（顾客端）、AdminLayout（管理端侧栏）
├── stores/auth.ts  各端当前登录用户（凭证分别保存在 localStorage）
├── router/         两端独立路由表与共用登录守卫
├── utils/          日期金额格式化、状态枚举中文映射、错误转文案
└── views/
    ├── auth/       两端共用表单组件，各自显示登录 / 注册入口
    ├── customer/   Home、HotelDetail、Bookings、BookingDetail、Account
    └── manager/    ManagerIndex、Dashboard、Bookings、Rooms、RoomTypes、HotelSettings
```

## 约定

- 所有响应为 `{ code, message, data }`；`code !== "OK"` 或 HTTP 非 2xx 抛 `ApiError`，由 `reportError` 统一弹 toast。
- 金额是十进制字符串，前端展示用 `formatMoney`，不在客户端做金额运算（下单总价由后端计算）。
- 日期为 `YYYY-MM-DD` 本地日历日，用 `utils/format.ts` 中的 `parseDate`/`addDays`，避免 `new Date(str)` 的 UTC 解析陷阱。
- 路由守卫在每次导航前调用 `auth.load()` 确保用户资料已加载；刷新页面后内存态为空时自动重新拉取 `/users/me`。
