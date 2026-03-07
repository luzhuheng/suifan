export interface Config {
  download_path: string;
  download_speed_limit: number; // KB/s, 0 means unlimited
  max_concurrent_downloads: number;
  open_browser_on_startup: boolean;
}
