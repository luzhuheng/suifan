<template>
  <div class="min-h-screen bg-gray-50">
    <NavBar />
    <main class="container mx-auto px-4 py-8">
      <button
        @click="router.back()"
        class="mb-6 !rounded-button whitespace-nowrap bg-white border border-gray-200 text-gray-700 px-4 py-2 rounded-lg hover:bg-gray-100 transition-colors"
      >
        返回上一页
      </button>

      <div v-if="loading" class="flex justify-center items-center h-64">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-500"></div>
      </div>

      <div v-else-if="errorMessage" class="bg-white rounded-xl shadow p-6 text-red-500">
        {{ errorMessage }}
      </div>

      <div v-else class="space-y-6">
        <section class="bg-white rounded-xl shadow p-6">
          <h1 class="text-2xl font-bold text-gray-800 mb-6">{{ bangumiInfo.title || `番剧 ${bangumiId}` }}</h1>
          <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div class="md:col-span-1">
              <img
                v-if="bangumiInfo.posterUrl"
                :src="bangumiInfo.posterUrl"
                :alt="bangumiInfo.title"
                class="w-full max-w-[320px] rounded-xl shadow"
              />
            </div>
            <div class="md:col-span-2">
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
                <div class="bg-gray-50 rounded-lg px-4 py-3">
                  <p class="text-gray-500">放送日期</p>
                  <p class="font-medium text-gray-800">{{ bangumiInfo.broadcastDate || '-' }}</p>
                </div>
                <div class="bg-gray-50 rounded-lg px-4 py-3">
                  <p class="text-gray-500">总集数</p>
                  <p class="font-medium text-gray-800">{{ bangumiInfo.totalEpisodes || '-' }}</p>
                </div>
                <div class="bg-gray-50 rounded-lg px-4 py-3">
                  <p class="text-gray-500">放送开始</p>
                  <p class="font-medium text-gray-800">{{ bangumiInfo.broadcastStart || '-' }}</p>
                </div>
                <div class="bg-gray-50 rounded-lg px-4 py-3">
                  <p class="text-gray-500">官方链接</p>
                  <a
                    v-if="bangumiInfo.officialWebsite"
                    :href="bangumiInfo.officialWebsite"
                    target="_blank"
                    class="font-medium text-blue-600 break-all hover:underline"
                  >
                    {{ bangumiInfo.officialWebsiteText || bangumiInfo.officialWebsite }}
                  </a>
                  <p v-else class="font-medium text-gray-800">-</p>
                </div>
                <div class="bg-gray-50 rounded-lg px-4 py-3 md:col-span-2">
                  <p class="text-gray-500">Bangumi 番组计划链接</p>
                  <a
                    v-if="bangumiInfo.projectLink"
                    :href="bangumiInfo.projectLink"
                    target="_blank"
                    class="font-medium text-blue-600 break-all hover:underline"
                  >
                    {{ bangumiInfo.projectLinkText || bangumiInfo.projectLink }}
                  </a>
                  <p v-else class="font-medium text-gray-800">-</p>
                </div>
              </div>
            </div>
          </div>
        </section>

        <section class="bg-white rounded-xl shadow p-6">
          <p class="text-gray-700 whitespace-pre-line leading-7">{{ bangumiInfo.description || '暂无介绍' }}</p>
        </section>

        <section class="bg-white rounded-xl shadow p-6">
          <h2 class="text-xl font-bold text-gray-800 mb-4">字幕组列表</h2>
          <div v-if="subtitleGroups.length === 0" class="text-gray-500">暂无字幕组信息</div>
          <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-3">
            <div v-for="group in subtitleGroups" :key="group.id" class="bg-gray-50 rounded-lg px-4 py-3">
              <p class="font-medium text-gray-800">{{ group.name }}</p>
              <p class="text-sm text-gray-500 mt-1">更新时间：{{ group.date || '-' }}</p>
            </div>
          </div>
        </section>

        <section class="space-y-5">
          <div
            v-for="group in episodeGroups"
            :key="group.id"
            class="bg-white rounded-xl shadow p-6"
          >
            <div class="flex items-center justify-between gap-3 mb-4">
              <h3 class="text-lg font-bold text-gray-800">{{ group.name }}</h3>
              <div class="flex items-center gap-3">
                <a
                  v-if="group.rssLink"
                  :href="group.rssLink"
                  target="_blank"
                  class="text-sm text-gray-500 hover:text-blue-600 hover:underline"
                >
                  RSS
                </a>
                <button
                  v-if="group.rssLink"
                  @click="handleSubscribe(group.rssLink)"
                  class="text-sm bg-blue-100 text-blue-600 hover:bg-blue-200 px-3 py-1 rounded transition-colors"
                >
                  订阅
                </button>
              </div>
            </div>
            <div v-if="group.episodes.length === 0" class="text-gray-500">暂无条目</div>
            <div v-else class="overflow-x-auto">
              <table class="min-w-full text-sm">
                <thead>
                  <tr class="border-b text-gray-500">
                    <th class="text-left py-2 pr-3">标题</th>
                    <th class="text-left py-2 pr-3">大小</th>
                    <th class="text-left py-2 pr-3">更新时间</th>
                    <th class="text-left py-2 pr-3">下载</th>
                    <th class="text-left py-2">播放</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="(episode, idx) in group.episodes"
                    :key="`${group.id}-${idx}`"
                    class="border-b last:border-b-0"
                  >
                    <td class="py-3 pr-3">
                      <a
                        v-if="episode.detailLink"
                        :href="episode.detailLink"
                        target="_blank"
                        class="text-gray-800 hover:text-blue-600 hover:underline"
                      >
                        {{ episode.title }}
                      </a>
                      <span v-else class="text-gray-800">{{ episode.title }}</span>
                    </td>
                    <td class="py-3 pr-3 text-gray-600">{{ episode.size || '-' }}</td>
                    <td class="py-3 pr-3 text-gray-600">{{ episode.updatedAt || '-' }}</td>
                    <td class="py-3 pr-3">
                      <a
                        v-if="episode.downloadLink"
                        :href="episode.downloadLink"
                        target="_blank"
                        class="text-blue-600 hover:underline"
                      >
                        下载
                      </a>
                    </td>
                    <td class="py-3">
                      <a
                        v-if="episode.playLink"
                        :href="episode.playLink"
                        target="_blank"
                        class="text-blue-600 hover:underline"
                      >
                        播放
                      </a>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </section>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { apiClient } from '../api/client';
