<template>
  <div class="min-h-screen bg-gray-50">
    <NavBar @open-add-modal="showAddModal = true" />

    <main class="container mx-auto px-4 py-8">
      <div v-if="loading" class="flex justify-center items-center h-64">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-500"></div>
      </div>

      <div v-else-if="anime" class="bg-white rounded-xl shadow-lg overflow-hidden">
        <div class="p-8">
          <div class="grid grid-cols-1 md:grid-cols-3 gap-8">
            <div class="md:col-span-2">
              <div class="mb-8">
                <div class="flex justify-between items-center mb-6">
                  <h3 class="text-xl font-semibold text-gray-800 flex items-center">
                    <i class="fas fa-list-ol mr-2 text-blue-500"></i> 剧集列表
                  </h3>
                  <div class="flex space-x-3">
                    <button @click="openFilterModal"
                      class="!rounded-button whitespace-nowrap bg-blue-100 text-blue-600 px-4 py-2 rounded-lg hover:bg-blue-200 transition-colors shadow-sm font-medium flex items-center">
                      <i class="fas fa-filter mr-2"></i> 过滤
                    </button>
                    <button @click="downloadAll"
                      class="!rounded-button whitespace-nowrap bg-green-500 text-black px-6 py-2 rounded-lg hover:bg-green-600 transition-colors shadow-sm font-medium">
                      <i class="fas fa-download mr-2"></i> 全部下载
                    </button>
                  </div>
                </div>

                <div class="space-y-4">
                  <div v-if="fetchingEpisodes" class="text-center py-12 text-gray-500">
                    <div class="animate-pulse flex flex-col items-center">
                      <i class="fas fa-spinner fa-spin text-3xl mb-4 text-blue-400"></i>
                      <p>正在获取剧集信息...</p>
                    </div>
                  </div>
                  <div v-else-if="filteredEpisodes.length === 0"
                    class="text-center py-12 bg-gray-50 rounded-xl border-2 border-dashed border-gray-200 text-gray-500">
                    <i class="fas fa-folder-open text-4xl mb-4 opacity-20"></i>
                    <p>暂无符合条件的剧集</p>
                  </div>
                  <div v-else v-for="(episode, index) in filteredEpisodes" :key="index"
                    class="flex items-center justify-between p-4 bg-white border border-gray-100 rounded-xl hover:border-blue-200 hover:shadow-md transition-all group">
                    <div class="flex items-center">
                      <span
                        class="w-10 h-10 flex items-center justify-center bg-blue-50 text-blue-600 rounded-full font-bold mr-4 group-hover:bg-blue-600 group-hover:text-white transition-colors">
                        {{ episode.number }}
                      </span>
                      <div>
                        <h4 class="font-semibold text-gray-800 group-hover:text-blue-600 transition-colors">{{
                          episode.title }}</h4>
                        <p class="text-sm text-gray-500">
                          {{ episode.releaseDate }}
                          <span v-if="episode.size" class="ml-2 text-xs bg-gray-100 px-2 py-0.5 rounded text-gray-600">
                            {{ episode.size }}
                          </span>
                        </p>
                      </div>
                    </div>
                    <div class="flex items-center space-x-4">
                      <span class="px-3 py-1 rounded-full text-xs font-medium"
                        :class="getEpisodeStatusClass(episode.status)">
                        {{ getEpisodeStatusText(episode.status) }}
                      </span>
                      <button v-if="episode.status !== 'Downloaded'" @click="downloadEpisode(episode)"
                        class="!rounded-button whitespace-nowrap bg-blue-500 text-black px-4 py-1.5 rounded-lg text-sm hover:bg-blue-600 transition-colors shadow-sm">
                        <i class="fas fa-download mr-1"></i> 下载
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <div class="space-y-6">
              <div class="relative">
                <img :src="anime.coverImage" alt="Anime Cover"
                  class="w-[400px] h-[560px] object-cover rounded-xl shadow-lg" />
                <div class="absolute top-4 left-4">
                </div>
              </div>

              <h2 class="text-2xl font-bold text-gray-800">{{ anime.title }}</h2>

              <div class="bg-gray-50 rounded-2xl p-6">
                <div class="space-y-3">
                  <button @click="toggleAutoDownload"
                    class="w-full !rounded-button whitespace-nowrap px-4 py-3 rounded-xl transition-all flex items-center justify-center shadow-sm font-medium border"
                    :class="isAutoDownload ? 'bg-purple-50 text-purple-600 border-purple-200 hover:bg-purple-100' : 'bg-purple-600 text-black border-transparent hover:bg-purple-700 shadow-purple-200'">
                    <i class="fas mr-2" :class="isAutoDownload ? 'fa-check-circle' : 'fa-magic'"></i>
                    {{ isAutoDownload ? '已开启自动订阅' : '开启自动订阅' }}
                  </button>
                  <button @click="refreshAnime"
                    class="w-full !rounded-button whitespace-nowrap bg-white border border-gray-200 text-gray-700 px-4 py-3 rounded-xl hover:bg-gray-50 hover:border-gray-300 transition-all flex items-center justify-center shadow-sm font-medium">
                    <i class="fas fa-sync-alt mr-2 text-blue-500"></i> 刷新信息
                  </button>
                  <button @click="openUnsubscribeModal"
                    class="w-full !rounded-button whitespace-nowrap bg-white border border-red-200 text-red-600 px-4 py-3 rounded-xl hover:bg-red-50 hover:border-red-300 transition-all flex items-center justify-center shadow-sm font-medium">
                    <i class="fas fa-trash-alt mr-2"></i> 取消订阅
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div v-else class="text-center py-20">
        <i class="fas fa-exclamation-triangle text-5xl text-yellow-400 mb-4"></i>
        <p class="text-xl text-gray-600">未找到番剧信息</p>
        <button @click="router.push('/')" class="mt-6 text-blue-500 hover:underline">返回首页</button>
      </div>

      <div v-if="showUnsubscribeModal" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
        <div class="bg-white rounded-xl shadow-xl w-full max-w-md p-6">
          <h3 class="text-xl font-bold text-gray-800 mb-3">确认取消订阅</h3>
          <p class="text-sm text-gray-600 mb-6">
            {{ hasDownloadHistory ? '检测到该番剧存在已下载或下载中的剧集，请选择处理方式。' : '确定要取消订阅吗？这将删除订阅信息及自动下载任务。' }}
          </p>
          <div class="space-y-3">
            <button
              v-if="hasDownloadHistory"
              @click="unsubscribe(false)"
              :disabled="unsubscribing"
              class="w-full !rounded-button whitespace-nowrap bg-white border border-gray-200 text-gray-700 px-4 py-3 rounded-xl hover:bg-gray-50 hover:border-gray-300 transition-all flex items-center justify-center shadow-sm font-medium disabled:opacity-60 disabled:cursor-not-allowed"
            >
              保留下载文件
            </button>
            <button
              @click="unsubscribe(hasDownloadHistory)"
              :disabled="unsubscribing"
              class="w-full !rounded-button whitespace-nowrap bg-red-500 text-black px-4 py-3 rounded-xl hover:bg-red-600 transition-all flex items-center justify-center shadow-sm font-medium disabled:opacity-60 disabled:cursor-not-allowed"
            >
              {{ hasDownloadHistory ? '删除下载文件' : '确认取消订阅' }}
            </button>
            <button
              @click="closeUnsubscribeModal"
              :disabled="unsubscribing"
              class="w-full !rounded-button whitespace-nowrap bg-gray-100 text-gray-700 px-4 py-3 rounded-xl hover:bg-gray-200 transition-all flex items-center justify-center shadow-sm font-medium disabled:opacity-60 disabled:cursor-not-allowed"
            >
              取消
            </button>
          </div>
        </div>
      </div>

      <!-- Filter Modal -->
      <div v-if="showFilterModal" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
        <div class="bg-white rounded-xl shadow-xl w-full max-w-md p-6">
          <div class="flex justify-between items-center mb-6">
            <h3 class="text-xl font-bold text-gray-800">设置过滤条件</h3>
            <button @click="closeFilterModal" class="text-gray-500 hover:text-gray-700">
              <i class="fas fa-times"></i>
            </button>
          </div>

          <div class="mb-4">
            <label class="block text-gray-700 text-sm font-bold mb-2">
              必须包含 (逗号分隔)
            </label>
            <input v-model="tempInclude" type="text"
              class="shadow appearance-none border rounded w-full py-2 px-3 text-gray-700 leading-tight focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              placeholder="例如: 1080p, AVC" />
            <p class="text-xs text-gray-500 mt-1">标题必须包含这些关键词中的每一个。</p>
          </div>

          <div class="mb-6">
            <label class="block text-gray-700 text-sm font-bold mb-2">
              必须排除 (逗号分隔)
            </label>
            <input v-model="tempExclude" type="text"
              class="shadow appearance-none border rounded w-full py-2 px-3 text-gray-700 leading-tight focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              placeholder="例如: 720p, MP4" />
            <p class="text-xs text-gray-500 mt-1">标题如果包含任一关键词将被排除。</p>
          </div>

          <div class="flex justify-end space-x-3">
            <button @click="closeFilterModal"
              class="!rounded-button whitespace-nowrap px-4 py-2 bg-gray-100 text-gray-800 rounded-lg hover:bg-gray-200 transition-colors">
              取消
            </button>
            <button @click="saveFilters"
              class="!rounded-button whitespace-nowrap px-4 py-2 bg-blue-500 text-black rounded-lg hover:bg-blue-600 transition-colors shadow-sm">
              保存并应用
            </button>
          </div>
        </div>
      </div>

      <AddSubscriptionModal :show="showAddModal" @close="showAddModal = false" @submit="addSubscription" />
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { apiClient } from '../api/client';
import type { Anime, Episode } from '../types/anime';
import NavBar from '../components/NavBar.vue';
import AddSubscriptionModal from '../components/AddSubscriptionModal.vue';

