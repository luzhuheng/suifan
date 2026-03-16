# 后端 API 接口文档

本文档定义了前端（Wails GUI 和 Web Server）与后端交互的接口规范。
由于采用 Wails 和 Web Server 双模式：
1. **Wails 模式**: 前端通过 `window.go.api.App` 直接调用后端方法（Promise 风格）。
2. **Web Server 模式**: 前端通过 RESTful API 调用后端接口。

为了统一开发体验，建议在前端封装一层 `ApiClient`，根据运行环境（`wails` 或 `web`）自动切换调用方式。

## 1. 数据模型 (Types)

### Anime (番剧订阅)
```typescript
interface Anime {
  id: number;
  title: string;          // 番剧标题
  rss_url: string;        // RSS 订阅源地址
  filter_regex: string;   // (可选) 自动下载/过滤的正则表达式
  last_update: string;    // 最后更新时间 (ISO 8601)
  episode_count: number;  // 已收录集数
}
```

### Episode (剧集/单集)
```typescript
interface Episode {
  id: number;
  anime_id: number;       // 所属番剧 ID
  title: string;          // 剧集标题 (如 "[字幕组] 某科学的超电磁炮 T - 01 [1080P]")
  link: string;           // 磁力链接或种子地址
  pub_date: string;       // 发布时间 (ISO 8601)
  is_downloaded: boolean; // 是否已下载/在队列中
  status: "pending" | "downloading" | "completed" | "error"; // 下载状态
  file_path: string;      // 本地文件路径 (下载完成后)
}
```

### AnimeInfo (Bangumi 元数据)
```typescript
interface AnimeInfo {
  bangumi_id: string;      // Bangumi ID
  title: string;           // 标题
  broadcast_date: string;  // 放送日期
  total_episodes: string;  // 总集数
  broadcast_start: string; // 放送开始
  official_website: string;// 官方网站
  project_link: string;    // Bangumi番组计划链接
  poster_url: string;      // 海报链接
}
```

### RSS (RSS 订阅链接)
```typescript
interface RSSContent {
  rssLink: string;
  content: string;
  include_keywords?: string;
  exclude_keywords?: string;
  is_auto_download: boolean; // 是否已开启自动下载
}
```

### Config (用户配置)
```typescript
interface Config {
  download_path: string; // 下载路径
  download_speed_limit: number; // 下载限速 (KB/s), 0 为不限速
  max_concurrent_downloads: number; // 最大并发下载任务数, 0 为不限制
  open_browser_on_startup: boolean; // 启动软件时是否自动打开浏览器
  auto_check_update: boolean; // 启动时是否自动检查更新
  github_latest_release_api: string; // GitHub 最新版本接口地址
  gitee_latest_release_api: string; // Gitee 最新版本接口地址
  skipped_update_version: string; // 跳过提醒的版本号
}
```

---

## 2. 接口定义

### A. 订阅管理 (Subscription)

#### 1. 获取订阅列表
*   **功能**: 获取所有已订阅的番剧。
*   **Wails**: `App.GetSubscriptionList() -> Promise<Anime[]>`
*   **Web API**: `GET /api/subscriptions`

#### 2. 添加订阅
*   **功能**: 通过 RSS 链接添加新番订阅。后端会自动解析 RSS 并保存最新的剧集信息。
*   **Wails**: `App.AddSubscription(url: string) -> Promise<Anime>`
*   **Web API**: `POST /api/subscriptions`
    *   Body: `{ "url": "https://example.com/rss.xml" }`

#### 3. 删除订阅
*   **功能**: 删除指定 ID 的订阅（可选是否删除已下载文件）。
*   **Wails**: `App.DeleteSubscription(id: number) -> Promise<void>`
*   **Web API**: `DELETE /api/subscriptions/:id`

#### 4. 刷新订阅
*   **功能**: 强制刷新所有或指定订阅的 RSS 源。
*   **Wails**: `App.RefreshSubscriptions() -> Promise<void>`
*   **Web API**: `POST /api/subscriptions/refresh`

