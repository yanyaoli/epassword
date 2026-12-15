# EPASSWORD

简洁的无状态确定性密码生成工具：输入相同平台名（或关键词）即可得到相同的 16 位高强度密码，无需数据库同步。

项目采用 **纯 Go** 实现（桌面端、Web 端、HTTP 服务与 CLI 共用 `internal/crypto` 核心算法）：
- **MyGo 原生 UI（一套代码同时运行于桌面端与 Web 端）**：基于 `github.com/egoist/mygo`（`CGO_ENABLED=0` 零 CGo），桌面端使用系统 GPU 原生绘制（Direct3D 11 / Metal / OpenGL），Web 端编译为 WebAssembly (`web/app.wasm`) 通过 WebGL 2 渲染。
- **Go Web 服务**：通过 `//go:embed web/*` 内嵌 WebAssembly 前端并自动计算内容哈希防缓存，同时提供 REST API，原生支持 **Vercel (Go Framework Preset)** 与 **Docker** 自托管部署。
- **Go 本地 CLI (`epw`)**：位于 `cmd/epw`，支持隐藏输入设置暗盐、终端一键生成密码并自动写入剪贴板，与桌面端 / Web 端输出 **100% 互通**。

---

## 核心特性

- **双模式自动切换（[● 已加盐] / [○ 未加盐]）**：
  - **v1 模式（默认，未加盐）**：`SHA-256` 映射为 16 位密码，与历史版本 100% 兼容。
  - **v2 模式（保存个人暗盐后自动启用）**：`PBKDF2-HMAC-SHA512`（210,000 次迭代，盐值绑定 `epassword:v2:<平台名>`）+ 确定性字符洗牌，抗离线暴力破解与彩虹表；跨端填入相同暗盐即可 100% 复现全部密码。
- **两种字符集（左侧圆点侧边栏点击或页面上下滚动切换）**：
  - **旧版 (`old`，默认)**：大小写字母 + 数字 + `!@#$%^&*()_+-=`
  - **新版 (`new`)**：大小写字母 + 数字 + `!@#$`（仅保留最常用符号）
- **隐私与安全**：
  - 桌面端与 Web (Wasm) 端全程本地计算，不上传输入内容与个人暗盐，且不记录任何输入历史。
  - 个人暗盐默认持久化在本机（Web 端存于浏览器 `localStorage`，桌面端/CLI 存于系统配置目录 `0600` 权限文件）。
  - 服务端不记录明文口令与暗盐日志，API 响应设置 `Cache-Control: no-store`。
  - 随机密码均使用密码学安全随机数（`crypto/rand`）及无偏拒绝采样。

---

## 桌面端与 Web (MyGo) 开发

### 运行桌面端原生 UI

```bash
go run ./cmd/app
```

编译独立桌面端二进制（零 CGo）：

```bash
CGO_ENABLED=0 go build -tags mygo_noinspector -trimpath -ldflags="-s -w" -o epassword-desktop ./cmd/app
```

### 重新构建 Web (Wasm) 前端资源

修改 `internal/uiapp` 或 `internal/crypto` 后，重新构建 `web/app.wasm`：

```bash
# Linux / macOS
GOOS=js GOARCH=wasm go build -tags mygo_noinspector -trimpath -ldflags="-s -w -X github.com/egoist/mygo.production=1" -o web/app.wasm ./cmd/app
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/wasm_exec.js

# Windows PowerShell
$env:GOOS="js"; $env:GOARCH="wasm"; go build -tags mygo_noinspector -trimpath -ldflags="-s -w -X github.com/egoist/mygo.production=1" -o web\app.wasm ./cmd/app; Remove-Item Env:GOOS, Env:GOARCH
Copy-Item "$(go env GOROOT)\lib\wasm\wasm_exec.js" web\wasm_exec.js -Force
```

---

## Web 服务运行与部署

### 本地运行与测试

