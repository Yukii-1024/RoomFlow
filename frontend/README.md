# RoomFlow Frontend

Vue 3 + TypeScript + Vite。两套界面共用一个工程和一份 API 客户端：

- 顾客端 `/`：查找酒店、查看可订房型、下单、管理预订、账号设置
- 管理端 `/manager`：概览统计、订单与入住退房、客房、房型、酒店设置

设计规范见 [`.omp/AGENTS.md`](.omp/AGENTS.md)，设计令牌在 `tokens.json`（与 `src/styles/base.css` 中的 CSS 变量一一对应）。

## 开发

```bash
npm install
npm run dev   # http://localhost:5173，/api 代理到 localhost:8080
```

需要后端已启动（`cd backend && go run ./cmd/server`），种子账号见 [`backend/README.md`](../backend/README.md)。

## 脚本

| 命令 | 作用 |
|---|---|
| `npm run dev` | 开发服务器 |
| `npm run typecheck` | `vue-tsc --noEmit` |
| `npm run build` | typecheck + 生产构建到 `dist/` |
| `npm run preview` | 预览构建产物 |

## 结构

```
src/
├── api/            类型（types.ts）与 fetch 客户端（client.ts），对应后端 api/openapi.yaml
├── components/ui/  Button、Input、Select、Textarea、Tag、Table、Modal、Toast、Pagination、EmptyState、Loading
├── layouts/        SiteLayout（顾客端）、AdminLayout（管理端侧栏）
├── stores/auth.ts  当前登录用户（模块级单例；token 在 localStorage）
├── router/         路由与守卫（requiresAuth / role / guestOnly）
├── utils/          日期金额格式化、状态枚举中文映射、错误转文案
└── views/
    ├── customer/   Home、HotelDetail、Login、Register、Bookings、BookingDetail、Account
    └── manager/    ManagerIndex、Dashboard、Bookings、Rooms、RoomTypes、HotelSettings
```

## 约定

- 所有响应为 `{ code, message, data }`；`code !== "OK"` 或 HTTP 非 2xx 抛 `ApiError`，由 `reportError` 统一弹 toast。
- 金额是十进制字符串，前端展示用 `formatMoney`，不在客户端做金额运算（下单总价由后端计算）。
- 日期为 `YYYY-MM-DD` 本地日历日，用 `utils/format.ts` 中的 `parseDate`/`addDays`，避免 `new Date(str)` 的 UTC 解析陷阱。
- 路由守卫在每次导航前调用 `auth.load()` 确保用户资料已加载；刷新页面后内存态为空时自动重新拉取 `/users/me`。
