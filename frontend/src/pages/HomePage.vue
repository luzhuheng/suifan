<template>
  <div class="app-container bg-gray-50 min-h-screen">
    <!-- 导航栏 -->
    <NavBar @open-add-modal="showAddModal = true" />

    <!-- 主要内容 -->
    <main class="container mx-auto px-8 py-10">
      <!-- 动漫列表 -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
        <AnimeCard 
          v-for="anime in animeList" 
          :key="anime.id"
          :anime="anime"
          @click="viewAnimeDetails(anime)"
        />
      </div>
    </main>

    <!-- 添加订阅模态框 -->
    <AddSubscriptionModal 
      :show="showAddModal" 
      @close="showAddModal = false"
      @submit="addSubscription"
    />

    <!-- 动漫详情视图 -->
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import NavBar from '../components/NavBar.vue';
import AnimeCard from '../components/AnimeCard.vue';
import AddSubscriptionModal from '../components/AddSubscriptionModal.vue';
import type { Anime } from '../types/anime';
import { apiClient } from '../api/client';

const router = useRouter();
const showAddModal = ref(false);
const animeList = ref<Anime[]>([]);

const addSubscription = async (payload: { rssUrl: string; animeTitle: string }) => {
  try {
    await apiClient.addBangumiSubscription(payload.rssUrl);
    showAddModal.value = false;
    await fetchAnimeList();
  } catch (error) {
    console.error('Failed to add subscription:', error);
    alert('Failed to add subscription. Please check the console for details.');
  }
};

const fetchAnimeList = async () => {
  try {
    const res = await apiClient.getAnimeList(1, 100);
    animeList.value = res.items.map(info => ({
      id: info.bangumi_id,
      title: info.title,
      description: info.official_website || '暂无描述',
      coverImage: info.poster_url || '',
      lastUpdated: info.broadcast_date || '',
      status: 'active',
      episodes: [] // API 列表中未返回剧集
    }));
  } catch (error) {
    console.error('Failed to fetch anime list:', error);
  }
};

const viewAnimeDetails = (anime: Anime) => {
  router.push({ name: 'AnimeDetail', params: { id: anime.id } });
};

onMounted(() => {
  fetchAnimeList();
});
</script>

<style scoped>
.app-container {
  min-width: 100%;
  min-height: 100vh;
}
</style>