const route = useRoute();
const router = useRouter();
const bangumiId = route.params.id as string;

const anime = ref<Anime | null>(null);
const episodes = ref<Episode[]>([]);
const rssLink = ref<string>('');
const loading = ref(true);
const fetchingEpisodes = ref(false);
const showAddModal = ref(false);
const isAutoDownload = ref(false);
const showUnsubscribeModal = ref(false);
const unsubscribing = ref(false);

const addSubscription = async (payload: { rssUrl: string; animeTitle: string }) => {
  try {
    await apiClient.addBangumiSubscription(payload.rssUrl);
    showAddModal.value = false;
    alert('订阅添加成功');
  } catch (error) {
    console.error('Failed to add subscription:', error);
    alert('添加订阅失败: ' + error);
  }
};

// Filter related
const includeKeywords = ref('');
const excludeKeywords = ref('');
const showFilterModal = ref(false);
const tempInclude = ref('');
const tempExclude = ref('');

const filteredEpisodes = computed(() => {
  if (!episodes.value.length) return [];

  return episodes.value.filter(ep => {
    const title = ep.title.toLowerCase();

    // Check include (AND logic: must contain all keywords)
    if (includeKeywords.value) {
      const includes = includeKeywords.value.split(/[,，|]/).map(k => k.trim()).filter(k => k);
      if (includes.length > 0) {
        const hasAll = includes.every(k => title.includes(k.toLowerCase()));
        if (!hasAll) return false;
      }
    }

    // Check exclude (OR logic: if contains any, exclude)
    if (excludeKeywords.value) {
      const excludes = excludeKeywords.value.split(/[,，|]/).map(k => k.trim()).filter(k => k);
      if (excludes.length > 0) {
        const hasAny = excludes.some(k => title.includes(k.toLowerCase()));
        if (hasAny) return false;
      }
    }

    return true;
  });
});

