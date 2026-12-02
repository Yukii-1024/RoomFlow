# RoomFlow Backend

Go + PostgreSQL 后端，协议见
[`doc/后端 API 接口设计文档.md`](../doc/后端%20API%20接口设计文档.md)。
顾客端（开发端口 5173）、管理端（开发端口 5174）及 AI Agent 共用 `/api/v1` API。

## Requirements

- Go 1.25+
- PostgreSQL 15+ (the schema uses composite foreign keys; tested on PostgreSQL 16)

## Run

Create the database once (adjust the role to match `DATABASE_URL`):

```bash
createuser roomflow --pwprompt
createdb -O roomflow roomflow
```

Then start the API:

```bash
cd backend
cp .env.example .env          # then set DATABASE_URL and JWT_SECRET
go run ./cmd/server           # applies pending migrations automatically
```

The server listens on `PORT` (default `8080`) and exposes `GET /health`.

首次启动只迁移表结构，不创建账号、酒店或订单。没有管理者创建并上架酒店时，顾客端酒店列表为空。

管理者通过 `POST /api/v1/auth/register` 自助注册，传入 `role: "manager"`，
再调用 `POST /api/v1/auth/login`（同样传入 `role: "manager"`）并获取 `/api/v1/users/me`。
顾客端固定传入 `role: "customer"`；省略或留空角色默认顾客，其他角色返回 400。
角色与账号不匹配的登录返回 401，不签发 token。注册返回 User，登录返回 LoginResponse。

管理者初始酒店列表为空，可多次调用 `POST /api/v1/hotels` 创建酒店。
酒店默认未上架，创建者自动成为所属管理者；随后录入房型、客房及酒店信息，再主动上架。
`GET /api/v1/manager/hotels` 仅返回本账号所属酒店（含未上架）。
`GET /api/v1/manager/hotels/{hotelId}/room-types` 返回所属酒店全部房型（含停用），
响应 data 为 `{"items": [...]}`，可在酒店上架前使用。公共酒店及房型接口仅展示上架内容。
酒店、房型、客房、订单和统计的管理权限均由后端按酒店所属关系验证。

本地开发可使用 `.env.example` 中的 `CORS_ALLOWED_ORIGIN=*` 允许两个前端访问；
生产部署可通过同源反向代理提供 `/api/v1`。

## 交互式演示数据

在 `backend` 目录运行，工具读取与后端相同的 `.env` 和 `DATABASE_URL`：

```bash
go run ./cmd/demo
```

工具启动时显示目标 PostgreSQL 地址、数据库及 schema。演示前可将 `DATABASE_URL` 指向专用演示库。

| 选项 | 效果 |
| --- | --- |
| 1 | 输入 `清空` 后，删除目标库中的全部订单、客房、房型、酒店、管理关系和注册账号，保留表结构与迁移记录。 |
| 2 | 生成北京、上海、杭州共 6 家上架酒店、18 个房型、72 间客房和两个演示账号。包含景观房、亲子房、双床房及维修中的客房。 |
| 3 | 为已上架的演示酒店生成最多 36 笔订单，覆盖待入住、在住、今日应退、已退房和已取消。日期随运行日期计算，同一天重跑会跳过已存在的订单。 |
| 0 | 退出。 |

顾客端用 `guest@demo.roomflow.test` 登录，老板端用 `manager@demo.roomflow.test` 登录。两个账号的初始密码都是 `RoomFlowDemo2026!`。已有老板账号可通过 `go run ./cmd/demo -manager-email 你的老板邮箱` 启动，再选 2 绑定演示酒店。清库后需要重新注册已有老板账号，或直接使用演示老板账号。

顾客端 Agent 可试问「杭州西湖附近，两人明天住两晚，每晚 650 元以内，优先湖景大床房」或「北京故宫附近，四人明天住一晚，找 750 元以内的家庭房」。老板端可按入住状态筛选，或搜索单号前缀 `RF-DEMO`。

