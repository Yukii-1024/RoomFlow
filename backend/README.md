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