const hasDownloadHistory = computed(() => {
  return episodes.value.some(ep => ep.status === 'Downloaded' || ep.status === 'Downloading');
});

const openFilterModal = () => {
  tempInclude.value = includeKeywords.value;
  tempExclude.value = excludeKeywords.value;
  showFilterModal.value = true;
};

const closeFilterModal = () => {
  showFilterModal.value = false;
};

const saveFilters = async () => {
  try {
    await apiClient.updateAnimeFilters(bangumiId, tempInclude.value, tempExclude.value);
    includeKeywords.value = tempInclude.value;
    excludeKeywords.value = tempExclude.value;
    showFilterModal.value = false;
  } catch (err) {
    console.error('Failed to save filters:', err);
    alert('保存过滤条件失败: ' + err);
  }
};

const parseEpisodeNumber = (title: string): number => {
  const match = title.match(/★(\d+)★/) || title.match(/\[(\d+)\]/) || title.match(/\s(\d+)\s/) || title.match(/第(\d+)[话集]/);
  return match && match[1] ? parseInt(match[1], 10) : 0;
};

const fetchAnimeInfo = async () => {
  try {
    const info = await apiClient.getAnimeInfo(bangumiId);
    anime.value = {
      id: info.bangumi_id,
      title: info.title,
      description: info.official_website || '暂无描述',
      coverImage: info.poster_url || '',
      lastUpdated: info.broadcast_date || '',
      status: 'active',
      episodes: []
    };
  } catch (error) {
    console.error('Failed to fetch anime info:', error);
  }
};

