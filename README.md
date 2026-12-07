# RoomFlow

## 快速部署与使用指南

需要 Go 1.25+、PostgreSQL 15+ 和 Node.js 20.19.x 或 22.12+（含 npm）。

### 1. 准备数据库并启动后端

启动 PostgreSQL。首次部署时，用具有建库权限的 PostgreSQL 账号创建应用角色和数据库：

```bash
createuser -U postgres -W --pwprompt roomflow
createdb -U postgres -W -O roomflow roomflow
```

从仓库根目录进入 `backend`，首次配置时复制模板：

```bash
cd backend
cp .env.example .env
```

在 `backend/.env` 中把 `DATABASE_URL` 改成实际连接串，并设置随机的 `JWT_SECRET`。然后在 `backend` 目录启动：

```bash
go run ./cmd/server
```

后端默认监听 8080，启动时自动迁移数据库。可用 `curl http://localhost:8080/health` 检查。

### 2. 启动顾客端和老板端

从仓库根目录另开终端，安装依赖并启动顾客端：

```bash
cd frontend
npm ci
npm run dev
```

再开一个终端，从仓库根目录启动老板端：

```bash
cd frontend
npm run dev:manager
```

| 入口 | 本地地址 | 常用操作 |
| --- | --- | --- |
| 顾客端 | [localhost:5173](http://localhost:5173) | 查找酒店、查看房型、预订和查询订单 |
| 老板端 | [localhost:5174](http://localhost:5174) | 上架酒店、维护房型和客房、处理入住与退房 |

两个前端默认将 `/api` 转发至 `http://localhost:8080`。如果后端换了端口，启动两个前端时分别用 `API_PROXY_TARGET` 指向新的后端地址。

### 3. 填充数据并体验功能

从仓库根目录另开终端运行：

```bash
cd backend
go run ./cmd/demo
```

先选 `2` 填充酒店、房型、客房和演示账号，再选 `3` 生成订单。选项 `1` 会在输入 `清空` 确认后删除目标库的全部业务数据和注册账号，仅在演示库使用。

| 入口 | 演示账号 |
| --- | --- |
| 顾客端 | `guest@demo.roomflow.test` |
| 老板端 | `manager@demo.roomflow.test` |

两个演示账号的初始密码均为 `RoomFlowDemo2026!`。顾客端登录后可浏览酒店并下单，老板端可在订单列表搜索 `RF-DEMO`。测试步骤见 [演示说明](演示说明.md)。

也可以直接注册账号。新老板账号需要在「我的酒店」创建酒店、录入房型和客房，再到酒店设置上架，顾客端即可浏览。

### 4. 启用 Agent 助手（可选）

在 `backend/.env` 中设置 `AGENT_BASE_URL`、`AGENT_MODEL` 和 `AGENT_API_KEY`，然后重启后端。模型服务需提供支持工具调用的 OpenAI 兼容接口。登录任一端后，可打开右下角的「Agent 助手」。

顾客端可以试问「杭州西湖附近，两人明天住两晚，每晚 650 元以内，优先湖景大床房」。老板端可以查询自己所属酒店的订单，例如「帮我查一下今天有哪些订单要入住」。

### 5. 构建发布产物

在 `backend` 目录执行 `go build -o roomflow-server ./cmd/server` 构建后端。在 `frontend` 目录安装依赖后执行 `npm run build`，生成 `dist/customer/` 和 `dist/manager/`。

部署时分别发布两个前端目录，将各站点的页面路由回退到各自的 `index.html`，并将 `/api` 转发到后端。启动后端时配置目标 PostgreSQL 连接串和 `JWT_SECRET`。

## 项目文档

- [演示说明](演示说明.md)
- [后端开发与 API 说明](backend/README.md)
- [前端开发与构建说明](frontend/README.md)
- [OpenAPI 接口定义](backend/api/openapi.yaml)
