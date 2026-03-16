<template>
  <div class="min-h-screen bg-gray-50">
    <main class="container mx-auto px-4 py-8">
      <div v-if="initialLoading" class="flex justify-center py-20">
        <LoadingSpinner />
      </div>
      <div v-else class="flex gap-6 items-start">
        <!-- Sidebar -->
        <aside
          class="w-64 bg-white rounded-lg shadow p-4 sticky top-4 flex-shrink-0 h-fit overflow-y-auto max-h-[calc(100vh-8rem)]">
          <!-- Total Speed -->
          <div class="mb-6 p-4 bg-blue-50 rounded-lg border border-blue-100">
            <div class="text-2xl font-bold text-blue-600">{{ formatSpeed(totalSpeed) }}</div>
          </div>

          <!-- Status Filter -->
          <h2 class="font-bold mb-2 text-gray-700 px-3">状态</h2>
          <ul class="space-y-1 mb-6">
            <li v-for="status in statusOptions" :key="status.id"
              class="cursor-pointer px-3 py-2 rounded transition-colors flex justify-between items-center"
              :class="selectedStatus === status.id ? 'bg-blue-100 text-blue-700 font-medium' : 'hover:bg-gray-100 text-gray-600'"
              @click="selectedStatus = status.id">
              <span>{{ status.name }}</span>
              <span class="text-xs bg-gray-200 text-gray-600 px-2 py-0.5 rounded-full"
                :class="selectedStatus === status.id ? 'bg-blue-200 text-blue-800' : ''">
                {{ getStatusCount(status.id) }}
              </span>
            </li>

            <li class="px-3 pt-2">
              <button @click="openDeleteAllModal" :disabled="sortedDownloads.length === 0"
                class="w-full px-3 py-2 text-sm font-medium rounded-md bg-red-600 text-black transition-colors hover:bg-red-700 disabled:bg-gray-300 disabled:text-gray-500 disabled:cursor-not-allowed">
                删除全部
              </button>
            </li>
          </ul>

          <!-- Category Filter -->
          <h2 class="font-bold mb-2 text-gray-700 px-3">番剧</h2>
          <ul class="space-y-1">
            <li class="cursor-pointer px-3 py-2 rounded transition-colors flex justify-between items-center"
              :class="selectedCategory === 'all' ? 'bg-blue-100 text-blue-700 font-medium' : 'hover:bg-gray-100 text-gray-600'"
              @click="selectedCategory = 'all'">
              <span>全部</span>
              <span class="text-xs bg-gray-200 text-gray-600 px-2 py-0.5 rounded-full"
                :class="selectedCategory === 'all' ? 'bg-blue-200 text-blue-800' : ''">
                {{ downloads.length }}
              </span>
            </li>
            <li v-for="cat in categories" :key="cat.id"
              class="cursor-pointer px-3 py-2 rounded transition-colors truncate flex justify-between items-center"
              :class="selectedCategory === cat.id ? 'bg-blue-100 text-blue-700 font-medium' : 'hover:bg-gray-100 text-gray-600'"
              @click="selectedCategory = cat.id" :title="cat.name">
              <span class="truncate mr-2">{{ cat.name }}</span>
              <span class="text-xs bg-gray-200 text-gray-600 px-2 py-0.5 rounded-full flex-shrink-0"
                :class="selectedCategory === cat.id ? 'bg-blue-200 text-blue-800' : ''">
                {{ cat.count }}
              </span>
            </li>
          </ul>
        </aside>

        <!-- Main Content -->
        <div class="flex-1 bg-white rounded-lg shadow overflow-hidden min-w-0">

          <div ref="tableContainer" class="relative">
            <table class="w-full divide-y divide-gray-200 table-fixed">
              <colgroup>
                <col v-for="(col, index) in columns" :key="index" :style="{ width: col.width + '%' }" />
              </colgroup>
              <thead class="bg-gray-50">
                <tr>
                  <th v-for="(col, index) in columns" :key="index" scope="col"
                    class="relative px-3 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider select-none group"
                    :class="{ 'text-right': index === columns.length - 1, 'cursor-pointer hover:bg-gray-100': col.sortable }"
                    @click="col.sortable && toggleSort(col.key)">
                    <div class="flex items-center space-x-1" :class="{ 'justify-end': index === columns.length - 1 }">
                      <span>{{ col.label }}</span>
                      <span v-if="col.sortable" class="flex flex-col text-[8px] leading-[8px] text-gray-400">
                        <i class="fas fa-caret-up"
                          :class="{ 'text-blue-600': sortColumn === col.key && sortDirection === 'asc' }"></i>
                        <i class="fas fa-caret-down"
                          :class="{ 'text-blue-600': sortColumn === col.key && sortDirection === 'desc' }"></i>
                      </span>
                    </div>
                    <div v-if="index < columns.length - 1"
                      class="absolute right-0 top-0 bottom-0 w-1 cursor-col-resize hover:bg-blue-400 active:bg-blue-600 z-10"
                      @mousedown.prevent.stop="startResize(index, $event)" @click.stop></div>
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                <tr v-if="downloads.length === 0">
                  <td :colspan="columns.length" class="px-3 py-4 text-center text-gray-500">
                    暂无下载任务
                  </td>
                </tr>
                <tr v-else-if="sortedDownloads.length === 0">
                  <td :colspan="columns.length" class="px-3 py-4 text-center text-gray-500">
                    该分类下暂无任务
                  </td>
                </tr>
                <tr v-for="task in sortedDownloads" :key="task.infoHash">
                  <td class="px-3 py-4 whitespace-nowrap overflow-hidden">
                    <div class="text-sm font-medium text-gray-900 truncate" :title="task.name">{{ task.name }}</div>
                  </td>
                  <td class="px-3 py-4 whitespace-nowrap overflow-hidden">
                    <div class="flex items-center">
                      <div class="w-full bg-gray-200 rounded-full h-2.5 dark:bg-gray-700 mr-2 flex-shrink-0"
                        style="min-width: 40px">
                        <div class="bg-blue-600 h-2.5 rounded-full" :style="{ width: task.progress + '%' }"></div>
                      </div>
                      <span class="text-sm text-gray-500 truncate w-12 text-right">{{ task.progress.toFixed(1)
                        }}%</span>
                    </div>
                  </td>
                  <td class="px-3 py-4 whitespace-nowrap text-sm text-gray-500 overflow-hidden">
                    <div class="truncate" :title="formatSpeed(task.speed)">
                      {{ formatSpeed(task.speed) }}
                    </div>
                  </td>
                  <td class="px-3 py-4 whitespace-nowrap text-sm text-gray-500 overflow-hidden">
                    <div class="truncate" :title="`${formatSize(task.downloaded)} / ${formatSize(task.totalSize)}`">
                      {{ formatSize(task.downloaded) }} / {{ formatSize(task.totalSize) }}
                    </div>
                  </td>
                  <td class="px-3 py-4 whitespace-nowrap overflow-hidden">
                    <span class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full truncate max-w-full"
                      :class="{
                        'bg-green-100 text-green-800': task.state === 'seeding' || task.state === 'completed',
                        'bg-blue-100 text-blue-800': task.state === 'downloading',
                        'bg-yellow-100 text-yellow-800': task.state === 'metadata',
                        'bg-gray-100 text-gray-800': task.state === 'paused'
                      }">
                      {{ formatState(task.state) }}
                    </span>
                  </td>
                  <td class="px-3 py-4 whitespace-nowrap text-sm text-gray-500 overflow-hidden">
                    <div class="truncate" :title="formatDate(task.createdAt)">
                      {{ formatDate(task.createdAt) }}
                    </div>
                  </td>
                  <td class="px-3 py-4 whitespace-nowrap text-right text-sm font-medium space-x-2 overflow-hidden">
                    <div class="truncate flex justify-end space-x-2">
                      <button
                        v-if="task.state === 'downloading' || task.state === 'metadata' || task.state === 'seeding'"
                        @click="pauseTask(task.infoHash)" class="text-yellow-600 hover:text-yellow-900">
                        暂停
                      </button>
                      <button v-if="task.state === 'paused'" @click="resumeTask(task.infoHash)"
                        class="text-blue-600 hover:text-blue-900">
                        继续
                      </button>
                      <button @click="openDeleteModal(task.infoHash)" class="text-red-600 hover:text-red-900">
                        删除
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </main>

    <div v-if="showDeleteModal"
      class="fixed inset-0 bg-gray-600/50 overflow-y-auto h-full w-full z-50 flex items-center justify-center">
      <div class="relative bg-white rounded-lg shadow-xl p-6 w-96">
        <h3 class="text-lg font-medium leading-6 text-gray-900 mb-2">删除确认</h3>
        <p class="text-sm text-gray-500 mb-6">
          {{ isBatchDelete ? `当前筛选下共 ${pendingDeleteInfoHashes.length} 个任务，您想要如何删除？` : '您想要如何删除此任务？' }}
        </p>
        <div class="flex flex-col space-y-3">
          <button @click="confirmDelete(false)"
            class="w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none sm:text-sm">
            仅删除记录
          </button>
          <button @click="confirmDelete(true)"
            class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-red-600 text-base font-medium text-black hover:bg-red-700 focus:outline-none sm:text-sm">
            删除记录和文件
          </button>
          <button @click="showDeleteModal = false"
            class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 text-base font-medium text-gray-500 hover:text-gray-700 focus:outline-none sm:text-sm mt-2">
            取消
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed, watch } from 'vue';
import { apiClient } from '../api/client';
import LoadingSpinner from '../components/LoadingSpinner.vue';
import type { DownloadInfo } from '../types/anime';