const fetchEpisodes = async () => {
  fetchingEpisodes.value = true;
  try {
    const result = await apiClient.getBangumiRSSContent(bangumiId);
    isAutoDownload.value = result.is_auto_download;
    rssLink.value = result.rssLink;
    if (result.include_keywords) includeKeywords.value = result.include_keywords;
    if (result.exclude_keywords) excludeKeywords.value = result.exclude_keywords;
    const xmlText = result.content;
    const parser = new DOMParser();
    const xmlDoc = parser.parseFromString(xmlText, "text/xml");
    const items = xmlDoc.querySelectorAll("item");
    const newEpisodes: Episode[] = [];

    items.forEach((item, index) => {
      const title = item.querySelector("title")?.textContent || "";
      const pubDateStr = item.querySelector("pubDate")?.textContent || "";
      const contentLengthStr = item.querySelector("contentLength")?.textContent || "0";

      let number = parseEpisodeNumber(title);
      if (number === 0) {
        number = items.length - index;
      }

      // 格式化文件大小
      let size = "";
      const bytes = parseInt(contentLengthStr, 10);
      if (bytes > 0) {
        const mb = bytes / (1024 * 1024);
        size = mb.toFixed(0) + " MB";
      }

      // 优先从 enclosure 获取下载链接，其次尝试从 link 获取并拼接 .torrent
      let link = item.querySelector("enclosure")?.getAttribute("url") || "";
      if (!link) {
        const linkNode = item.querySelector("link");
        if (linkNode) {
          const rawLink = linkNode.textContent?.trim() || "";
          if (rawLink) {
            link = rawLink.endsWith(".torrent") ? rawLink : rawLink + ".torrent";
          }
        }
      }

      newEpisodes.push({
        number,
        title,
        link,
        releaseDate: pubDateStr ? new Date(pubDateStr).toLocaleDateString() : "",
        size,
        status: 'Not Downloaded'
      });
    });

    // 获取下载状态
    try {
      const links = newEpisodes.map(e => e.link).filter(l => l);
      if (links.length > 0) {
        const statusMap = await apiClient.getDownloadStatus(links);

        newEpisodes.forEach(ep => {
          const backendStatus = statusMap[ep.link];
          if (backendStatus) {
            switch (backendStatus) {
              case 'completed':
              case 'seeding':
                ep.status = 'Downloaded';
                break;
              case 'downloading':
              case 'metadata':
                ep.status = 'Downloading';
                break;
              case 'paused':
                ep.status = 'Paused';
                break;
              case 'error':
                ep.status = 'Error';
                break;
              default:
                // 如果是 "not_downloaded" 或其他状态，保持默认
                if (backendStatus !== 'not_downloaded') {
                  ep.status = 'Downloading'; // 假设非空即存在
                }
            }
          }
        });
      }
    } catch (err) {
      console.error('Failed to sync download status:', err);
    }

    episodes.value = newEpisodes;
  } catch (error) {
    console.error('Failed to fetch episodes:', error);
  } finally {
    fetchingEpisodes.value = false;
  }
};

