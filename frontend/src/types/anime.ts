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