const downloads = ref<DownloadInfo[]>([]);
const initialLoading = ref(true);
const showDeleteModal = ref(false);
const taskToDelete = ref<string | null>(null);
const pendingDeleteInfoHashes = ref<string[]>([]);
const isBatchDelete = ref(false);
let timer: number | null = null;
const tableContainer = ref<HTMLElement | null>(null);

// Status logic
const selectedStatus = ref('all');
const statusOptions = [
  { id: 'all', name: '全部' },
  { id: 'downloading', name: '下载中' },
  { id: 'completed', name: '已下载' },
  { id: 'paused', name: '已暂停' },
];

const getStatusCount = (statusId: string) => {
  if (statusId === 'all') return downloads.value.length;
  if (statusId === 'downloading') {
    return downloads.value.filter(d => d.state === 'downloading' || d.state === 'metadata').length;
  }
  if (statusId === 'completed') {
    return downloads.value.filter(d => d.state === 'completed' || d.state === 'seeding').length;
  }
  if (statusId === 'paused') {
    return downloads.value.filter(d => d.state === 'paused').length;
  }
  return 0;
};

// Category logic
const selectedCategory = ref('all');
const categoryTitles = ref<Record<string, string>>({});

const getBangumiIdFromLink = (link: string): string | null => {
  if (!link) return null;
  try {
    // Handle relative URLs by providing a base
    const url = new URL(link, 'http://dummy.com');
    return url.searchParams.get('bangumiId');
  } catch (e) {
    return null;
  }
};

