# 青鸟 / Halcyon — 桌面端办公即时通讯

面向企业内部协作的桌面 IM 客户端，支持账号体系、通讯录、好友申请与管理，以及单聊 / 群聊、文本 / 图片 / 文件 / 语音消息（本地文件哈希去重）、引用回复 / 转发 / @提及，朋友圈（动态、九宫格图片、点赞、评论、可见范围），以及内置的 AI 助手（类豆包布局，多模型流式对话 / 深度思考 / 图片理解 / 文生图，模型能力由智谱 BigModel 提供）。

## 技术栈

| 层 | 选型 | 说明 |
| --- | --- | --- |
| 桌面壳 | Wails v2 | Go 原生 WebView2 宿主，单 exe 分发，体积小于 Electron |
| 前端 | Vue 3 + TypeScript + Vite | Composition API + `<script setup>` |
| UI | Element Plus + SCSS | 办公场景控件齐全，主题可定制 |
| 状态 | Pinia + vue-router 4 | 按模块拆分 store |
| 后端 | Go 1.22+ / Gin | REST + WebSocket 双通道 |
| ORM | GORM v2 | AutoMigrate + 手写 SQL 迁移双轨 |
| 存储 | MySQL 8.0 | 用户、好友、消息持久化 |
| 缓存 | Redis 7 | 会话 token、验证码、在线状态、未读数 |
| 鉴权 | JWT (HS256) + Refresh Token | Access 2h / Refresh 7d，Redis 白名单可强制下线 |

## 目录一览

```
IM/
├── docs/      设计与接口文档
├── server/    Go 后端服务（独立部署）
└── client/    Wails 桌面客户端（Go 壳 + Vue 前端）
```

## 快速启动

本机已具备的开发环境（便携版，无需 Docker）：

| 组件 | 路径 | 账号 / 端口 |
| --- | --- | --- |
| MySQL 8.0.44 | `D:\Dev\SDK\mysql` | `root / <本机密码>`，3306，数据在 `D:\Dev\Data\mysql` |
| Redis 8.12.2 | `D:\Dev\SDK\redis` | 无密码，6379，数据在 `D:\Dev\Data\redis` |
| 后端 | `server/bin/server.exe` | `http://127.0.0.1:8080` |
| 桌面端 | `client/bin/IMOffice.exe` | Wails + WebView2 |

一键启动 / 停止：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\start-dev.ps1
powershell -ExecutionPolicy Bypass -File .\scripts\stop-dev.ps1
```

重新构建客户端（改完前端后必跑）：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\build-client.ps1
```

> Wails 的应用**必须**带 build tags 编译，否则运行时会提示
> `Wails applications will not build without the correct build tags`：
> `go build -tags "desktop,production" -o bin/IMOffice.exe .`
> 直接执行 `go build .` 得到的产物无法运行。

手动分别启动（调试时）：

```bash
# 后端
cd server && go run ./cmd/server

# 前端浏览器模式（Vite，5173 被占用时换端口）
cd client/frontend && npm run dev -- --port 5199
```

默认后端地址 `http://127.0.0.1:8080`，前端通过 `.env.development` / `.env.production` 的 `VITE_API_BASE` 覆盖。

后端配置：首次运行请把 `server/config/config.yaml.example` 复制为 `server/config/config.yaml` 并填写数据库密码；该文件含本地凭证，已加入 `.gitignore`，不会提交到仓库。也可用 `IM_MYSQL_DSN`、`IM_JWT_SECRET` 等环境变量覆盖。

AI 助手使用智谱 BigModel 的 OpenAI 兼容接口：在 `server/config/config.yaml` 的 `ai.apiKey` 填入智谱 API Key（或用环境变量 `IM_AI_API_KEY` 覆盖），默认模型 `glm-4.5-flash`。免费模型（`glm-4.5-flash`、`glm-4-flash`、`glm-4v-flash`、`glm-4.1v-thinking-flash`、`cogview-3-flash`）可直接使用，其余旗舰模型需账号有余额或资源包，否则会返回余额不足提示。

数据库首次初始化：

```bash
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS im_office DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_0900_ai_ci;"
# 服务端启动时 AutoMigrate 会自动建表，也可手动执行 server/migrations/001_init.sql
```

## 验证

```powershell
# 健康检查
curl http://127.0.0.1:8080/health

# 端到端流程（注册 → 搜索 → 申请 → 同意 → 好友列表 → 改备注 → 删除）
powershell -ExecutionPolicy Bypass -File .\scripts\e2e-test.ps1
```


## 文档索引

- [架构与技术选型](docs/01-架构与技术选型.md)
- [目录结构与职责](docs/02-目录结构.md)
- [数据库设计](docs/03-数据库设计.md)
- [接口设计](docs/04-接口设计.md)
- [UI 设计规范](docs/05-UI设计规范.md)
- [聊天与朋友圈设计](docs/06-聊天与朋友圈设计.md)
- [AI 助手模块设计](docs/07-AI助手设计.md)
