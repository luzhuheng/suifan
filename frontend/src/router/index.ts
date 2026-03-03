import { createRouter, createWebHashHistory } from 'vue-router';
import HomePage from '../pages/HomePage.vue';
import SettingsPage from '../pages/SettingsPage.vue';
import AnimeDetailPage from '../pages/AnimeDetailPage.vue';
import DownloadManagerPage from '../pages/DownloadManagerPage.vue';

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
    path: '/settings',
    name: 'Settings',
    component: SettingsPage,
  },
];

const router = createRouter({
  history: createWebHashHistory(),
  routes,
});

export default router;
