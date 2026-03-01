<!-- 代码已包含 CSS：使用 TailwindCSS , 安装 TailwindCSS 后方可看到布局样式效果 -->

<template>
  <div class="app-container bg-gray-50 min-h-screen">
    <!-- Navigation Bar -->
    <nav class="bg-white shadow-md py-4 px-8 flex justify-between items-center sticky top-0 z-50">
      <div class="flex items-center space-x-2">
        <i class="fas fa-play-circle text-blue-500 text-2xl"></i>
        <h1 class="text-xl font-bold text-gray-800">AnimeTracker</h1>
      </div>
      <div class="flex items-center space-x-6">
        <button class="text-gray-600 hover:text-blue-500 transition-colors duration-200">
          <i class="fas fa-home mr-1"></i> Home
        </button>
        <button class="text-gray-600 hover:text-blue-500 transition-colors duration-200">
          <i class="fas fa-history mr-1"></i> History
        </button>
        <button class="text-gray-600 hover:text-blue-500 transition-colors duration-200">
          <i class="fas fa-cog mr-1"></i> Settings
        </button>
        <button 
          @click="showAddModal = true"
          class="!rounded-button whitespace-nowrap bg-blue-500 text-white px-4 py-2 rounded-lg hover:bg-blue-600 transition-colors duration-200 flex items-center"
        >
          <i class="fas fa-plus mr-2"></i> Add RSS
        </button>
      </div>
    </nav>

    <!-- Main Content -->
    <main class="container mx-auto px-8 py-10">
      <div class="mb-8">
        <h2 class="text-2xl font-bold text-gray-800 mb-2">Subscribed Anime</h2>
        <p class="text-gray-600">Manage your anime subscriptions and download status</p>
      </div>

      <!-- Anime List -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
        <div 
          v-for="anime in animeList" 
          :key="anime.id"
          @click="viewAnimeDetails(anime)"
          class="bg-white rounded-xl shadow-md overflow-hidden cursor-pointer transform transition-transform duration-300 hover:scale-105 hover:shadow-lg"
        >
          <div class="relative">
            <img 
              :src="anime.coverImage" 
              alt="Anime Cover" 
              class="w-full h-48 object-cover"
            />
            <div class="absolute top-2 right-2 bg-black bg-opacity-50 text-white text-xs px-2 py-1 rounded">
              {{ anime.episodes.length }} eps
            </div>
          </div>
          <div class="p-4">
            <h3 class="font-bold text-lg text-gray-800 truncate">{{ anime.title }}</h3>
            <p class="text-gray-600 text-sm mt-1 truncate">{{ anime.lastUpdated }}</p>
            <div class="mt-3 flex items-center">
              <span 
                class="inline-block w-3 h-3 rounded-full mr-2" 
                :class="getStatusColor(anime.status)"
              ></span>
              <span class="text-xs text-gray-500 capitalize">{{ anime.status }}</span>
            </div>
          </div>
        </div>
      </div>
    </main>

    <!-- Add RSS Modal -->
    <div 
      v-if="showAddModal" 
      class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4"
    >
      <div class="bg-white rounded-xl shadow-2xl w-full max-w-md p-6">
        <div class="flex justify-between items-center mb-4">
          <h3 class="text-xl font-bold text-gray-800">Add New Subscription</h3>
          <button 
            @click="showAddModal = false"
            class="text-gray-500 hover:text-gray-700"
          >
            <i class="fas fa-times"></i>
          </button>
        </div>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">RSS URL</label>
            <input 
              v-model="rssUrl"
              type="text" 
              placeholder="Enter RSS feed URL"
              class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Anime Title</label>
            <input 
              v-model="animeTitle"
              type="text" 
              placeholder="Enter anime title"
              class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>
          <div class="flex justify-end space-x-3">
            <button 
              @click="showAddModal = false"
              class="!rounded-button whitespace-nowrap px-4 py-2 border border-gray-300 rounded-lg text-gray-700 hover:bg-gray-100"
            >
              Cancel
            </button>
            <button 
              @click="addSubscription"
              class="!rounded-button whitespace-nowrap px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600"
            >
              Subscribe
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Anime Detail View -->
    <div 
      v-if="selectedAnime" 
      class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4 overflow-y-auto"
    >
      <div class="bg-white rounded-xl shadow-2xl w-full max-w-4xl max-h-[90vh] overflow-y-auto">
        <div class="relative">
          <img 
            :src="selectedAnime.coverImage" 
            alt="Anime Cover" 
            class="w-full h-64 object-cover"
          />
          <div class="absolute top-4 left-4">
            <button 
              @click="selectedAnime = null"
              class="!rounded-button whitespace-nowrap bg-white bg-opacity-80 text-gray-800 px-3 py-2 rounded-lg hover:bg-opacity-100"
            >
              <i class="fas fa-arrow-left"></i>
            </button>
          </div>
          <div class="absolute bottom-4 left-4 bg-black bg-opacity-50 text-white px-4 py-2 rounded-lg">
            <h2 class="text-2xl font-bold">{{ selectedAnime.title }}</h2>
          </div>
        </div>

        <div class="p-6">
          <div class="mb-6">
            <h3 class="text-lg font-semibold text-gray-800 mb-2">Description</h3>
            <p class="text-gray-600">{{ selectedAnime.description }}</p>
          </div>

          <div class="mb-6">
            <div class="flex justify-between items-center mb-4">
              <h3 class="text-lg font-semibold text-gray-800">Episodes</h3>
              <button 
                @click="downloadAll"
                class="!rounded-button whitespace-nowrap bg-green-500 text-white px-4 py-2 rounded-lg hover:bg-green-600"
              >
                Download All
              </button>
            </div>
            
            <div class="space-y-3">
              <div 
                v-for="(episode, index) in selectedAnime.episodes" 
                :key="index"
                class="flex items-center justify-between p-3 border border-gray-200 rounded-lg"
              >
                <div class="flex items-center">
                  <span class="font-medium mr-3">#{{ episode.number }}</span>
                  <div>
                    <h4 class="font-medium text-gray-800">{{ episode.title }}</h4>
                    <p class="text-sm text-gray-500">{{ episode.releaseDate }}</p>
                  </div>
                </div>
                <div class="flex items-center space-x-3">
                  <span 
                    class="px-2 py-1 rounded text-xs"
                    :class="getEpisodeStatusClass(episode.status)"
                  >
                    {{ episode.status }}
                  </span>
                  <button 
                    v-if="episode.status !== 'Downloaded'"
                    @click="downloadEpisode(episode)"
                    class="!rounded-button whitespace-nowrap bg-blue-500 text-white px-3 py-1 rounded text-sm hover:bg-blue-600"
                  >
                    <i class="fas fa-download mr-1"></i> Download
                  </button>
                </div>
              </div>
            </div>
          </div>

          <div class="flex justify-between">
            <button 
              @click="unsubscribe(selectedAnime)"
              class="!rounded-button whitespace-nowrap bg-red-500 text-white px-4 py-2 rounded-lg hover:bg-red-600"
            >
              Unsubscribe
            </button>
            <button 
              @click="refreshAnime(selectedAnime)"
              class="!rounded-button whitespace-nowrap bg-gray-500 text-white px-4 py-2 rounded-lg hover:bg-gray-600"
            >
              Refresh
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted } from 'vue';

