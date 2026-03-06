import { createRouter, createWebHashHistory } from 'vue-router';
import HomePage from '../pages/HomePage.vue';
import SettingsPage from '../pages/SettingsPage.vue';
import AnimeDetailPage from '../pages/AnimeDetailPage.vue';
import DownloadManagerPage from '../pages/DownloadManagerPage.vue';
import MikanSeasonPage from '../pages/MikanSeasonPage.vue';
import MikanBangumiPage from '../pages/MikanBangumiPage.vue';
import LogsPage from '../pages/LogsPage.vue';
import AutoDownloadPage from '../pages/AutoDownloadPage.vue';

const routes = [
  {
    path: '/',
    name: 'Home',
    component: HomePage,
  },
  {
    path: '/anime/:id',
    name: 'AnimeDetail',
    component: AnimeDetailPage,
  },
  {
    path: '/downloads',
    name: 'Downloads',
    component: DownloadManagerPage,
  },
  {
    path: '/auto-downloads',
    name: 'AutoDownloads',
    component: AutoDownloadPage,
  },
  {
    path: '/settings',
    name: 'Settings',
    component: SettingsPage,
  },
  {
    path: '/logs',
    name: 'Logs',
    component: LogsPage,
  },
  {
    path: '/mikan-season',
    name: 'MikanSeason',
    component: MikanSeasonPage,
  },
  {
    path: '/mikan-bangumi/:id',
    name: 'MikanBangumi',
    component: MikanBangumiPage,
  },
];

const router = createRouter({
  history: createWebHashHistory(),
  routes,
});

export default router;