#### 5. 添加 Bangumi 订阅
*   **功能**: 验证并添加 Bangumi RSS 订阅。会自动从 Mikanani 提取 Bangumi ID，并抓取番剧元数据（如未存在）。
*   **Wails**: `App.AddBangumiSubscription(url: string) -> Promise<string>`
*   **Web API**: `POST /api/subscriptions/bangumi`
    *   Body: `{ "url": "https://mikanani.me/RSS/Bangumi?bangumiId=..." }`

#### 5.1 删除 Bangumi 订阅
*   **功能**: 删除指定 Bangumi ID 的订阅。
    *   软删除 `AnimeInfo`（标记为已删除）。
    *   删除 RSS 订阅链接（停止更新）。
    *   删除自动下载任务。
    *   可选：删除已下载的任务和文件。
*   **Wails**: `App.DeleteBangumiSubscription(bangumiId: string, deleteFiles: boolean) -> Promise<string>`
*   **Web API**: `DELETE /api/subscriptions/bangumi`
    *   Body: `{ "bangumiId": "123", "deleteFiles": true }`

#### 6. 获取 Bangumi 订阅列表
*   **功能**: 分页查询已订阅的 Bangumi 番剧信息。
*   **Wails**: `App.GetAnimeList(page: number, pageSize: number) -> Promise<AnimeListResponse>`
*   **Web API**: `GET /api/bangumi/list?page=1&pageSize=10`
*   **Response**:
    ```json
    {
      "total": 100,
      "items": [ ...AnimeInfo objects... ]
    }
    ```

#### 6.1 获取 Bangumi 详情
*   **功能**: 获取指定 Bangumi ID 的番剧元数据。
*   **Wails**: `App.GetAnimeInfo(bangumiId: string) -> Promise<AnimeInfo>`
*   **Web API**: `GET /api/bangumi/info?bangumiId=123`
*   **Response**: `AnimeInfo` object

#### 6.2 获取米卡当季番剧展示 HTML
*   **功能**: 后端代理请求 Mikanani 当季番剧展示接口，返回 HTML 文本，供前端解析并避免浏览器跨域限制。
*   **Wails**: `App.GetBangumiCoverFlowByDayOfWeek(year: string, seasonStr: string) -> Promise<string>`
*   **Web API**: `GET /api/mikan/bangumi/coverflow?year=2026&seasonStr=春`
*   **Response**: `text/html`

#### 6.3 获取米卡番剧详情页 HTML
*   **功能**: 后端代理请求 `Home/Bangumi/{bangumiId}` 页面，返回 HTML 文本，供前端解析番剧信息、字幕组列表与条目数据。
*   **Wails**: `App.GetMikanBangumiPage(bangumiId: string) -> Promise<string>`
*   **Web API**: `GET /api/mikan/bangumi/page?bangumiId=3867`
*   **Response**: `text/html`

#### 7. 获取 Bangumi RSS 链接
*   **功能**: 获取指定 Bangumi ID 下的所有 RSS 链接。
*   **Wails**: `App.GetBangumiRSSLinks(bangumiId: string) -> Promise<string[]>`
*   **Web API**: `GET /api/bangumi/rss?bangumiId=123`

#### 8. 获取 RSS 详情
*   **功能**: 获取指定 RSS URL 的详情（番剧信息和剧集列表）。
*   **Wails**: `App.GetRSSDetails(url: string) -> Promise<RSSDetailsResponse>`
*   **Web API**: `GET /api/rss/details?url=https://example.com/rss.xml`

### B. 配置管理 (Configuration)

#### 1. 获取配置
*   **功能**: 获取当前应用配置。
*   **Wails**: `App.GetConfig() -> Promise<Config>`
*   **Web API**: `GET /api/config`

#### 2. 保存配置
*   **功能**: 保存应用配置。
*   **Wails**: `App.SaveConfig(config: Config) -> Promise<string>`
*   **Web API**: `POST /api/config`
    *   Body: `{ "download_path": "D:\\AnimeDownload", "download_speed_limit": 0, "max_concurrent_downloads": 3, "open_browser_on_startup": true, "auto_check_update": true, "github_latest_release_api": "https://api.github.com/repos/{owner}/{repo}/releases/latest", "gitee_latest_release_api": "https://gitee.com/api/v5/repos/{owner}/{repo}/releases/latest", "skipped_update_version": "" }`

