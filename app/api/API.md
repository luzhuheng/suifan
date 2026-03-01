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
interface RSS {
  link: string; // RSS 链接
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

#### 6. 获取 Bangumi 订阅列表
*   **功能**: 分页查询已订阅的 Bangumi 番剧信息。
*   **Wails**: `App.GetAnimeList(page: int, pageSize: int) -> Promise<AnimeListResponse>`
*   **Web API**: `GET /api/bangumi/list?page=1&pageSize=10`
*   **Response**:
    ```json
    {
      "total": 100,
      "items": [ ...AnimeInfo objects... ]
    }
    ```

---

### B. 剧集管理 (Episodes)

#### 1. 获取剧集列表
*   **功能**: 获取指定番剧的剧集列表，支持分页或筛选。
*   **Wails**: `App.GetEpisodes(animeId: number) -> Promise<Episode[]>`
*   **Web API**: `GET /api/episodes?anime_id=1`

#### 2. 手动下载剧集
*   **功能**: 将指定剧集加入下载队列。
*   **Wails**: `App.DownloadEpisode(episodeId: number) -> Promise<boolean>`
*   **Web API**: `POST /api/episodes/:id/download`

#### 3. 标记为已读/忽略
*   **功能**: 忽略该集，不再提示更新。
*   **Wails**: `App.IgnoreEpisode(episodeId: number) -> Promise<void>`
*   **Web API**: `PUT /api/episodes/:id/ignore`

---

### C. 系统/设置 (System)

#### 1. 获取全局设置
*   **功能**: 获取下载路径、自动更新频率等配置。
*   **Wails**: `App.GetConfig() -> Promise<Config>`
*   **Web API**: `GET /api/config`

#### 2. 保存设置
*   **功能**: 更新配置。
*   **Wails**: `App.SaveConfig(config: Config) -> Promise<void>`
*   **Web API**: `POST /api/config`
    *   Body: `{ "download_path": "...", "refresh_interval": 60 }`

---

## 3. 前端调用示例 (伪代码)

```typescript
// api.ts (适配层)

const isWails = window.runtime !== undefined; // 简单判断是否在 Wails 环境

export const api = {
  async getSubscriptions(): Promise<Anime[]> {
    if (isWails) {
      return window.go.api.App.GetSubscriptionList();
    } else {
      const res = await fetch('/api/subscriptions');
      return res.json();
    }
  },

  async addSubscription(url: string): Promise<Anime> {
    if (isWails) {
      return window.go.api.App.AddSubscription(url);
    } else {
      const res = await fetch('/api/subscriptions', {
        method: 'POST',
        body: JSON.stringify({ url })
      });
      return res.json();
    }
  }
}
```