interface Episode {
  number: number;
  title: string;
  releaseDate: string;
  status: 'Not Downloaded' | 'Downloading' | 'Downloaded';
}

interface Anime {
  id: string;
  title: string;
  description: string;
  coverImage: string;
  lastUpdated: string;
  status: 'active' | 'completed' | 'paused';
  episodes: Episode[];
}

const showAddModal = ref(false);
const rssUrl = ref('');
const animeTitle = ref('');
const selectedAnime = ref<Anime | null>(null);
const animeList = ref<Anime[]>([]);

// Initialize with sample data
onMounted(() => {
  animeList.value = [
    {
      id: '1',
      title: 'Attack on Titan Final Season',
      description: 'The final season of the epic battle against the Titans continues with Eren Yeager\'s new power.',
      coverImage: 'https://ai-public.mastergo.com/ai/img_res/1772387975170a3K9mP2xQ7vN4rT8wY.jpg',
      lastUpdated: '2023-04-15',
      status: 'active',
      episodes: [
        { number: 1, title: 'The Final Season Part 1', releaseDate: '2023-01-10', status: 'Downloaded' },
        { number: 2, title: 'The Final Season Part 2', releaseDate: '2023-01-17', status: 'Downloaded' },
        { number: 3, title: 'The Final Season Part 3', releaseDate: '2023-01-24', status: 'Downloading' },
        { number: 4, title: 'The Final Season Part 4', releaseDate: '2023-01-31', status: 'Not Downloaded' }
      ]
    },
    {
      id: '2',
      title: 'Demon Slayer Season 3',
      description: 'Tanjiro and his friends face new challenges as they continue their fight against demons.',
      coverImage: 'https://ai-public.mastergo.com/ai/img_res/1772387975170b4L8nQ3yR6sU9vW2xZ.jpg',
      lastUpdated: '2023-05-20',
      status: 'active',
      episodes: [
        { number: 1, title: 'Opening Arc', releaseDate: '2023-04-01', status: 'Downloaded' },
        { number: 2, title: 'Training Arc', releaseDate: '2023-04-08', status: 'Downloaded' },
        { number: 3, title: 'Battle Arc', releaseDate: '2023-04-15', status: 'Not Downloaded' }
      ]
    },
    {
      id: '3',
      title: 'Jujutsu Kaisen Season 2',
      description: 'Yuji Itadori joins Tokyo Jujutsu High to master his cursed energy and fight evil spirits.',
      coverImage: 'https://ai-public.mastergo.com/ai/img_res/1772387975170c5M7oR4tS8vX1yA3zC.jpg',
      lastUpdated: '2023-06-10',
      status: 'active',
      episodes: [
        { number: 1, title: 'New Challenges', releaseDate: '2023-05-01', status: 'Downloaded' },
        { number: 2, title: 'Power Awakening', releaseDate: '2023-05-08', status: 'Not Downloaded' }
      ]
    },
    {
      id: '4',
      title: 'One Piece Final Saga',
      description: 'The long-awaited final arc of Monkey D. Luffy\'s journey to become the Pirate King.',
      coverImage: 'https://ai-public.mastergo.com/ai/img_res/1772387975170d6N9pS5uT7wY2zB4aD.jpg',
      lastUpdated: '2023-07-05',
      status: 'active',
      episodes: [
        { number: 1, title: 'Final Journey Begins', releaseDate: '2023-06-15', status: 'Downloaded' },
        { number: 2, title: 'New Allies', releaseDate: '2023-06-22', status: 'Not Downloaded' }
      ]
    }
  ];
});