import NavBar from '../components/NavBar.vue';

const handleSubscribe = async (rssLink: string) => {
  if (!confirm('确定要订阅该番剧吗？')) {
    return;
  }
  
  try {
    await apiClient.addBangumiSubscription(rssLink);
    alert('订阅成功！');
  } catch (error) {
    console.error('Failed to subscribe:', error);
    alert('订阅失败: ' + (error instanceof Error ? error.message : String(error)));
  }
};

interface BangumiInfo {
  title: string;
  posterUrl: string;
  broadcastDate: string;
  totalEpisodes: string;
  broadcastStart: string;
  officialWebsite: string;
  officialWebsiteText: string;
  projectLink: string;
  projectLinkText: string;
  description: string;
}

interface SubtitleGroup {
  id: string;
  name: string;
  date: string;
}

interface EpisodeItem {
  title: string;
  size: string;
  updatedAt: string;
  detailLink: string;
  downloadLink: string;
  playLink: string;
}

interface EpisodeGroup {
  id: string;
  name: string;
  rssLink: string;
  episodes: EpisodeItem[];
}

const route = useRoute();
const router = useRouter();
const bangumiId = String(route.params.id || '');
const loading = ref(true);
const errorMessage = ref('');
const bangumiInfo = ref<BangumiInfo>({
  title: '',
  posterUrl: '',
  broadcastDate: '',
  totalEpisodes: '',
  broadcastStart: '',
  officialWebsite: '',
  officialWebsiteText: '',
  projectLink: '',
  projectLinkText: '',
  description: ''
});
const subtitleGroups = ref<SubtitleGroup[]>([]);
const episodeGroups = ref<EpisodeGroup[]>([]);

const normalizeText = (value: string | null | undefined): string => {
  return (value || '').replace(/\s+/g, ' ').trim();
};

const toAbsoluteUrl = (value: string | null | undefined): string => {
  if (!value) {
    return '';
  }
  if (value.startsWith('http://') || value.startsWith('https://')) {
    return value;
  }
  return `https://mikanani.me${value}`;
};

const findEpisodeTable = (node: Element): Element | null => {
  let current: Element | null = node.nextElementSibling;
  while (current) {
    if (current.classList.contains('episode-table')) {
      return current;
    }
    if (current.classList.contains('subgroup-text')) {
      return null;
    }
    current = current.nextElementSibling;
  }
  return null;
};