onMounted(async () => {
  loading.value = true;
  await fetchAnimeInfo();
  if (anime.value) {
    await fetchEpisodes();
  }
  loading.value = false;
});

const downloadAll = () => {
  console.log('Download all');
};

const downloadEpisode = async (episode: Episode) => {
  if (!episode.link) {
    console.error('No download link for episode:', episode.title);
    return;
  }

  if (!rssLink.value) {
    console.error('No RSS link available');
    alert('无法获取 RSS 订阅链接，无法下载');
    return;
  }

  if (!anime.value) {
    console.error('Anime info not available');
    return;
  }

  try {
    episode.status = 'Downloading';
    await apiClient.downloadEpisode(episode.link, rssLink.value, anime.value.title, episode.title);
    console.log('Download started for:', episode.title);
  } catch (error) {
    console.error('Failed to start download:', error);
    episode.status = 'Not Downloaded';
    // 这里可以添加一个通知提示失败
  }
};

const toggleAutoDownload = async () => {
  if (!rssLink.value) {
    alert('无法获取 RSS 订阅链接，无法进行自动订阅操作');
    return;
  }

  try {
    if (isAutoDownload.value) {
      await apiClient.removeAutoDownloadTask(rssLink.value);
      isAutoDownload.value = false;
      alert('已取消自动订阅');
    } else {
      await apiClient.addAutoDownloadTask(rssLink.value);
      isAutoDownload.value = true;
      alert('自动订阅成功！后台将每小时检查更新并下载符合条件的剧集。');
    }
  } catch (error) {
    console.error('Failed to toggle auto download:', error);
    alert('操作失败: ' + error);
  }
};

const openUnsubscribeModal = () => {
  showUnsubscribeModal.value = true;
};

const closeUnsubscribeModal = () => {
  if (unsubscribing.value) return;
  showUnsubscribeModal.value = false;
};

const unsubscribe = async (deleteFiles: boolean) => {
  if (unsubscribing.value) return;
  unsubscribing.value = true;
  try {
    await apiClient.deleteBangumiSubscription(bangumiId, deleteFiles);
    alert('已取消订阅' + (deleteFiles ? '并删除了文件' : ''));
    showUnsubscribeModal.value = false;
    router.push('/');
  } catch (error) {
    console.error('Failed to unsubscribe:', error);
    alert('取消订阅失败: ' + error);
  } finally {
    unsubscribing.value = false;
  }
};

const refreshAnime = async () => {
  await fetchEpisodes();
};

const getEpisodeStatusClass = (status: string) => {
  switch (status) {
    case 'Downloaded': return 'bg-green-100 text-green-800';
    case 'Downloading': return 'bg-yellow-100 text-yellow-800';
    case 'Paused': return 'bg-orange-100 text-orange-800';
    case 'Error': return 'bg-red-100 text-red-800';
    case 'Not Downloaded': return 'bg-gray-100 text-gray-800';
    default: return 'bg-gray-100 text-gray-800';
  }
};

const getEpisodeStatusText = (status: string) => {
  switch (status) {
    case 'Downloaded': return '已下载';
    case 'Downloading': return '下载中';
    case 'Paused': return '暂停';
    case 'Error': return '错误';
    case 'Not Downloaded': return '未下载';
    default: return status;
  }
};
</script>
