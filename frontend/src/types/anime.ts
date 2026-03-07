export interface Episode {
  number: number;
  title: string;
  link: string;
  releaseDate: string;
  size?: string;
  status: 'Not Downloaded' | 'Downloading' | 'Downloaded' | 'Paused' | 'Error';
}

export interface Anime {
  id: string;
  title: string;
  description: string;
  coverImage: string;
  lastUpdated: string;
  status: 'active' | 'completed' | 'paused';
  episodes: Episode[];
}

// API 响应类型
export interface AnimeInfo {
  bangumi_id: string;
  title: string;
  broadcast_date: string;
  total_episodes: string;
  broadcast_start: string;
  official_website: string;
  project_link: string;
  poster_url: string;
}

export interface AnimeListResponse {
  total: number;
  items: AnimeInfo[];
}

export interface BackendEpisode {
  title: string;
  link: string;
  pub_date: string;
  is_downloaded: boolean;
  file_path: string;
}

export interface BackendAnime {
  ID: number;
  CreatedAt: string;
  UpdatedAt: string;
  DeletedAt: string | null;
  title: string;
  rss_url: string;
  filter_regex: string;
  episodes: BackendEpisode[] | null;
}

export interface RSSDetailsResponse {
  anime: BackendAnime;
  episodes: BackendEpisode[];
}

export interface RSSContent {
  rssLink: string;
  content: string;
  include_keywords?: string;
  exclude_keywords?: string;
  is_auto_download: boolean;
}

export interface AutoDownloadTask {
  ID: number;
  CreatedAt: string;
  UpdatedAt: string;
  DeletedAt: string | null;
  rss_link: string;
  IsActive: boolean;
}

export interface DownloadInfo {
  infoHash: string;
  name: string;
  progress: number;
  speed: number;
  totalSize: number;
  downloaded: number;
  state: string; // "metadata", "downloading", "paused", "completed", "seeding"
  peers: number;
  rssLink: string;
  uploadSize: number;
  createdAt: string;
}