#### 3. 获取启动自动打开浏览器开关
*   **功能**: 获取启动软件时是否自动打开浏览器界面。
*   **Wails**: `App.GetOpenBrowserOnStartup() -> Promise<boolean>`
*   **Web API**: `GET /api/config/open-browser`
    *   Response: `{ "openBrowserOnStartup": true }`

#### 4. 设置启动自动打开浏览器开关
*   **功能**: 设置启动软件时是否自动打开浏览器界面。
*   **Wails**: `App.SetOpenBrowserOnStartup(enabled: boolean) -> Promise<string>`
*   **Web API**: `POST /api/config/open-browser`
    *   Body: `{ "openBrowserOnStartup": true }`

#### 5. 添加自动下载任务
*   **功能**: 添加一个 RSS 链接作为自动下载任务。后端会每小时检查更新并根据过滤条件自动添加下载。
*   **Wails**: `App.AddAutoDownloadTask(rssLink: string) -> Promise<string>`
*   **Web API**: `POST /api/download/auto`
    *   Body: `{ "rssLink": "/Bangumi?bangumiId=3870&subgroupid=1236" }`

#### 6. 删除自动下载任务
*   **功能**: 删除一个自动下载任务。
*   **Wails**: `App.RemoveAutoDownloadTask(rssLink: string) -> Promise<string>`
*   **Web API**: `DELETE /api/download/auto`
    *   Body: `{ "rssLink": "/Bangumi?bangumiId=3870&subgroupid=1236" }`

#### 7. 获取自动下载任务列表
*   **功能**: 获取当前所有自动下载任务。
*   **Wails**: `App.GetAutoDownloadTasks() -> Promise<AutoDownloadTask[]>`
*   **Web API**: `GET /api/download/auto`
*   **Response**:
    ```json
    [
      {
        "ID": 1,
        "CreatedAt": "2026-03-07T12:00:00Z",
        "UpdatedAt": "2026-03-07T12:00:00Z",
        "DeletedAt": null,
        "RSSLink": "/Bangumi?bangumiId=3870&subgroupid=1236",
        "IsActive": true
      }
    ]
    ```

### C. 下载管理 (Download)

#### 1. 开始下载
*   **功能**: 添加磁力链接到下载队列。
*   **Wails**: `App.DownloadEpisode(link: string, rssLink: string, animeTitle: string, episodeTitle: string) -> Promise<string>`
*   **Web API**: `POST /api/download`
    *   Body: `{ "link": "magnet:?xt=urn:btih:...", "rssLink": "https://mikanani.me/...", "animeTitle": "Anime Name", "episodeTitle": "Episode 01" }`

#### 2. 获取下载列表
*   **功能**: 获取所有下载任务的状态。
*   **Wails**: `App.GetDownloads() -> Promise<DownloadInfo[]>`
*   **Web API**: `GET /api/downloads`
*   **Response**:
    ```json
    [
      {
        "infoHash": "...",
        "name": "Filename",
        "progress": 50.5,
        "speed": 102400,
        "totalSize": 104857600,
        "downloaded": 52428800,
        "state": "downloading",
        "peers": 10,
        "rssLink": "https://...",
        "uploadSize": 0
      }
    ]
    ```

#### 2.1 批量获取下载状态
*   **功能**: 传入 Magnet 链接列表，获取对应的下载状态。
*   **Wails**: `App.GetDownloadStatus(magnetLinks: string[]) -> Promise<Record<string, string>>`
*   **Web API**: `POST /api/download/status`
    *   Body: `{ "magnetLinks": ["magnet:?xt=...", "http://..."] }`
    *   Response: `{ "magnet:?xt=...": "downloading", "http://...": "not_downloaded" }`

#### 3. 控制下载
*   **功能**: 暂停或继续下载任务。
*   **Wails**: `App.PauseDownload(infoHash: string)`, `App.ResumeDownload(infoHash: string)`
*   **Web API**: `POST /api/download/control`
    *   Body: `{ "infoHash": "...", "action": "pause" | "resume" }`

#### 6. 删除下载任务
*   **功能**: 删除下载任务，可选择是否删除文件。
*   **Wails**: `App.DeleteDownload(infoHash: string, deleteFiles: boolean) -> Promise<string>`
*   **Web API**: `POST /api/download/control`
    *   Body: `{ "infoHash": "...", "action": "delete", "deleteFiles": true/false }`

