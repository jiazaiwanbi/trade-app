# trade-app-backend（课设精简版）

`trade-app-backend` 是一个面向二手交易场景的 Go 后端服务，当前采用模块化单体架构，覆盖从用户注册登录、商品发布，到最小订单闭环的核心能力。

## 当前能力

- 用户注册、登录、JWT Access Token 鉴权
- `GET /api/v1/users/me`
- `PATCH /api/v1/users/me`
- 分类列表
- 商品创建、列表、详情、编辑、我的商品
- 订单创建、支付模拟、发货模拟、收货确认、取消、我的订单
- 健康检查和数据库就绪检查

## 快速开始

### 1. 准备环境变量

复制环境变量模板：

```bash
cp .env.example .env
```

应用启动时会自动尝试加载项目根目录下的 `.env` 文件。

至少确认以下变量存在：

- `JWT_SECRET`
- `POSTGRES_HOST`
- `POSTGRES_PORT`
- `POSTGRES_DB`
- `POSTGRES_USER`
- `POSTGRES_PASSWORD`

### 2. 启动 PostgreSQL

```bash
docker compose up -d
```

### 3. 执行数据库迁移

```bash
go run ./cmd/migrate up
go run ./cmd/migrate version
```

如果需要重置数据库并写入演示数据，可执行：

```bash
go run ./cmd/migrate init
```

该命令会清空当前数据库的 `public` schema，重新建表，并插入：

- `user1@example.com` / `user123`
- `user2@example.com` / `user123`
- `user1` 发布的商品：`自行车`，价格 `500`

预期输出：

```text
version=5 dirty=false
```

### 4. 启动 API

```bash
go run ./cmd/api
```

### 5. 验证健康检查

```bash
curl http://127.0.0.1:8080/healthz
curl http://127.0.0.1:8080/readyz
```

## Docker 方式运行

构建镜像：

```bash
docker build -t trade-app-backend .
```

运行容器时显式注入环境变量：

```bash
docker run --rm -p 8080:8080 --env-file .env trade-app-backend
```

## 前后端一体化 Docker Compose

在项目根目录 `../docker-compose.yml` 中，已经提供了前端（React/Vite）、后端（Go API）、数据库迁移和 PostgreSQL 的一体化编排，并统一只暴露一个 HTTP 端口。

从项目根目录执行：

```bash
docker compose up --build
```

默认访问地址：

```text
http://127.0.0.1:8080
```

说明：

- 前端静态资源由 Nginx 提供
- `/api/*` 请求会反向代理到 Go API
- 数据库迁移会先执行 `go run ./cmd/migrate up`
- 后端服务随后执行 `go run ./cmd/api`

如果需要重置数据库并写入演示数据，可从项目根目录执行：

```bash
docker compose run --rm migrate init
```

## 手动演示模式（`go run` + `pnpm dev`）

课设演示如果需要分别展示前后端启动过程，保留以下手动运行方式：

### 1. 启动数据库

在 `trade-app-backend` 目录执行：

```bash
docker compose up -d postgres
go run ./cmd/migrate init
```

### 2. 启动后端

在 `trade-app-backend` 目录执行：

```bash
go run ./cmd/api
```

后端默认监听：

```text
http://127.0.0.1:8080
```

### 3. 启动前端开发服务器

在 `trade-app-front` 目录执行：

```bash
pnpm install
pnpm dev
```

前端默认监听：

```text
http://127.0.0.1:5173
```

开发模式下仍然使用 Vite 代理转发 `/api`：

- 前端请求路径保持 `/api/v1/*`
- `vite.config.ts` 中已配置代理目标为 `http://localhost:8080`
- `changeOrigin: true` 已保留，兼容你现场用 `pnpm dev` 演示

也就是说：

- Docker 一体化模式：浏览器只访问一个端口 `8080`
- 手动开发模式：浏览器访问 `5173`，Vite 再把 `/api` 转发到后端 `8080`

## 常用命令

```bash
make fmt
make test
make run
make migrate-up
make migrate-down
make migrate-version
make migrate-init
```

