# OneImageBed

OneImageBed 是一个基于 Microsoft OneDrive 的轻量图床服务。后端使用 Go，前端使用 Vue 3，图片文件存储在 OneDrive，系统负责上传、生成外链、用户管理和后台配置。

项目支持单二进制部署：前端构建产物会嵌入 Go 程序，服务器上通常只需要运行一个二进制文件。

## 功能特性

- 图片上传：支持拖拽、选择文件、粘贴上传。
- 多格式外链：自动生成 URL、Markdown、BBCode、HTML。
- 稳定公开访问：公开图片地址走本站代理，服务端按需刷新 OneDrive 临时下载链接。
- OneDrive 集成：支持 Microsoft Graph OAuth、access token 自动刷新、refresh token 持久化。
- 用户系统：支持管理员、普通用户、访客上传开关。
- 后台管理：图片管理、用户管理、系统设置、OneDrive 授权状态、容量统计。
- SQLite 默认存储：默认使用本地 `data/data.db`，部署简单。
- Docker 部署：提供 `Dockerfile` 和 `docker-compose.yml`。

## 技术栈

- 后端：Go、Gin、GORM、SQLite
- 前端：Vue 3、Vite、Element Plus、Pinia
- 存储：Microsoft OneDrive / Microsoft Graph API

## 目录结构

```text
.
├── cmd/server/              # 服务入口
├── internal/
│   ├── config/              # 配置加载
│   ├── db/                  # 数据库初始化
│   ├── handler/             # HTTP 接口
│   ├── middleware/          # 认证与中间件
│   ├── model/               # 数据模型
│   ├── onedrive/            # OneDrive Graph 客户端
│   ├── router/              # 路由
│   └── service/             # 业务逻辑
├── frontend/                # Vue 前端
├── public/                  # 前端构建产物嵌入目录
├── data/                    # 运行时配置和数据库，默认不提交
├── Dockerfile
└── docker-compose.yml
```

## 快速部署

### 方式一：直接运行二进制

Linux x86_64 服务器只需要上传：

```text
server-linux
```

如果是迁移已有服务，再同时上传：

```text
data/config.json
data/data.db
```

服务器目录建议：

```text
/opt/oneimagebed/
├── server-linux
└── data/
    ├── config.json
    └── data.db
```

启动：

```bash
chmod +x server-linux
./server-linux
```

后台运行示例：

```bash
nohup ./server-linux > app.log 2>&1 &
```

默认监听端口为 `8080`。

### 方式二：Docker Compose

```bash
docker compose up -d
```

默认访问：

```text
http://localhost:8080
```

`docker-compose.yml` 默认把本地 `./data` 挂载到容器 `/app/data`，用于保存配置和数据库。

## 构建

### 构建前端

```bash
cd frontend
npm install
npm run build
cd ..
```

前端产物会输出到：

```text
public/dist/
```

### 构建当前系统后端

```bash
go build -ldflags="-s -w" -o server ./cmd/server
```

### 构建 Linux x86_64 后端

