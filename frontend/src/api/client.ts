import type { AnimeListResponse, RSSDetailsResponse, RSSContent, DownloadInfo, AnimeInfo, AutoDownloadTask } from '../types/anime';
import type { Config } from '../types/config';

export interface LogContentResponse {
  path: string;
  content: string;
}

export interface UpdateInfo {
  currentVersion: string;
  latestVersion: string;
  hasUpdate: boolean;
  isSkipped: boolean;
  source: string;
  downloadURL: string;
  assetName: string;
  releaseNotes: string;
  publishedAt: string;
  message: string;
}

// 扩展 window 对象以包含基于 API.md 描述的 Wails 运行时
declare global {
  interface Window {
    go?: {
      api?: {
        App?: {
          AddBangumiSubscription(url: string): Promise<string>;
          DeleteBangumiSubscription(bangumiId: string, deleteFiles: boolean): Promise<string>;
          GetAnimeList(page: number, pageSize: number): Promise<AnimeListResponse>;
          GetAnimeInfo(bangumiId: string): Promise<AnimeInfo>;
          GetBangumiRSSLinks(bangumiId: string): Promise<string[]>;
          GetConfig(): Promise<Config>;
          SaveConfig(config: Config): Promise<string>;
          SetMaxConcurrentDownloads(maxTasks: number): Promise<string>;
          AddAutoDownloadTask(rssLink: string): Promise<string>;
          RemoveAutoDownloadTask(rssLink: string): Promise<string>;
          GetAutoDownloadTasks(): Promise<AutoDownloadTask[]>;
          GetBangumiRSSContent(bangumiId: string): Promise<RSSContent>;
          GetMikanBangumiPage(bangumiId: string): Promise<string>;
          GetRSSDetails(url: string): Promise<RSSDetailsResponse>;
          FetchRSS(url: string): Promise<string>;
          UpdateAnimeFilters(bangumiId: string, include: string, exclude: string): Promise<string>;
          DownloadEpisode(link: string, rssLink: string, animeTitle: string, episodeTitle: string): Promise<string>;
          GetDownloadStatus(magnetLinks: string[]): Promise<Record<string, string>>;
          GetDownloads(): Promise<DownloadInfo[]>;
          PauseDownload(infoHash: string): Promise<string>;
          ResumeDownload(infoHash: string): Promise<string>;
          DeleteDownload(infoHash: string, deleteFiles: boolean): Promise<string>;
          GetLogContent(): Promise<LogContentResponse>;
          ClearLogContent(): Promise<string>;
          CheckForUpdate(): Promise<UpdateInfo>;
          StartUpdate(): Promise<string>;
          SkipUpdateVersion(version: string): Promise<string>;
        };
      };
    };
  }
}

export class ApiClient {
  private isWails: boolean;
  private baseUrl: string = '/api';

  constructor() {
    // 检查 Wails 绑定是否可用
    this.isWails = typeof window.go !== 'undefined' && 
                   typeof window.go.api !== 'undefined' && 
                   typeof window.go.api.App !== 'undefined';
  }

