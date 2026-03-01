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
    <AnimeDetailModal 
      v-if="selectedAnime"
      :anime="selectedAnime"
      @close="selectedAnime = null"
      @download-all="downloadAll"
      @download-episode="downloadEpisode"
      @unsubscribe="unsubscribe"
      @refresh="refreshAnime"
    />
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted } from 'vue';
import NavBar from '../components/NavBar.vue';
import AnimeCard from '../components/AnimeCard.vue';
import AddSubscriptionModal from '../components/AddSubscriptionModal.vue';
import AnimeDetailModal from '../components/AnimeDetailModal.vue';
import type { Anime, Episode } from '../types/anime';

const showAddModal = ref(false);
const selectedAnime = ref<Anime | null>(null);
const animeList = ref<Anime[]>([]);

// 使用示例数据初始化
onMounted(() => {
  animeList.value = [
    {
      id: '1',
      title: '进击的巨人 最终季',
      description: '艾伦·耶格尔掌握新力量，对抗巨人的史诗战役最终季继续。',
      coverImage: 'https://ai-public.mastergo.com/ai/img_res/1772387975170a3K9mP2xQ7vN4rT8wY.jpg',
      lastUpdated: '2023-04-15',
      status: 'active',
      episodes: [
        { number: 1, title: '最终季 第一部分', releaseDate: '2023-01-10', status: 'Downloaded' },
        { number: 2, title: '最终季 第二部分', releaseDate: '2023-01-17', status: 'Downloaded' },
        { number: 3, title: '最终季 第三部分', releaseDate: '2023-01-24', status: 'Downloading' },
        { number: 4, title: '最终季 第四部分', releaseDate: '2023-01-31', status: 'Not Downloaded' }
      ]
    },
    {
      id: '2',
      title: '鬼灭之刃 刀匠村篇',
      description: '炭治郎与朋友们面临新的挑战，继续与恶鬼的战斗。',
      coverImage: 'https://ai-public.mastergo.com/ai/img_res/1772387975170b4L8nQ3yR6sU9vW2xZ.jpg',
      lastUpdated: '2023-05-20',
      status: 'active',
      episodes: [
        { number: 1, title: '开篇', releaseDate: '2023-04-01', status: 'Downloaded' },
        { number: 2, title: '训练篇', releaseDate: '2023-04-08', status: 'Downloaded' },
        { number: 3, title: '战斗篇', releaseDate: '2023-04-15', status: 'Not Downloaded' }
      ]
    },
    {
      id: '3',
      title: '咒术回战 第二季',
      description: '虎杖悠仁加入东京都立咒术高等专门学校，掌握咒力并对抗诅咒。',
      coverImage: 'https://ai-public.mastergo.com/ai/img_res/1772387975170c5M7oR4tS8vX1yA3zC.jpg',
      lastUpdated: '2023-06-10',
      status: 'active',
      episodes: [
        { number: 1, title: '新挑战', releaseDate: '2023-05-01', status: 'Downloaded' },
        { number: 2, title: '力量觉醒', releaseDate: '2023-05-08', status: 'Not Downloaded' }
      ]
    },
    {
      id: '4',
      title: '海贼王 最终章',
      description: '蒙奇·D·路飞成为海贼王的旅程即将迎来期待已久的最终章。',
      coverImage: 'https://ai-public.mastergo.com/ai/img_res/1772387975170d6N9pS5uT7wY2zB4aD.jpg',
      lastUpdated: '2023-07-05',
      status: 'active',
      episodes: [
        { number: 1, title: '最终旅程开始', releaseDate: '2023-06-15', status: 'Downloaded' },
        { number: 2, title: '新盟友', releaseDate: '2023-06-22', status: 'Not Downloaded' }
      ]
    }
  ];
});

const viewAnimeDetails = (anime: Anime) => {
  selectedAnime.value = anime;
};

const addSubscription = (payload: { rssUrl: string; animeTitle: string }) => {
  const { rssUrl, animeTitle } = payload;
  
  const newAnime: Anime = {
    id: Date.now().toString(),
    title: animeTitle,
    description: '简介将从 RSS 源获取',
    coverImage: 'https://ai-public.mastergo.com/ai/img_res/1772387975170e7O1qT6vU8xZ3aC5bE.jpg',
    lastUpdated: new Date().toISOString().split('T')[0] || '',
    status: 'active',
    episodes: []
  };
  
  animeList.value.push(newAnime);
  showAddModal.value = false;
};

const downloadEpisode = (episode: Episode) => {
  episode.status = 'Downloading';
  setTimeout(() => {
    episode.status = 'Downloaded';
  }, 2000);
};

const downloadAll = (anime: Anime) => {
  anime.episodes.forEach(episode => {
    if (episode.status !== 'Downloaded') {
      episode.status = 'Downloading';
      setTimeout(() => {
        episode.status = 'Downloaded';
      }, 2000);
    }
  });
};

const unsubscribe = (anime: Anime) => {
  animeList.value = animeList.value.filter(item => item.id !== anime.id);
  selectedAnime.value = null;
};

const refreshAnime = (anime: Anime) => {
  // 模拟刷新动漫信息
  anime.lastUpdated = new Date().toISOString().split('T')[0] || '';
};
</script>

<style scoped>
.app-container {
  min-width: 100%;
  min-height: 100vh;
}
</style>