watch(downloads, async (newDownloads) => {
  const ids = new Set<string>();
  newDownloads.forEach(d => {
    const id = getBangumiIdFromLink(d.rssLink);
    if (id) ids.add(id);
  });

  for (const id of ids) {
    if (!categoryTitles.value[id]) {
      try {
        const info = await apiClient.getAnimeInfo(id);
        categoryTitles.value[id] = info.title;
      } catch (e) {
        console.error(`Failed to fetch info for bangumiId ${id}`, e);
        categoryTitles.value[id] = `未知动画 (${id})`;
      }
    }
  }
}, { deep: true });

const categories = computed(() => {
  const categoryStats = new Map<string, number>();

  downloads.value.forEach(d => {
    const id = getBangumiIdFromLink(d.rssLink);
    if (id) {
      let time = new Date(d.createdAt).getTime();
      if (isNaN(time)) time = 0;
      const currentMin = categoryStats.get(id);
      if (currentMin === undefined || time < currentMin) {
        categoryStats.set(id, time);
      }
    }
  });

  // Sort ids based on earliest creation time (ascending: early to late)
  const sortedIds = Array.from(categoryStats.keys()).sort((a, b) => {
    return (categoryStats.get(b) || 0) - (categoryStats.get(a) || 0);
  });

  return sortedIds.map(id => ({
    id,
    name: categoryTitles.value[id] || `加载中 (${id})...`,
    count: downloads.value.filter(d => getBangumiIdFromLink(d.rssLink) === id).length,
    rssLink: downloads.value.find(d => getBangumiIdFromLink(d.rssLink) === id)?.rssLink
  }));
});

