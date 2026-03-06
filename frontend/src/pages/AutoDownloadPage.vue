<template>
  <div class="min-h-screen bg-gray-50">
    <main class="container mx-auto px-4 py-8">
      <div class="mb-6 flex items-center justify-between">
        <h1 class="text-2xl font-bold text-gray-900">自动下载管理</h1>
        <button
          @click="fetchTasks"
          class="px-4 py-2 bg-blue-600 text-black rounded-lg hover:bg-blue-700 transition-colors"
        >
          刷新
        </button>
      </div>

      <div v-if="loading" class="flex justify-center py-20">
        <LoadingSpinner />
      </div>

      <div v-else class="bg-white rounded-lg shadow overflow-hidden">
        <table class="w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">番剧</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">RSS</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">创建时间</th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">操作</th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-if="tasks.length === 0">
              <td colspan="4" class="px-4 py-10 text-center text-gray-500">暂无自动下载任务</td>
            </tr>
            <tr v-for="task in tasks" :key="task.ID">
              <td class="px-4 py-4 text-sm text-gray-900">{{ getTitle(task.rss_link) }}</td>
              <td class="px-4 py-4 text-sm text-gray-600 break-all">{{ task.rss_link }}</td>
              <td class="px-4 py-4 text-sm text-gray-600">{{ formatDate(task.CreatedAt) }}</td>
              <td class="px-4 py-4 text-right">
                <button
                  @click="removeTask(task.rss_link)"
                  :disabled="deletingSet.has(task.rss_link)"
                  class="text-red-600 hover:text-red-800 disabled:text-gray-400"
                >
                  {{ deletingSet.has(task.rss_link) ? '删除中...' : '删除' }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { apiClient } from '../api/client';
import LoadingSpinner from '../components/LoadingSpinner.vue';
import type { AutoDownloadTask } from '../types/anime';

const tasks = ref<AutoDownloadTask[]>([]);
const loading = ref(false);
const titleMap = ref<Record<string, string>>({});
const deletingSet = ref<Set<string>>(new Set());

const extractBangumiId = (rssLink: string): string | null => {
  try {
    const parsed = new URL(rssLink, 'http://dummy.local');
    const bangumi_id = parsed.searchParams.get('bangumiId');
    console.info("parsed:", parsed);
    console.info("bangumi_id:", bangumi_id);
    // return parsed.searchParams.get('bangumiId');

    return bangumi_id;
  } catch {
    return null;
  }
};

const formatDate = (value: string) => {
  if (!value || value.startsWith('0001')) return '-';
  return new Date(value).toLocaleString();
};

const getTitle = (rssLink: string) => {
  const title = titleMap.value[rssLink];
  if (title) return title;
  const bangumiId = extractBangumiId(rssLink);
  return bangumiId ? `加载中 (${bangumiId})...` : '未知番剧';
};

const loadTitles = async () => {
  for (const task of tasks.value) {
    if (titleMap.value[task.rss_link]) continue;
    const bangumiId = extractBangumiId(task.rss_link);
    if (!bangumiId) {
      titleMap.value[task.rss_link] = '未知番剧';
      continue;
    }
    try {
      const info = await apiClient.getAnimeInfo(bangumiId);
      titleMap.value[task.rss_link] = info.title || `番剧 ${bangumiId}`;
    } catch {
      titleMap.value[task.rss_link] = `未知番剧 (${bangumiId})`;
    }
  }
};

const fetchTasks = async () => {
  loading.value = true;
  try {
    tasks.value = await apiClient.getAutoDownloadTasks();
    await loadTitles();
  } catch (error) {
    console.error('Failed to fetch auto download tasks:', error);
  } finally {
    loading.value = false;
  }
};

const removeTask = async (rssLink: string) => {
  if (deletingSet.value.has(rssLink)) return;
  deletingSet.value.add(rssLink);
  try {
    await apiClient.removeAutoDownloadTask(rssLink);
    tasks.value = tasks.value.filter(item => item.rss_link !== rssLink);
    delete titleMap.value[rssLink];
  } catch (error) {
    console.error('Failed to remove auto download task:', error);
  } finally {
    deletingSet.value.delete(rssLink);
  }
};

onMounted(() => {
  fetchTasks();
});
</script>