#### 4. 设置限速
*   **功能**: 设置全局下载速度限制。
*   **Wails**: `App.SetDownloadSpeedLimit(limitKB: number) -> Promise<string>`
*   **Web API**: `POST /api/download/limit`
    *   Body: `{ "limitKB": 1024 }`

#### 4.1 设置最大并发下载任务数
*   **功能**: 设置下载器同时下载的最大任务数，`0` 表示不限制。
*   **Wails**: `App.SetMaxConcurrentDownloads(maxTasks: number) -> Promise<string>`
*   **Web API**: `POST /api/download/max-concurrent`
    *   Body: `{ "maxTasks": 3 }`

#### 5. 添加自动下载任务
*   **功能**: 添加一个 RSS 链接作为自动下载任务。后端会每小时检查更新并根据过滤条件自动添加下载。
*   **Wails**: `App.AddAutoDownloadTask(rssLink: string) -> Promise<string>`
*   **Web API**: `POST /api/download/auto`
    *   Body: `{ "rssLink": "/Bangumi?bangumiId=3870&subgroupid=1236" }`

### D. 日志管理 (Logs)

#### 1. 获取运行日志内容
*   **功能**: 获取软件运行目录下 `Log` 文件的内容（后端最多返回末尾 512KB）。
*   **Wails**: `App.GetLogContent() -> Promise<{ path: string; content: string }>`
*   **Web API**: `GET /api/logs/content`
*   **Response**:
    ```json
    {
      "path": "D:\\your\\run\\dir\\Log",
      "content": "...log text..."
    }
    ```

#### 2. 清空运行日志内容
*   **功能**: 清空软件运行目录下 `Log` 文件内容。
*   **Wails**: `App.ClearLogContent() -> Promise<string>`
*   **Web API**: `POST /api/logs/clear`
*   **Response**: `"日志已清空"`

### E. 更新管理 (Update)

#### 1. 检查更新
*   **功能**: 从配置的 GitHub/Gitee 更新源检查是否有新版本。
*   **Wails**: `App.CheckForUpdate() -> Promise<UpdateInfo>`
*   **Web API**: `GET /api/update/check`
*   **Response**:
    ```json
    {
      "currentVersion": "1.0.0",
      "latestVersion": "1.0.1",
      "hasUpdate": true,
      "isSkipped": false,
      "source": "github",
      "downloadURL": "https://...",
      "assetName": "suifan-windows-amd64.exe",
      "releaseNotes": "fix: ...",
      "publishedAt": "2026-03-09T12:00:00Z",
      "message": "检测到新版本"
    }
    ```

#### 2. 开始更新
*   **功能**: 下载新版本并触发替换当前可执行文件，随后自动重启程序。
*   **Wails**: `App.StartUpdate() -> Promise<string>`
*   **Web API**: `POST /api/update/start`

#### 3. 跳过版本提醒
*   **功能**: 记录要跳过提醒的版本号。
*   **Wails**: `App.SkipUpdateVersion(version: string) -> Promise<string>`
*   **Web API**: `POST /api/update/skip`
    *   Body: `{ "version": "1.0.1" }`

---

## 3. 发布后执行与验证手册（更新功能）

本节用于指导你在“发布新版本”后，按固定流程执行和验证更新功能是否可用。

### A. 发布前检查清单（必须完成）

#### 1. 版本号注入检查
1. 当前运行版本来源于 `app/api/version.go` 中的 `AppVersion` 变量。
2. 推荐在构建时注入版本号，避免手工改文件：

```bash
go build -ldflags "-H=windowsgui -X anime-rss-downloader/app/api.AppVersion=1.0.1" -o .\release\suifan-windows-amd64.exe .\cmd\server
```

3. 如果不使用 `-X` 注入，程序会使用默认版本 `0.0.0`，可能导致所有线上版本都被识别为“新版本”。

#### 2. 发布资产命名检查
更新服务会优先选择满足以下条件的资产：
1. 文件后缀是 `.exe`
2. 文件名包含 `windows` 或 `win`

建议命名：`suifan-windows-amd64.exe`

#### 3. Release API 地址检查
在软件“设置页”或 `config.json` 中确保以下字段正确：
1. `github_latest_release_api`
2. `gitee_latest_release_api`