const parseBangumiHtml = (htmlText: string) => {
  const parser = new DOMParser();
  const doc = parser.parseFromString(htmlText, 'text/html');

  const leftContainer = doc.querySelector('.leftbar-container');
  const titleText = normalizeText(leftContainer?.querySelector('.bangumi-title')?.textContent);
  const posterStyle = leftContainer?.querySelector('.bangumi-poster')?.getAttribute('style') || '';
  const posterMatch = posterStyle.match(/url\(['"]?(.+?)['"]?\)/);
  const posterUrl = toAbsoluteUrl(posterMatch?.[1] || '');

  const infoMap = new Map<string, string>();
  leftContainer?.querySelectorAll('.bangumi-info').forEach((item) => {
    const text = normalizeText(item.textContent);
    const parts = text.split('：');
    if (parts.length >= 2) {
      const key = parts[0];
      const value = parts.slice(1).join('：');
      infoMap.set(key, value);
    }
  });

  const officialLinkNode = leftContainer?.querySelector('.bangumi-info a[href^="http"]') as HTMLAnchorElement | null;
  const projectLinkNode = leftContainer?.querySelectorAll('.bangumi-info a[href^="http"]')?.[1] as HTMLAnchorElement | undefined;
  const summary = normalizeText(doc.querySelector('.header2-desc')?.textContent);

  bangumiInfo.value = {
    title: titleText,
    posterUrl,
    broadcastDate: infoMap.get('放送日期') || '',
    totalEpisodes: infoMap.get('总集数') || '',
    broadcastStart: infoMap.get('放送开始') || '',
    officialWebsite: officialLinkNode?.href || '',
    officialWebsiteText: normalizeText(officialLinkNode?.textContent || ''),
    projectLink: projectLinkNode?.href || '',
    projectLinkText: normalizeText(projectLinkNode?.textContent || ''),
    description: summary
  };

  subtitleGroups.value = Array.from(doc.querySelectorAll('.leftbar-item')).map((item) => {
    const anchor = item.querySelector('.subgroup-name');
    return {
      id: (anchor?.getAttribute('data-anchor') || '').replace('#', ''),
      name: normalizeText(anchor?.textContent),
      date: normalizeText(item.querySelector('.date')?.textContent)
    };
  }).filter(group => group.name);

  episodeGroups.value = Array.from(doc.querySelectorAll('.subgroup-text')).map((groupNode) => {
    const id = groupNode.getAttribute('id') || '';
    const subgroupName = normalizeText(groupNode.querySelector('a[href*="/Home/PublishGroup/"]')?.textContent) || `字幕组 ${id}`;
    const rssLink = toAbsoluteUrl((groupNode.querySelector('a[href*="/RSS/Bangumi"]') as HTMLAnchorElement | null)?.getAttribute('href'));
    const tableNode = findEpisodeTable(groupNode);
    const episodes: EpisodeItem[] = [];

    tableNode?.querySelectorAll('tbody tr').forEach((row) => {
      const titleLink = row.querySelector('.magnet-link-wrap') as HTMLAnchorElement | null;
      const title = normalizeText(titleLink?.textContent);
      if (!title) {
        return;
      }

      const cells = row.querySelectorAll('td');
      const downloadHref = (cells[4]?.querySelector('a') as HTMLAnchorElement | null)?.getAttribute('href');
      const playHref = (cells[5]?.querySelector('a') as HTMLAnchorElement | null)?.getAttribute('href');
      episodes.push({
        title,
        size: normalizeText(cells[2]?.textContent),
        updatedAt: normalizeText(cells[3]?.textContent),
        detailLink: toAbsoluteUrl(titleLink?.getAttribute('href')),
        downloadLink: toAbsoluteUrl(downloadHref),
        playLink: toAbsoluteUrl(playHref)
      });
    });

    return {
      id: id || subgroupName,
      name: subgroupName,
      rssLink,
      episodes
    };
  }).filter(group => group.episodes.length > 0 || group.name);
};

const loadBangumiPage = async () => {
  if (!bangumiId) {
    errorMessage.value = '缺少 bangumiId 参数';
    loading.value = false;
    return;
  }

  loading.value = true;
  errorMessage.value = '';
  try {
    const htmlText = await apiClient.getMikanBangumiPage(bangumiId);
    parseBangumiHtml(htmlText);
  } catch (error) {
    errorMessage.value = error instanceof Error ? error.message : '加载失败';
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  loadBangumiPage();
});
</script>
