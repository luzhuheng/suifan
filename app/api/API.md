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
    *   Body: `{ "download_path": "D:\\AnimeDownload", "download_speed_limit": 0, "max_concurrent_downloads": 3, "open_browser_on_startup": true }`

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
