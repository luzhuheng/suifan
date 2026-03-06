<template>
  <div class="app-container bg-gray-50 min-h-screen">
    <!-- 主要内容 -->
    <main class="container mx-auto px-8 py-10">
      <div v-if="loading" class="flex justify-center py-20">
        <LoadingSpinner />
      </div>

      <!-- 动漫列表 -->
      <div v-else-if="animeList.length > 0" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
        <AnimeCard 
          v-for="anime in animeList" 
          :key="anime.id"
          :anime="anime"
          @click="viewAnimeDetails(anime)"
        />
      </div>
      
      <div v-else class="text-center py-20 text-gray-500">
        暂无订阅的番剧，请去"当季新番"添加订阅。
      </div>
    </main>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted, inject, watch } from 'vue';
import { useRouter } from 'vue-router';
import AnimeCard from '../components/AnimeCard.vue';
import LoadingSpinner from '../components/LoadingSpinner.vue';
import type { Anime } from '../types/anime';
import { apiClient } from '../api/client';

const router = useRouter();
const animeList = ref<Anime[]>([]);
const loading = ref(false);

const lastSubscriptionUpdate = inject('lastSubscriptionUpdate') as any;
if (lastSubscriptionUpdate) {
  watch(lastSubscriptionUpdate, () => {
    fetchAnimeList();
  });
}

const fetchAnimeList = async () => {
  loading.value = true;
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
  } finally {
    loading.value = false;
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
