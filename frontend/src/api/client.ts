import type { AnimeListResponse } from '../types/anime';
import type { Config } from '../types/config';

// 扩展 window 对象以包含基于 API.md 描述的 Wails 运行时
declare global {
  interface Window {
    go?: {
      api?: {
        App?: {
          AddBangumiSubscription(url: string): Promise<string>;
          GetAnimeList(page: number, pageSize: number): Promise<AnimeListResponse>;
          GetConfig(): Promise<Config>;
          SaveConfig(config: Config): Promise<string>;
        };
      };
    };
  }
}

export class ApiClient {
  private isWails: boolean;
  private baseUrl: string = 'http://localhost:8080/api';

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
}

export const apiClient = new ApiClient();