示例：
- `https://api.github.com/repos/<owner>/<repo>/releases/latest`
- `https://gitee.com/api/v5/repos/<owner>/<repo>/releases/latest`

#### 4. Tag 版本格式检查
支持 `v1.0.1`、`1.0.1` 等格式，程序会自动归一化比较版本号。
建议统一使用语义化版本：`v主版本.次版本.修订号`。

### B. 发布执行步骤（一次发布完整流程）

#### 1. 构建可执行文件
在项目根目录执行：

```bash
go build -ldflags "-H=windowsgui -X anime-rss-downloader/app/api.AppVersion=1.0.1" -o .\release\suifan-windows-amd64.exe .\cmd\server
```

#### 2. 创建 GitHub/Gitee Release
1. 创建新 Tag（例如 `v1.0.1`）
2. 上传上一步构建产物 `suifan-windows-amd64.exe`
3. 填写 Release Notes（更新说明）
4. 发布后，确认 `releases/latest` 接口可访问

#### 3. 保持旧版本客户端在线
使用旧版本程序（例如 `1.0.0`）启动服务，确保其能访问公网。

### C. 发布后验证流程（建议按顺序）

#### 1. 接口可用性验证（基础）
在旧版本客户端所在机器执行：

```bash
curl http://localhost:8080/api/update/check
```

预期：
1. HTTP 状态码为 `200`
2. 返回 JSON 包含 `currentVersion`、`latestVersion`、`hasUpdate`、`downloadURL`、`assetName`
3. 当发布了更高版本时，`hasUpdate=true`

#### 2. 跳过提醒验证（可选）
执行：

```bash
curl -X POST http://localhost:8080/api/update/skip -H "Content-Type: application/json" -d "{\"version\":\"1.0.1\"}"
```

再次执行检查：

```bash
curl http://localhost:8080/api/update/check
```

预期：
1. 返回 `isSkipped=true`
2. 返回 `hasUpdate=false`
3. `message` 为“该版本已被跳过提醒”

#### 3. 启动更新验证（关键）
执行：

```bash
curl -X POST http://localhost:8080/api/update/start
```

预期行为：
1. 接口返回文本：`正在更新到版本 x.y.z，程序将自动重启`
2. 程序下载新版本到运行目录下 `updates` 目录
3. 程序退出
4. 更新脚本替换旧 exe
5. 新版本自动拉起

#### 4. 更新结果验证（最终）
新版本启动后再次执行：

```bash
curl http://localhost:8080/api/update/check
```

预期：
1. `currentVersion` 已变成发布版本（如 `1.0.1`）
2. `hasUpdate=false`
3. `message` 为“当前已是最新版本”

### D. 托盘菜单验证（Windows）

1. 点击“检查更新”
   - 有更新时日志提示：`发现新版本: x.y.z`
   - 无更新时日志提示：`当前已是最新版本`
2. 点击“立即更新”
   - 行为应与 `POST /api/update/start` 一致

### E. 常见故障与排查

#### 1. 提示“未配置可用的更新源，或更新源不可访问”
排查：
1. 检查 `github_latest_release_api` / `gitee_latest_release_api` 是否为空
2. 浏览器直接访问 `releases/latest` 地址，确认返回 JSON
3. 检查网络代理或防火墙

#### 2. 提示“没有可更新版本”
排查：
1. 新发布版本是否大于当前版本
2. Tag 是否正确（如 `v1.0.1`）
3. 是否误设置了 `skipped_update_version`

#### 3. 提示“更新资源不可用”或“no windows asset in release”
排查：
1. Release 是否上传 `.exe`
2. 资产名称是否包含 `windows`/`win`
3. 下载地址是否可直接访问

#### 4. 程序退出后未重启
排查：
1. 检查运行目录 `updates/update_apply.ps1` 是否生成
2. 检查是否被安全软件拦截脚本执行
3. 检查原 exe 文件是否被占用导致无法替换

#### 5. 更新后版本号不变
排查：
1. 构建时是否使用 `-X anime-rss-downloader/app/api.AppVersion=...`
2. 是否替换了错误的 exe 文件
3. 新进程是否实际从更新后的路径启动