const getStatusColor = (status: string) => {
  switch (status) {
    case 'active': return 'bg-green-500';
    case 'completed': return 'bg-blue-500';
    case 'paused': return 'bg-yellow-500';
    default: return 'bg-gray-500';
  }
};

const getEpisodeStatusClass = (status: string) => {
  switch (status) {
    case 'Downloaded': return 'bg-green-100 text-green-800';
    case 'Downloading': return 'bg-yellow-100 text-yellow-800';
    case 'Not Downloaded': return 'bg-gray-100 text-gray-800';
    default: return 'bg-gray-100 text-gray-800';
  }
};

const viewAnimeDetails = (anime: Anime) => {
  selectedAnime.value = anime;
};

const addSubscription = () => {
  if (!rssUrl.value || !animeTitle.value) return;
  
  const newAnime: Anime = {
    id: Date.now().toString(),
    title: animeTitle.value,
    description: 'Description will be fetched from RSS feed',
    coverImage: 'https://ai-public.mastergo.com/ai/img_res/1772387975170e7O1qT6vU8xZ3aC5bE.jpg',
    lastUpdated: new Date().toISOString().split('T')[0],
    status: 'active',
    episodes: []
  };
  
  animeList.value.push(newAnime);
  showAddModal.value = false;
  rssUrl.value = '';
  animeTitle.value = '';
};

const downloadEpisode = (episode: Episode) => {
  episode.status = 'Downloading';
  setTimeout(() => {
    episode.status = 'Downloaded';
  }, 2000);
};

const downloadAll = () => {
  if (!selectedAnime.value) return;
  
  selectedAnime.value.episodes.forEach(episode => {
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
  // Simulate refreshing anime info
  anime.lastUpdated = new Date().toISOString().split('T')[0];
};
</script>

<style scoped>
.app-container {
  min-width: 1440px;
  min-height: 1024px;
}
</style>

