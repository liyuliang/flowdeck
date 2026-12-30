# 云舵 FlowDeck

面向运维的云效（阿里云 DevOps）流水线本地批量控制台。基于 Go + Wails v2 + Vue 3，产物为单个 Windows 可执行文件。

完整功能全集、架构与路线图见 [docs/design.md](docs/design.md)；交互原型（模拟数据，浏览器直接打开）见 [docs/prototype/index.html](docs/prototype/index.html)。

## 当前进度：P0 骨架

- 浏览器 OAuth 2.0 登录云效（授权码 + PKCE S256 + 动态客户端注册 + 本机 loopback 回调）
- 刷新令牌保存在系统凭据管理器（Windows 凭据管理器），访问令牌仅内存缓存并自动续期（访问令牌 24h，刷新令牌 90d）
- 多组织加载与切换（记住上次选择）
- 流水线列表：关键词搜索、分页、多选（为批量操作做准备）

规划：P1 批量运行（分支矩阵/变量）+ 批量终止/重试/跳过 + 批量结果面板；P2 批量人工卡点 + 报表导出 + CLI；P3 运行详情与日志。

## 目录结构

```
flowdeck/
├── main.go                     Wails 入口（窗口与绑定配置）
├── app.go                      暴露给前端的应用方法（登录、组织、流水线）
├── internal/
│   ├── appconfig/              本地配置（站点、client_id、上次选择的组织）
│   ├── secret/                 系统凭据存储封装（go-keyring）
│   ├── oauth/                  元数据发现、动态客户端注册、PKCE、loopback 回调、令牌交换/刷新
│   ├── auth/                   登录态管理：登录、自动续期、退出
│   └── yunxiao/                云效 OpenAPI 客户端（组织列表、流水线列表）
└── frontend/                   Vue 3 + Vite + TypeScript 界面
    └── src/
        ├── App.vue             根组件：按登录态切换页面
        └── components/         LoginView.vue（登录页）、ConsoleView.vue（流水线控制台）
```

## 登录流程

1. 客户端读取 `{BaseURL}/.well-known/oauth-authorization-server` 发现端点（不硬编码）
2. 首次登录时向动态注册端点申请 `client_id`（公共客户端，无 client_secret），缓存在本地配置
3. 在 `http://127.0.0.1:17890/callback` 启动一次性本地回调服务，用系统浏览器打开授权页
4. 用户在浏览器登录并确认授权后重定向回本地回调，校验 `state` 后用 `code` + `code_verifier` 换取令牌
5. 刷新令牌写入系统凭据管理器；接口调用返回 401 时自动用刷新令牌续期并重试一次

说明：云效 OAuth 的 scope 不实际限权，令牌权限等同于授权用户本人；组织 ID 通过 `ListOrganizations` 获取后选择。

本地配置位置：`%AppData%\flowdeck\config.json`（仅含 BaseURL、client_id、回调地址、上次选择的组织，不含令牌）。

## 开发与构建

```bash
# 开发模式（热重载）
wails dev

# 生产构建，产物在 build/bin/flowdeck.exe
wails build

# 运行 Go 单元测试
go test ./...
```

前置条件：Go 1.23+、Node.js、Wails CLI v2、WebView2 Runtime（Windows 10/11 自带）。

## 已知约束 / 待验证

- 回调端口当前固定为 `127.0.0.1:17890`；若被占用会提示释放端口。动态注册对 `redirect_uri` 的精确匹配策略在首次真实登录时验证，必要时调整为自定义 scheme。
- 中心站与 Region 站的 `client_id` 和令牌不通用，当前仅内置中心站（`https://openapi-rdc.aliyuncs.com`）。
- 云效 OpenAPI 存在限流，批量操作（P1）需要并发池与退避重试。
# flowdeck