```bash
go run .            # 启动本地 Web 服务（默认端口 3000，可通过 PORT 指定）
go test ./...       # 运行密码算法、配置、HTTP 接口、CLI 与 MyGo UI 单元测试
```

### Vercel 部署

仓库根目录包含 `go.mod`、`main.go`、`web/*` 与 `vercel.json`（`"framework": "go"`），推送到 Git 后由 Vercel Go 运行时自动构建部署。

### Docker 部署

```bash
docker build -t epassword .
docker run -d --name epassword -p 3000:3000 epassword
```

镜像在构建阶段自动编译 `web/app.wasm` 与服务端二进制，最终产物为极简 `scratch` 镜像，可通过 `-e PORT=8080` 自定义监听端口。

---

## HTTP API 接口

| 接口 | 方法 | 说明 |
| :--- | :--- | :--- |
| `/api/encrypt` | `POST` | **推荐**。JSON Body 传入 `{"input":"github","version":"old\|new","salt":"可选暗盐"}`，避免敏感参数进入 URL 日志 |
| `/api/{input}` | `GET` | 返回纯文本密码；支持 `?version=new` 及可选请求头 `X-Epassword-Salt` |
| `/api/random` | `GET` | 返回 16 位 CSPRNG 随机生成密码（纯文本）；支持 `?version=new` 及 `X-Epassword-Salt` |
| `/api/info` | `GET` | 返回 API 基本信息与调用示例（JSON） |

### 调用示例

```bash
# POST /api/encrypt（推荐）
curl -X POST http://localhost:3000/api/encrypt \
  -H "Content-Type: application/json" \
  -d '{"input":"github","version":"new","salt":"your-personal-salt"}'

# GET /api/{input}
curl "http://localhost:3000/api/github?version=new" \
  -H "X-Epassword-Salt: your-personal-salt"

# GET /api/random
curl "http://localhost:3000/api/random?version=new"
```

---

## Go 本地 CLI (`epw`)

源码位于 [`cmd/epw`](./cmd/epw)，与桌面端 / Web 端输出逐字一致。

### 安装

```bash
go install ./cmd/epw
```

### 常用命令

```bash
epw github             # 生成密码并自动复制到剪贴板
epw salt set           # 隐藏输入设置个人暗盐（启用 v2）
epw salt status        # 查看当前暗盐状态与文件路径
epw salt clear         # 清除个人暗盐恢复 v1
epw github --v1        # 临时使用 v1 兼容模式查询旧密码
epw --random           # 生成随机密码并复制
epw github --new       # 使用新版字符集（仅保留常用符号 !@#$）
epw github --no-copy   # 仅输出，不写剪贴板
epw github -q          # 仅输出纯密码（便于脚本管道调用）
```

> 本地暗盐保存位置：Windows `%APPDATA%\epassword\salt`，macOS `~/Library/Application Support/epassword/salt`，Linux `~/.config/epassword/salt`（权限 `0600`）。

---

## 项目结构

```text
├── go.mod / go.sum             # Go 模块定义与依赖锁定
├── main.go                     # Web 服务入口（//go:embed web/*，监听 PORT）
├── vercel.json                 # Vercel Go Framework Preset 配置
├── Dockerfile                  # 多阶段编译 Wasm + 极简 scratch 运行镜像
├── web/                        # MyGo Wasm Web 前端产物 (index.html, wasm_exec.js, app.wasm)
├── internal/
│   ├── crypto/                 # 共享 v1/v2 核心算法与一致性测试
│   ├── config/                 # 本机暗盐文件读写
│   ├── server/                 # net/http 路由、哈希防缓存与 API 处理
│   └── uiapp/                  # MyGo 原生 UI（桌面端 + Web Wasm 共用）与无头 UI 测试
└── cmd/
    ├── app/                    # MyGo 桌面端 / Web Wasm 统一入口
    └── epw/                    # Go 本地 CLI (epw)
```

## License

MIT