## 核心接口

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `GET /api/v1/users/me`
- `PATCH /api/v1/users/me`
- `GET /api/v1/categories`
- `GET /api/v1/listings`
- `GET /api/v1/listings/{id}`
- `POST /api/v1/listings`
- `PATCH /api/v1/listings/{id}`
- `GET /api/v1/users/me/listings`
- `POST /api/v1/orders`
- `POST /api/v1/orders/{id}/cancel`
- `POST /api/v1/orders/{id}/pay`
- `POST /api/v1/orders/{id}/ship`
- `POST /api/v1/orders/{id}/receive`
- `GET /api/v1/users/me/orders`

OpenAPI 文档见：`api/openapi/openapi.yaml`

## 最小联调示例

### 1. 注册卖家和买家

```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "seller@example.com",
  "password": "secret123",
  "nickname": "seller"
}
```

```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "buyer@example.com",
  "password": "secret123",
  "nickname": "buyer"
}
```

### 2. 卖家创建商品

请求头：

```text
Authorization: Bearer <seller_token>
```

```http
POST /api/v1/listings
Content-Type: application/json

{
  "category_id": 1,
  "title": "ThinkPad X1 Carbon",
  "description": "Lightly used business laptop",
  "price_cents": 450000,
  "image_urls": [
    "https://example.com/image-1.jpg",
    "https://example.com/image-2.jpg"
  ],
  "publish": true
}
```

### 3. 买家下单

请求头：

```text
Authorization: Bearer <buyer_token>
```

```http
POST /api/v1/orders
Content-Type: application/json

{
  "listing_id": 1
}
```

### 4. 推进订单状态

- 买家或卖家可取消：`POST /api/v1/orders/{id}/cancel`
- 买家支付模拟：`POST /api/v1/orders/{id}/pay`
- 卖家发货模拟：`POST /api/v1/orders/{id}/ship`
- 买家确认收货：`POST /api/v1/orders/{id}/receive`

## 项目结构

```text
cmd/
  api/                # API 启动入口
  migrate/            # 数据库迁移入口
api/openapi/          # OpenAPI 契约
db/migrations/        # SQL 迁移文件
internal/
  application/        # 用例编排
  domain/             # 领域模型和规则
  platform/           # 配置、日志、数据库、HTTP 基础设施
  repository/         # PostgreSQL 仓储实现
  shared/             # 通用响应和辅助组件
  transport/          # HTTP handler、router、DTO
```

## 注意事项

- `go run ./cmd/api` 会校验 `JWT_SECRET`，未配置时会启动失败。
- `go run ./cmd/migrate up` 需要先确保 PostgreSQL 已启动。
- 当前仓库里部分文件曾出现过 BOM 或错误转码问题；如果再次出现乱码，优先检查编辑器保存编码是否为 UTF-8。

## 管理员与争议系统

### 初始化后的默认管理员

执行 `go run ./cmd/migrate init` 后会新增一个管理员账号：

- `admin@example.com`
- 密码：`admin123`
- 角色：`admin`

普通用户注册后默认角色为 `user`。

### 商品审核流

用户请求上架时，商品状态不再直接进入 `published`，而是进入：

- `pending_review`

管理员审核后：

- 通过：`published`
- 拒绝：`rejected`

相关接口：

- `GET /api/v1/admin/listings`
- `POST /api/v1/admin/listings/{id}/approve`
- `POST /api/v1/admin/listings/{id}/reject`

### 管理员用户管理

相关接口：

- `GET /api/v1/admin/users`
- `GET /api/v1/admin/users/{id}`

### 争议单系统

买家在确认收货后，可以基于订单发起争议单。争议开启后，买卖双方都可以持续追加消息，形成信息流。

用户侧接口：

- `POST /api/v1/orders/{id}/disputes`
- `GET /api/v1/disputes/{id}`
- `POST /api/v1/disputes/{id}/messages`
- `GET /api/v1/users/me/disputes`

管理员接口：

- `GET /api/v1/admin/disputes`
- `POST /api/v1/admin/disputes/{id}/resolve`

裁决规则：

- 买家胜诉：
  - `direct_refund`
  - `return_and_refund`
- 卖家胜诉：
  - `invalid`

### 管理员账户状态管理

管理员现在可以通过接口修改用户状态：

- `PATCH /api/v1/admin/users/{id}`

请求体示例：

```json
{
  "status": "disabled"
}
```

支持状态：

- `active`
- `disabled`

被禁用用户无法继续通过登录接口获取新 token。
