# Anime RSS Downloader

一个基于 Go 和 Wails 的新番 RSS 订阅与下载管理工具。

## 功能特性

- **跨平台支持**: 
  - Windows: 原生 GUI 体验 (Wails)
  - Linux: Headless 模式 + Web 远程访问
- **RSS 订阅**: 自动解析新番 RSS 源
- **下载管理**: 支持磁力链接下载 (集成中)

## 环境要求

- **Go**: 1.21 或更高版本
- **Node.js**: 18 或更高版本
- **Wails CLI**: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`

## 快速开始

### 1. 初始化依赖

```bash
# 下载 Go 依赖
go mod tidy

# 初始化前端 (如果尚未初始化)
cd frontend
# 使用 Vue + TypeScript 模板
npm create vite@latest . -- --template vue-ts
npm install
npm run build
cd ..
```

### 2. 运行 Windows GUI 模式

使用 Wails 开发模式运行：

```bash
wails dev
```

或者构建为 .exe 文件：

```bash
wails build
```

### 3. 运行 Linux Headless (Server) 模式

该模式适用于服务器环境，提供 Web API 接口。

```bash
# 编译服务端
go build -o anime-server ./cmd/server

# 运行
./anime-server
```

访问 API 示例：
`http://localhost:8080/api/add?url=YOUR_RSS_URL`

## 项目结构

- `app/`: Go 核心业务逻辑 (RSS, 下载, 数据库)
- `cmd/`: 程序入口
  - `gui/`: Wails GUI 入口
  - `server/`: Headless Server 入口
- `frontend/`: Vue 3 + TypeScript 前端代码
- `wails.json`: Wails 项目配置

## 下一步开发计划

1.  完善前端 UI (React 组件开发)
2.  实现下载器集成 (对接 Aria2 或内置 Torrent 客户端)
3.  增加定时任务调度 (RSS 自动更新)