  /**
   * 添加番剧订阅
   * Wails: App.AddBangumiSubscription(url: string)
   * Web: POST /api/subscriptions/bangumi
   */
  async addBangumiSubscription(url: string): Promise<string> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.AddBangumiSubscription(url);
      } catch (err) {
        console.error('Wails AddBangumiSubscription error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/subscriptions/bangumi`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ url }),
      });
      
      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`Failed to add subscription: ${response.status} ${errorText}`);
      }
      
      // API 文档未指定成功时的响应体，假设为字符串或空
      // 但 Wails 返回字符串，所以我们需要返回一致的内容。
      // 如果 Web API 返回 JSON，我们可能需要解析它。
      // 假设它返回类似的确认字符串或 ID。
      return response.text();
    }
  }

  /**
   * 删除番剧订阅
   * Wails: App.DeleteBangumiSubscription(bangumiId: string, deleteFiles: boolean)
   * Web: DELETE /api/subscriptions/bangumi
   */
  async deleteBangumiSubscription(bangumiId: string, deleteFiles: boolean): Promise<string> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.DeleteBangumiSubscription(bangumiId, deleteFiles);
      } catch (err) {
        console.error('Wails DeleteBangumiSubscription error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/subscriptions/bangumi`, {
        method: 'DELETE',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ bangumiId, deleteFiles }),
      });
      
      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`Failed to delete subscription: ${response.status} ${errorText}`);
      }
      
      return response.text();
    }
  }

  /**
   * 获取番剧订阅列表
   * Wails: App.GetAnimeList(page: int, pageSize: int)
   * Web: GET /api/bangumi/list
   */
  async getAnimeList(page: number = 1, pageSize: number = 10): Promise<AnimeListResponse> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.GetAnimeList(page, pageSize);
      } catch (err) {
        console.error('Wails GetAnimeList error:', err);
        throw err;
      }
    } else {
      const params = new URLSearchParams({
        page: page.toString(),
        pageSize: pageSize.toString(),
      });
      
      const response = await fetch(`${this.baseUrl}/bangumi/list?${params}`);
      
      if (!response.ok) {
        throw new Error(`Failed to fetch anime list: ${response.status}`);
      }
      
      return response.json();
    }
  }

  /**
   * 获取番剧详情
   * Wails: App.GetAnimeInfo(bangumiId: string)
   * Web: GET /api/bangumi/info
   */
  async getAnimeInfo(bangumiId: string): Promise<AnimeInfo> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.GetAnimeInfo(bangumiId);
      } catch (err) {
        console.error('Wails GetAnimeInfo error:', err);
        throw err;
      }
    } else {
      const params = new URLSearchParams({
        bangumiId: bangumiId,
      });
      
      const response = await fetch(`${this.baseUrl}/bangumi/info?${params}`);
      
      if (!response.ok) {
        throw new Error(`Failed to fetch anime info: ${response.status}`);
      }
      
      return response.json();
    }
  }

  /**
   * 获取 Bangumi RSS 链接列表链接
   * Wails: App.GetBangumiRSSLinks(bangumiId: string)
   * Web: GET /api/bangumi/rss?bangumiId=123
   */
  async getBangumiRSSLinks(bangumiId: string): Promise<string[]> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.GetBangumiRSSLinks(bangumiId);
      } catch (err) {
        console.error('Wails GetBangumiRSSLinks error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/bangumi/rss?bangumiId=${bangumiId}`);
      if (!response.ok) {
        throw new Error(`Failed to fetch RSS links: ${response.status}`);
      }
      return response.json();
    }
  }

  /**
   * 添加自动下载任务
   * Wails: App.AddAutoDownloadTask(rssLink: string)
   * Web: POST /api/download/auto
   */
  async addAutoDownloadTask(rssLink: string): Promise<string> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.AddAutoDownloadTask(rssLink);
      } catch (err) {
        console.error('Wails AddAutoDownloadTask error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/download/auto`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ rssLink }),
      });
      
      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`Failed to add auto download task: ${response.status} ${errorText}`);
      }
      
      return response.text();
    }
  }

  /**
   * 删除自动下载任务
   * Wails: App.RemoveAutoDownloadTask(rssLink: string)
   * Web: DELETE /api/download/auto
   */
  async removeAutoDownloadTask(rssLink: string): Promise<string> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.RemoveAutoDownloadTask(rssLink);
      } catch (err) {
        console.error('Wails RemoveAutoDownloadTask error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/download/auto`, {
        method: 'DELETE',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ rssLink }),
      });
      
      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`Failed to remove auto download task: ${response.status} ${errorText}`);
      }
      
      return response.text();
    }
  }

  async getAutoDownloadTasks(): Promise<AutoDownloadTask[]> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.GetAutoDownloadTasks();
      } catch (err) {
        console.error('Wails GetAutoDownloadTasks error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/download/auto`);
      if (!response.ok) {
        throw new Error(`Failed to fetch auto download tasks: ${response.status}`);
      }
      return response.json();
    }
  }

  /**
   * 获取 Bangumi RSS 内容 (后端获取链接并请求内容)
   * Wails: App.GetBangumiRSSContent(bangumiId: string)
   * Web: GET /api/bangumi/rss/content?bangumiId=123
   */
  async getBangumiRSSContent(bangumiId: string): Promise<RSSContent> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.GetBangumiRSSContent(bangumiId);
      } catch (err) {
        console.error('Wails GetBangumiRSSContent error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/bangumi/rss/content?bangumiId=${bangumiId}`);
      if (!response.ok) {
        throw new Error(`Failed to fetch RSS content: ${response.status}`);
      }
      return response.json();
    }
  }

  async getMikanBangumiPage(bangumiId: string): Promise<string> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.GetMikanBangumiPage(bangumiId);
      } catch (err) {
        console.error('Wails GetMikanBangumiPage error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/mikan/bangumi/page?bangumiId=${encodeURIComponent(bangumiId)}`);
      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`Failed to fetch mikan bangumi page: ${response.status} ${errorText}`);
      }
      return response.text();
    }
  }

  /**
   * 获取 RSS 详情
   * Wails: App.GetRSSDetails(url: string)
   * Web: GET /api/rss/details?url=...
   */
  async getRSSDetails(url: string): Promise<RSSDetailsResponse> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.GetRSSDetails(url);
      } catch (err) {
        console.error('Wails GetRSSDetails error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/rss/details?url=${encodeURIComponent(url)}`);
      if (!response.ok) {
        throw new Error(`Failed to fetch RSS details: ${response.status}`);
      }
      return response.json();
    }
  }

  /**
   * 获取 RSS 原始内容（代理）
   * Wails: App.FetchRSS(url: string)
   * Web: GET /api/proxy/rss?url=...
   */
  async fetchRSS(url: string): Promise<string> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.FetchRSS(url);
      } catch (err) {
        console.error('Wails FetchRSS error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/proxy/rss?url=${encodeURIComponent(url)}`);
      if (!response.ok) {
        throw new Error(`Failed to fetch RSS content: ${response.status}`);
      }
      return response.text();
    }
  }

  /**
   * 更新番剧过滤条件
   * Wails: App.UpdateAnimeFilters(bangumiId: string, include: string, exclude: string)
   * Web: POST /api/bangumi/filters
   */
  async updateAnimeFilters(bangumiId: string, include: string, exclude: string): Promise<string> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.UpdateAnimeFilters(bangumiId, include, exclude);
      } catch (err) {
        console.error('Wails UpdateAnimeFilters error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/bangumi/filters`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ bangumiId, includeKeywords: include, excludeKeywords: exclude }),
      });
      
      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`Failed to update filters: ${response.status} ${errorText}`);
      }
      
      return response.text();
    }
  }

  /**
   * 获取应用配置
   * Wails: App.GetConfig()
   * Web: GET /api/config
   */
  async getConfig(): Promise<Config> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.GetConfig();
      } catch (err) {
        console.error('Wails GetConfig error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/config`);
      
      if (!response.ok) {
        throw new Error(`Failed to get config: ${response.status}`);
      }
      
      return response.json();
    }
  }

  /**
   * 保存应用配置
   * Wails: App.SaveConfig(config: Config)
   * Web: POST /api/config
   */
  async saveConfig(config: Config): Promise<string> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.SaveConfig(config);
      } catch (err) {
        console.error('Wails SaveConfig error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/config`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(config),
      });
      
      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`Failed to save config: ${response.status} ${errorText}`);
      }
      
      return response.text();
    }
  }

  async setMaxConcurrentDownloads(maxTasks: number): Promise<string> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.SetMaxConcurrentDownloads(maxTasks);
      } catch (err) {
        console.error('Wails SetMaxConcurrentDownloads error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/download/max-concurrent`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ maxTasks }),
      });

      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`Failed to set max concurrent downloads: ${response.status} ${errorText}`);
      }

      return response.text();
    }
  }

  async getLogContent(): Promise<LogContentResponse> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.GetLogContent();
      } catch (err) {
        console.error('Wails GetLogContent error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/logs/content`);
      if (!response.ok) {
        throw new Error(`Failed to get log content: ${response.status}`);
      }
      return response.json();
    }
  }

  /**
   * 清空日志内容
   * Wails: App.ClearLogContent()
   * Web: POST /api/logs/clear
   */
  async clearLogContent(): Promise<string> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.ClearLogContent();
      } catch (err) {
        console.error('Wails ClearLogContent error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/logs/clear`, {
        method: 'POST',
      });
      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`Failed to clear log content: ${response.status} ${errorText}`);
      }
      return response.text();
    }
  }

  async checkForUpdate(): Promise<UpdateInfo> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.CheckForUpdate();
      } catch (err) {
        console.error('Wails CheckForUpdate error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/update/check`);
      if (!response.ok) {
        throw new Error(`Failed to check update: ${response.status}`);
      }
      return response.json();
    }
  }

  async startUpdate(): Promise<string> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.StartUpdate();
      } catch (err) {
        console.error('Wails StartUpdate error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/update/start`, {
        method: 'POST',
      });
      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`Failed to start update: ${response.status} ${errorText}`);
      }
      return response.text();
    }
  }

  async skipUpdateVersion(version: string): Promise<string> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.SkipUpdateVersion(version);
      } catch (err) {
        console.error('Wails SkipUpdateVersion error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/update/skip`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ version }),
      });
      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`Failed to skip update version: ${response.status} ${errorText}`);
      }
      return response.text();
    }
  }

  /**
   * 下载剧集
   * Wails: App.DownloadEpisode(link: string, rssLink: string, animeTitle: string, episodeTitle: string)
   * Web: POST /api/download
   */
  async downloadEpisode(link: string, rssLink: string, animeTitle: string, episodeTitle: string): Promise<string> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.DownloadEpisode(link, rssLink, animeTitle, episodeTitle);
      } catch (err) {
        console.error('Wails DownloadEpisode error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/download`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ link, rssLink, animeTitle, episodeTitle }),
      });
      
      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`Failed to download episode: ${response.status} ${errorText}`);
      }
      
      return response.text();
    }
  }

  /**
   * 批量获取下载状态
   * Wails: App.GetDownloadStatus(magnetLinks: string[])
   * Web: POST /api/download/status
   */
  async getDownloadStatus(magnetLinks: string[]): Promise<Record<string, string>> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.GetDownloadStatus(magnetLinks);
      } catch (err) {
        console.error('Wails GetDownloadStatus error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/download/status`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ magnetLinks }),
      });
      
      if (!response.ok) {
        throw new Error(`Failed to get download status: ${response.status}`);
      }
      
      return response.json();
    }
  }

  /**
   * 获取下载列表
   * Wails: App.GetDownloads()
   * Web: GET /api/downloads
   */
  async getDownloads(): Promise<DownloadInfo[]> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.GetDownloads();
      } catch (err) {
        console.error('Wails GetDownloads error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/downloads`);
      if (!response.ok) {
        throw new Error(`Failed to fetch downloads: ${response.status}`);
      }
      return response.json();
    }
  }

  /**
   * 控制下载任务
   */
  private async controlDownload(infoHash: string, action: 'pause' | 'resume'): Promise<string> {
    if (this.isWails) {
      try {
        if (action === 'pause') {
          return await window.go!.api!.App!.PauseDownload(infoHash);
        } else if (action === 'resume') {
          return await window.go!.api!.App!.ResumeDownload(infoHash);
        }
        return 'Invalid action';
      } catch (err) {
        console.error(`Wails ${action} download error:`, err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/download/control`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ infoHash, action }),
      });
      
      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`Failed to ${action} download: ${response.status} ${errorText}`);
      }
      
      return response.text();
    }
  }

  async pauseDownload(infoHash: string): Promise<string> {
    return this.controlDownload(infoHash, 'pause');
  }

  async resumeDownload(infoHash: string): Promise<string> {
    return this.controlDownload(infoHash, 'resume');
  }

  async deleteDownload(infoHash: string, deleteFiles: boolean): Promise<string> {
    if (this.isWails) {
      try {
        return await window.go!.api!.App!.DeleteDownload(infoHash, deleteFiles);
      } catch (err) {
        console.error('Wails DeleteDownload error:', err);
        throw err;
      }
    } else {
      const response = await fetch(`${this.baseUrl}/download/control`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ infoHash, action: 'delete', deleteFiles }),
      });
      
      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`Failed to delete download: ${response.status} ${errorText}`);
      }
      
      return response.text();
    }
  }
}

export const apiClient = new ApiClient();