// Sorting state
const sortColumn = ref<keyof DownloadInfo>('createdAt');
const sortDirection = ref<'asc' | 'desc'>('desc');

// Column definitions
const columns = ref([
  { label: '名称', width: 30, key: 'name' as keyof DownloadInfo, sortable: true },
  { label: '进度', width: 15, key: 'progress' as keyof DownloadInfo, sortable: true },
  { label: '速度', width: 10, key: 'speed' as keyof DownloadInfo, sortable: true },
  { label: '大小', width: 10, key: 'totalSize' as keyof DownloadInfo, sortable: true },
  { label: '状态', width: 10, key: 'state' as keyof DownloadInfo, sortable: true },
  { label: '创建时间', width: 10, key: 'createdAt' as keyof DownloadInfo, sortable: true },
  { label: '操作', width: 15, key: undefined, sortable: false },
]);

const totalSpeed = computed(() => {
  return downloads.value.reduce((acc, task) => acc + task.speed, 0);
});

// Filtered downloads based on category and status
const filteredDownloads = computed(() => {
  let result = downloads.value;

  // Filter by Category
  if (selectedCategory.value !== 'all') {
    result = result.filter(d => getBangumiIdFromLink(d.rssLink) === selectedCategory.value);
  }

  // Filter by Status
  if (selectedStatus.value !== 'all') {
    if (selectedStatus.value === 'downloading') {
      result = result.filter(d => d.state === 'downloading' || d.state === 'metadata');
    } else if (selectedStatus.value === 'completed') {
      result = result.filter(d => d.state === 'completed' || d.state === 'seeding');
    } else if (selectedStatus.value === 'paused') {
      result = result.filter(d => d.state === 'paused');
    }
  }

  return result;
});

// Computed sorted downloads
const sortedDownloads = computed(() => {
  return [...filteredDownloads.value].sort((a, b) => {
    const col = sortColumn.value;
    const dir = sortDirection.value === 'asc' ? 1 : -1;

    const valA = a[col];
    const valB = b[col];

    if (valA === valB) return 0;

    // Handle string comparison
    if (typeof valA === 'string' && typeof valB === 'string') {
      return valA.localeCompare(valB) * dir;
    }

    // Handle number comparison
    if (typeof valA === 'number' && typeof valB === 'number') {
      return (valA - valB) * dir;
    }

    // Fallback
    return 0;
  });
});

const toggleSort = (columnKey: keyof DownloadInfo | undefined) => {
  if (!columnKey) return;

  if (sortColumn.value === columnKey) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc';
  } else {
    sortColumn.value = columnKey;
    sortDirection.value = 'desc'; // Default to desc for new column
  }
};

// Resize logic
const startResize = (index: number, event: MouseEvent) => {
  if (!tableContainer.value) return;

  const startX = event.clientX;
  const startWidth = columns.value[index].width;
  const nextStartWidth = columns.value[index + 1].width;
  const tableWidth = tableContainer.value.clientWidth;

  const onMouseMove = (e: MouseEvent) => {
    const deltaX = e.clientX - startX;
    const deltaPercent = (deltaX / tableWidth) * 100;

    // Update widths
    let newWidth = startWidth + deltaPercent;
    let nextNewWidth = nextStartWidth - deltaPercent;

    // Constraints (min width 5%)
    if (newWidth < 5) {
      nextNewWidth -= (5 - newWidth);
      newWidth = 5;
    }
    if (nextNewWidth < 5) {
      newWidth -= (5 - nextNewWidth);
      nextNewWidth = 5;
    }

    if (columns.value[index]) {
      columns.value[index].width = newWidth;
    }
    columns.value[index + 1].width = nextNewWidth;
  };

  const onMouseUp = () => {
    document.removeEventListener('mousemove', onMouseMove);
    document.removeEventListener('mouseup', onMouseUp);
    saveColumnWidths();
  };

  document.addEventListener('mousemove', onMouseMove);
  document.addEventListener('mouseup', onMouseUp);
};