在 Windows、macOS 或 Linux 上交叉编译：

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o server-linux ./cmd/server
```

如果目标是 32 位 x86 Linux：

```bash
GOOS=linux GOARCH=386 CGO_ENABLED=0 go build -ldflags="-s -w" -o server-linux-386 ./cmd/server
```

## 首次启动

程序启动时会自动创建：

```text
data/config.json
data/data.db
```

首次启动会自动创建管理员账号：

```text
用户名：admin
密码：默认随机生成，并只在首次启动日志中输出一次
```

也可以通过环境变量指定首次管理员密码：

```bash
IMG_DEFAULT_ADMIN_PASSWORD='your-password' ./server-linux
```

首次登录后应立即修改管理员密码。

## OneDrive 配置

### 1. 创建 Microsoft Entra ID 应用

在 Azure Portal / Microsoft Entra 管理中心创建应用注册。

建议配置：

```text
支持的账户类型：任何组织目录中的账户和个人 Microsoft 账户
重定向 URI 类型：Web
重定向 URI：http://你的域名或IP:8080/api/admin/onedrive/callback
API 权限：Files.ReadWrite.All
```

如果部署在公网域名下，重定向 URI 示例：

```text
https://img.example.com/api/admin/onedrive/callback
```

### 2. 后台填写配置

登录后台后进入系统设置，填写：

```text
Client ID
Client Secret
Redirect URI
Base Path
Site URL
```

`Site URL` 必须配置为外部可访问地址，否则生成的图片链接会指向错误地址。

### 3. 授权 OneDrive

在后台点击获取授权链接，完成 Microsoft OAuth 授权。授权成功后系统会保存 refresh token，后续 access token 会自动刷新。

## 配置说明

配置文件位于：

```text
data/config.json
```

常用环境变量：

| 变量 | 说明 | 默认值 |
| --- | --- | --- |
| `IMG_SERVER_PORT` | 服务监听端口 | `8080` |
| `IMG_SITE_URL` | 站点外部访问地址 | `http://localhost:8080` |
| `IMG_DATA_DIR` | 数据目录 | 配置文件所在目录 |
| `IMG_JWT_SECRET` | JWT 签名密钥 | 自动生成 |
| `IMG_ADMIN_TOKEN` | 静态管理员 token | 自动生成 |
| `IMG_DEFAULT_ADMIN_PASSWORD` | 首次创建 admin 用户的密码 | 自动生成 |
| `IMG_UPLOAD_MAX_SIZE` | 最大上传大小，单位字节 | `20971520` |
| `IMG_CORS_ALLOW_ORIGINS` | CORS 来源，逗号分隔 | `*` |
| `IMG_CORS_ALLOW_CREDENTIALS` | 是否允许 CORS credentials | `false` |

示例：

```bash
IMG_SERVER_PORT=8080 \
IMG_SITE_URL=https://img.example.com \
IMG_DEFAULT_ADMIN_PASSWORD='change-me' \
./server-linux
```

## 反向代理

Nginx 示例：

```nginx
server {
    listen 80;
    server_name img.example.com;

    client_max_body_size 50m;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

使用反向代理后，后台的 `Site URL` 建议填写外部域名，例如：

```text
https://img.example.com
```

## 数据备份

需要备份的核心文件：

```text
data/config.json
data/data.db
```

其中 `config.json` 和数据库可能包含 token、用户信息和 OneDrive 配置，不要上传到公开仓库或公开目录。

升级程序时通常只需要替换二进制文件：

```text
server-linux
```

不要覆盖服务器上的 `data/`，除非你明确是在恢复备份或迁移数据。

## 常见问题

### 图片上传成功，但过一段时间访问失败

OneDrive 返回的原始下载链接是临时链接，不能直接作为永久外链使用。本项目的公开图片地址应使用：

```text
/api/public/image/{id}/{filename}
```

该地址由服务端代理访问 OneDrive，并按需刷新下载链接。

### 访问图片返回 502

优先检查：

1. OneDrive 授权是否仍然有效。
2. 服务器是否可以访问 Microsoft Graph 和 OneDrive 下载域名。
3. 是否使用了最新版本，旧版本可能未放行新的 OneDrive 下载域名。
4. 后台 `Site URL` 是否配置为正确的外部访问地址。

### 第一次启动后忘记管理员密码

如果没有设置 `IMG_DEFAULT_ADMIN_PASSWORD`，首次密码只会在首次启动日志里输出一次。忘记后可以直接操作数据库重置密码，或备份数据后重新初始化。

### 前端是否需要单独部署

不需要。执行前端构建后，`public/dist` 会被 Go 的 embed 机制打包进后端二进制。服务器通常只需要运行 `server-linux`。

## 开发

后端开发：

```bash
go run ./cmd/server
```

前端开发：

```bash
cd frontend
npm install
npm run dev
```

前端开发服务默认运行在：

```text
http://localhost:3000
```

API 请求会代理到：

```text
http://localhost:8080
```

运行测试：

```bash
go test ./...
```

## License

MIT
