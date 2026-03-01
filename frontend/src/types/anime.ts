export interface Episode {
  number: number;
  title: string;
  releaseDate: string;
  status: 'Not Downloaded' | 'Downloading' | 'Downloaded';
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

// API Response Types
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