// Cookie helpers
const setCookie = (name: string, value: string, days: number = 365) => {
  const d = new Date();
  d.setTime(d.getTime() + (days * 24 * 60 * 60 * 1000));
  const expires = "expires=" + d.toUTCString();
  document.cookie = name + "=" + value + ";" + expires + ";path=/";
};

const getCookie = (name: string): string | null => {
  const nameEQ = name + "=";
  const ca = document.cookie.split(';');
  for (let i = 0; i < ca.length; i++) {
    let c = ca[i];
    while (c.charAt(0) === ' ') c = c.substring(1, c.length);
    if (c.indexOf(nameEQ) === 0) return c.substring(nameEQ.length, c.length);
  }
  return null;
};

const saveColumnWidths = () => {
  const widths = columns.value.map(col => ({
    key: col.key || 'actions',
    width: col.width
  }));
  setCookie('download_column_widths', JSON.stringify(widths));
};

const loadColumnWidths = () => {
  const cookie = getCookie('download_column_widths');
  if (cookie) {
    try {
      const savedWidths = JSON.parse(cookie) as { key: string; width: number }[];
      const widthMap = new Map(savedWidths.map(w => [w.key, w.width]));

      columns.value.forEach(col => {
        const key = col.key || 'actions';
        if (widthMap.has(key)) {
          col.width = widthMap.get(key)!;
        }
      });
    } catch (e) {
      console.error('Failed to parse column widths from cookie', e);
    }
  }
};

const fetchDownloads = async () => {
  try {
    downloads.value = await apiClient.getDownloads();
  } catch (err) {
    console.error('Failed to fetch downloads:', err);
  }
};

const pauseTask = async (infoHash: string) => {
  try {
    await apiClient.pauseDownload(infoHash);
    await fetchDownloads();
  } catch (err) {
    console.error('Failed to pause task:', err);
  }
};

const resumeTask = async (infoHash: string) => {
  try {
    await apiClient.resumeDownload(infoHash);
    await fetchDownloads();
  } catch (err) {
    console.error('Failed to resume task:', err);
  }
};

const openDeleteModal = (infoHash: string) => {
  isBatchDelete.value = false;
  pendingDeleteInfoHashes.value = [];
  taskToDelete.value = infoHash;
  showDeleteModal.value = true;
};

const openDeleteAllModal = () => {
  const currentInfoHashes = sortedDownloads.value.map(task => task.infoHash);
  if (currentInfoHashes.length === 0) return;
  isBatchDelete.value = true;
  pendingDeleteInfoHashes.value = currentInfoHashes;
  taskToDelete.value = null;
  showDeleteModal.value = true;
};

const confirmDelete = async (deleteFiles: boolean) => {
  try {
    if (isBatchDelete.value) {
      if (pendingDeleteInfoHashes.value.length === 0) return;
      await Promise.allSettled(
        pendingDeleteInfoHashes.value.map(infoHash => apiClient.deleteDownload(infoHash, deleteFiles))
      );
    } else {
      if (!taskToDelete.value) return;
      await apiClient.deleteDownload(taskToDelete.value, deleteFiles);
    }
    await fetchDownloads();
  } catch (err) {
    console.error('Failed to delete task(s):', err);
  } finally {
    showDeleteModal.value = false;
    taskToDelete.value = null;
    pendingDeleteInfoHashes.value = [];
    isBatchDelete.value = false;
  }
};

const formatSize = (bytes: number) => {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
};

const formatSpeed = (bytesPerSec: number) => {
  return formatSize(bytesPerSec) + '/s';
};

const formatState = (state: string) => {
  const map: Record<string, string> = {
    'metadata': '获取元数据',
    'downloading': '下载中',
    'paused': '已暂停',
    'completed': '已完成',
    'seeding': '做种中',
  };
  return map[state] || state;
};

const formatDate = (dateStr: string) => {
  if (!dateStr || dateStr.startsWith('0001')) return '-';
  const date = new Date(dateStr);
  return date.toLocaleString();
};

onMounted(async () => {
  loadColumnWidths();
  await fetchDownloads();
  initialLoading.value = false;
  timer = window.setInterval(fetchDownloads, 1000);
});

onUnmounted(() => {
  if (timer) clearInterval(timer);
});
</script>
