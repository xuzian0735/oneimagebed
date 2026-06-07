# OneDrive Image Hosting (图床)

基于 Microsoft OneDrive 的图床服务，支持图片上传、自动生成多种格式链接，以及完整的管理后台。

## 功能特性

- **图片上传**：支持拖放、点击选择、Ctrl+V 粘贴上传
- **多种链接格式**：自动生成 URL、Markdown、BBCode、HTML 格式
- **图片管理**：浏览、搜索、批量删除
- **用户系统**：管理员/用户/访客三级权限
- **管理后台**：仪表盘统计、图片管理、用户管理、系统设置
- **OneDrive 集成**：OAuth 2.0 授权，自动 token 刷新，大文件分块上传
- **单二进制部署**：前端嵌入 Go 二进制文件，无需额外 Web 服务器

## 快速开始

### Docker 部署（推荐）

```bash
docker-compose up -d
```

默认访问 http://localhost:8080

### 手动构建

```bash
# 构建前端
cd frontend && npm install && npm run build-only && cd ..

# 构建后端
go mod tidy
go build -o server ./cmd/server

# 运行
./server
```

### 开发模式

```bash
# 终端 1: 启动后端
go run ./cmd/server

# 终端 2: 启动前端开发服务器（支持热重载）
cd frontend && npm install && npm run dev
```

前端开发服务器运行在 http://localhost:3000 ，API 请求自动代理到后端。

## OneDrive 配置

1. 在 [Azure Portal](https://portal.azure.com) 注册应用：
   - 支持账户类型：任何组织目录中的账户和个人 Microsoft 账户
   - 重定向 URI：`http://localhost:8080/api/admin/onedrive/callback`（Web 类型）
   - 权限：`Files.ReadWrite.All`（委托权限）

2. 在管理后台 > 系统设置中填写 Client ID 和 Client Secret

3. 点击"获取授权链接"完成 OAuth 授权

## 配置

配置文件自动创建在 `data/config.json`，支持环境变量覆盖（前缀 `IMG_`）：

| 环境变量 | 说明 | 默认值 |
|---------|------|--------|
| `IMG_SERVER_PORT` | 服务端口 | 8080 |
| `IMG_JWT_SECRET` | JWT 签名密钥 | 自动生成 |
| `IMG_SITE_URL` | 站点 URL | http://localhost:8080 |
| `IMG_ADMIN_TOKEN` | 管理员静态 Token | 自动生成 |
| `IMG_DATA_DIR` | 数据目录 | data/ |
| `IMG_UPLOAD_MAX_SIZE` | 最大上传大小（字节） | 20971520 (20MB) |
| `IMG_DEFAULT_ADMIN_PASSWORD` | 首次启动时 admin 用户的初始密码；为空则自动生成一次性密码 | 自动生成 |
| `IMG_CORS_ALLOW_ORIGINS` | CORS 允许的来源，逗号分隔 | * |
| `IMG_CORS_ALLOW_METHODS` | CORS 允许的方法，逗号分隔 | GET,POST,PUT,DELETE,OPTIONS |
| `IMG_CORS_ALLOW_HEADERS` | CORS 允许的请求头，逗号分隔 | Authorization,Content-Type |
| `IMG_CORS_ALLOW_CREDENTIALS` | CORS 是否允许 credentials；`*` origin 下会自动关闭 | false |

## 默认管理员

首次启动自动创建：
- 用户名：`admin`
- 密码：默认自动生成并仅在首次启动日志中显示；也可通过 `IMG_DEFAULT_ADMIN_PASSWORD` 指定

**首次登录后请立即修改初始密码！**

## 技术栈

- **后端**：Go 1.21 + Gin + GORM + SQLite
- **前端**：Vue 3 + Vite + Element Plus + Pinia
- **存储**：Microsoft OneDrive (Graph API)

## 项目结构

```
├── cmd/server/        # 入口
├── internal/
│   ├── config/        # 配置管理
│   ├── db/            # 数据库
│   ├── handler/       # HTTP 处理器
│   ├── middleware/     # 中间件（认证、CORS）
│   ├── model/         # 数据模型
│   ├── onedrive/      # OneDrive API 客户端
│   ├── router/        # 路由定义
│   ├── service/       # 业务逻辑
│   └── static/        # 前端静态文件服务
├── frontend/          # Vue 3 前端
├── public/            # 前端构建产出（嵌入）
└── Dockerfile
```

## License

MIT
# oneimagebed
