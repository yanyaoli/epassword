# EPASSWORD

简洁的无状态确定性密码生成工具：输入相同平台名（或关键词）即可得到相同的 16 位高强度密码，无需数据库同步。

项目包含两部分，且算法 **100% 互通**：
- **纯 TypeScript Web 应用**：支持本地/Vercel 部署，纯前端本地计算，适配桌面与移动端。
- **Rust 轻量本地 CLI (`epw`)**：单文件可执行程序（~220 KB），终端一键生成并自动复制到剪贴板，无需打开浏览器。

---

## 核心特性

- **双模式自动切换（支持随时设置/清除个人暗盐）**：
  - **v1 模式（默认，未设暗盐）**：`SHA-256` 映射为 16 位密码，与历史版本 100% 兼容。
  - **v2 模式（设置个人暗盐后自动启用）**：`PBKDF2-HMAC-SHA512`（210,000 次迭代，盐值绑定 `epassword:v2:<平台名>`）+ 确定性字符洗牌，抗离线暴力破解与彩虹表；跨设备填入相同暗盐即可 100% 复现全部密码。
- **两种字符集**：
  - `old`（默认，标准符号）：大小写字母 + 数字 + `!@#$%^&*()_+-=`
  - `new`（简化符号）：大小写字母 + 数字 + `_`
- **隐私友好**：Web 端全程在浏览器本地通过 Web Crypto API 计算，不上传暗盐与输入；个人暗盐可选择「记住在本机浏览器 (`localStorage`)」或「仅本次页面内存有效」。
- **密码学安全随机数**：前后端及 CLI 随机密码生成均使用 CSPRNG（`crypto.getRandomValues` / `crypto.randomInt` / `getrandom`）。

---

## Web 端开发与部署

### 依赖安装与运行

```bash
pnpm install
pnpm run dev        # 编译前端并启动本地 TS 热重载开发服务 (默认端口 3000)
```

### 常用脚本

```bash
pnpm run typecheck  # 严格 TypeScript 类型检查（服务端 + 客户端）
pnpm run build      # 构建 dist/server 与 dist/client/script.js
pnpm run start      # 运行编译后的服务端
pnpm run test       # 运行 v1 兼容性、v2 确定性与前后端一致性测试
```

### API 接口

| 接口 | 说明 |
| :--- | :--- |
| `POST /api/encrypt` | 推荐。JSON Body 传入 `{ "input": "github", "salt": "可选暗盐", "version": "old\|new" }`，避免敏感内容进入 URL 日志 |
| `GET /api/:input` | 返回纯文本密码（兼容旧版）；支持 `?version=new` 及可选请求头 `X-Epassword-Salt` |
| `GET /api/random` | 返回 16 位随机生成密码（支持 `?version=new`） |
| `GET /api/info` | 查看 API 基本信息 |

---

## Rust 本地 CLI (`epw`)

源码位于 [`cli/`](./cli)，与 Web 端 v1/v2 输出逐字一致。

### 安装到本机

```bash
cd cli
cargo test
cargo install --path .
```

### 常用命令

```bash
# 生成密码并自动复制到剪贴板（未设暗盐走 v1，设了暗盐走 v2）
epw github

# 随时设置个人暗盐（省略参数时隐藏输入，不留终端历史）
epw salt set

# 查看暗盐状态 / 清除暗盐恢复 v1
epw salt status
epw salt clear

# 已启用暗盐时，临时用 v1 兼容模式查旧密码
epw github --v1

# 生成密码学安全随机密码并复制
epw --random

# 其他选项
epw github --new       # 使用简化字符集（仅字母、数字与下划线 _）
epw github --no-copy   # 仅输出，不写剪贴板
epw github -q          # 仅输出纯密码（便于脚本管道调用）
```

> 本地暗盐保存在系统配置目录（Windows: `%APPDATA%\epassword\salt`，macOS/Linux: `~/.config/epassword/salt`）。

---

## 项目结构

```text
├── index.html                  # 前端页面
├── static/style.css            # 极简暗色响应式样式
├── src/
│   ├── shared/
│   │   ├── crypto-core.ts      # 前后端共享 v1/v2 核心映射逻辑
│   │   └── crypto.test.ts      # 兼容性与一致性单元测试
│   ├── client/
│   │   ├── crypto.ts           # 浏览器 Web Crypto 封装
│   │   └── main.ts             # 前端交互逻辑（暗盐面板、历史记录、复制等）
│   └── server/
│       ├── crypto.ts           # Node crypto 封装
│       └── index.ts            # Express 服务入口
├── cli/                        # Rust 本地 CLI (epw)
│   ├── Cargo.toml
│   └── src/
│       ├── crypto.rs           # 与 TS 100% 互通的 v1/v2 实现
│       ├── config.rs           # 本机暗盐读写
│       └── main.rs             # CLI 参数解析与剪贴板集成
├── tsconfig*.json              # TypeScript 配置
└── vercel.json                 # Vercel 部署配置
```

## License

MIT