酒店名称、设施组合和价格均为演示设定。商圈和景点参考当地文旅资料，湖景房布局参考公开客房介绍。[北京旅游网](https://s.visitbeijing.com.cn/line/540)、[上海市文旅推广网](https://www.meet-in-shanghai.net/cn/venues/the-bund-central-416231/)、[杭州市人民政府公报](https://zfgb.hangzhou.gov.cn/11/105220253/t117220253054/518894.shtml)、[杭州君悦酒店客房介绍](https://www.hyatt.com/grand-hyatt/en-US/hangz-grand-hyatt-hangzhou/rooms/2VWK)。

## Docker

仓库根目录的 `compose.yaml` 一键启动 PostgreSQL、API 与两个前端（生产构建）：

```bash
JWT_SECRET=replace-with-a-long-random-string docker compose up --build
```

- 顾客端 <http://localhost:5173>
- 管理端 <http://localhost:5174>
- API <http://localhost:18080>

数据库首次启动为空库，不会写入示例数据：注册管理者账号后自行创建酒店、房型与客房。
数据持久化在 `pgdata` 卷；`docker compose down -v` 会清空。

## Layout

```
cmd/server/            HTTP server entrypoint
internal/auth/         JWT issuing/parsing, bcrypt password helpers
internal/user/         registration, login, profile, password
internal/hotel/        hotel CRUD, manager authorization
internal/room/         room types and physical rooms
internal/availability/ availability search and price quotes
internal/booking/      bookings, cancellation, check-in/out, inventory locking
internal/statistics/   dashboard and occupancy statistics
internal/middleware/   CORS, logging, recovery, JWT auth, role guards
internal/httpx/        response envelope, error model, request helpers
internal/database/     pool + migration runner
migrations/            embedded SQL migrations
api/openapi.yaml       OpenAPI 3.1 contract
```

## API conventions

- All business routes are under `/api/v1`.
- Authentication: `Authorization: Bearer <JWT>`.
- Every response is `{"code":"OK","message":"success","data":...}`;
  failures use a machine code such as `ROOM_NOT_AVAILABLE`, a Chinese
  message and `data: null`.
- Money is a decimal string (`"328.00"`), dates are `YYYY-MM-DD`, system
  timestamps are RFC 3339 with timezone.
- Hotel/room-type/room statuses:
  - hotel: `active` (listed) / `inactive` (delisted)
  - room type: `active` / `inactive`
  - room: `active` / `maintenance` / `inactive`
- Bookings are made against a room type; a physical room is assigned at
  check-in. Inventory is the count of rooms with status `active` minus
  bookings in `confirmed` or `checked_in` whose date range overlaps
  (`existing.check_in < requested.check_out AND existing.check_out > requested.check_in`).
- Booking creation locks the room-type row with `SELECT ... FOR UPDATE`
  before checking inventory, so concurrent requests cannot oversell.
- Customers may cancel a `confirmed` booking only before its check-in date;
  on or after that date the API returns `409 CANCEL_WINDOW_CLOSED`. Managers
  are not limited by this window.
- Check-in is allowed only on or after the booking's check-in date; earlier
  attempts return `409 CHECK_IN_TOO_EARLY`.
- No additional fees are implemented; quote `fees` is always `0.00`.

## Eino Agent

两端右下角的 Agent 入口通过结构化 JSON 调用 `/api/v1/agent/*`。
工具复用现有酒店、库存、报价和订单 HTTP API，不连接数据库。

- 在后端 `.env` 配置 `AGENT_BASE_URL`、`AGENT_MODEL`、`AGENT_API_KEY` 并重启；
  基础地址例如 `https://api.openai.com/v1`，模型须支持工具调用。
  密钥仅留在后端，示例文件不预填模型或密钥。
- 未配置模型时，状态接口返回 `enabled: false`，聊天返回
  `503 AGENT_NOT_CONFIGURED`；普通页面和草稿报价照常可用。
- 顾客工具：真实住宿方案、本人订单、待确认草稿；管理者工具：所属酒店和订单查询。
  订单查询结果脱敏，不向模型提供联系人、电话、特殊要求。
- 工具使用有效期最多两分钟的 `agent:read` 凭证。服务端和工具传输层
  共用默认拒绝的接口白名单；禁止正式下单、支付、取消、增删改、入住退房。
  酒店、订单归属仍由原业务 API 校验，不信任模型传入的身份。
- 参数按 JSON 类型、未知字段、日期、人数、金额、枚举和长度校验；
  单轮最多 6 次模型迭代、10 次工具调用、80 次业务请求，60 秒超时；
  每账号同时一轮，全服务最多八轮。历史最多 16 条、合计 24000 字符。
- 搜索每页最多比较 20 家酒店、返回最多 3 个真实可订方案。
  景点仅匹配公开地址/介绍，距离与未确认偏好须由顾客核对。
- `/agent/booking-drafts` 只校验库存和报价，不落订单、不锁库存。
  顾客核对后点击确认，前端才调用原 `POST /bookings`，
  传入 `expected_total_amount`；事务内价格变化返回 `409 PRICE_CHANGED`，
  必须重新获取报价并再次确认。支付接口尚未接入。
- 两种订单列表均支持 `status`、`booking_no`、`check_in_from`、
  `check_in_to` 和分页；日期范围按入住日筛选，包含两端。

## Verification

```bash
go build ./...
go vet ./...
```

联调时启动 PostgreSQL 和后端，通过注册、创建酒店接口准备自己的数据，
以 `api/openapi.yaml` 为协议参考。
