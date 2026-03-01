<template>
  <div 
    v-if="anime" 
    class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4 overflow-y-auto"
  >
    <div class="bg-white rounded-xl shadow-2xl w-full max-w-4xl max-h-[90vh] overflow-y-auto">
      <div class="relative">
        <img 
          :src="anime.coverImage" 
          alt="Anime Cover" 
          class="w-full h-64 object-cover"
        />
        <div class="absolute top-4 left-4">
          <button 
            @click="$emit('close')"
            class="!rounded-button whitespace-nowrap bg-white bg-opacity-80 text-gray-800 px-3 py-2 rounded-lg hover:bg-opacity-100"
          >
            <i class="fas fa-arrow-left"></i>
          </button>
        </div>
        <div class="absolute bottom-4 left-4 bg-black bg-opacity-50 text-white px-4 py-2 rounded-lg">
          <h2 class="text-2xl font-bold">{{ anime.title }}</h2>
        </div>
      </div>

      <div class="p-6">
        <div class="mb-6">
          <h3 class="text-lg font-semibold text-gray-800 mb-2">简介</h3>
          <p class="text-gray-600">{{ anime.description }}</p>
        </div>

        <div class="mb-6">
          <div class="flex justify-between items-center mb-4">
            <h3 class="text-lg font-semibold text-gray-800">剧集列表</h3>
            <button 
              @click="$emit('download-all', anime)"
              class="!rounded-button whitespace-nowrap bg-green-500 text-white px-4 py-2 rounded-lg hover:bg-green-600"
            >
              全部下载
            </button>
          </div>
          
          <div class="space-y-3">
            <div 
              v-for="(episode, index) in anime.episodes" 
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
                  {{ getEpisodeStatusText(episode.status) }}
                </span>
                <button 
                  v-if="episode.status !== 'Downloaded'"
                  @click="$emit('download-episode', episode)"
                  class="!rounded-button whitespace-nowrap bg-blue-500 text-white px-3 py-1 rounded text-sm hover:bg-blue-600"
                >
                  <i class="fas fa-download mr-1"></i> 下载
                </button>
              </div>
            </div>
          </div>
        </div>

        <div class="flex justify-between">
          <button 
            @click="$emit('unsubscribe', anime)"
            class="!rounded-button whitespace-nowrap bg-red-500 text-white px-4 py-2 rounded-lg hover:bg-red-600"
          >
            取消订阅
          </button>
          <button 
            @click="$emit('refresh', anime)"
            class="!rounded-button whitespace-nowrap bg-gray-500 text-white px-4 py-2 rounded-lg hover:bg-gray-600"
          >
            刷新
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Anime, Episode } from '../types/anime';

defineProps<{
  anime: Anime | null
}>()

defineEmits<{
  (e: 'close'): void
  (e: 'download-all', anime: Anime): void
  (e: 'download-episode', episode: Episode): void
  (e: 'unsubscribe', anime: Anime): void
  (e: 'refresh', anime: Anime): void
}>()

const getEpisodeStatusClass = (status: string) => {
  switch (status) {
    case 'Downloaded': return 'bg-green-100 text-green-800';
    case 'Downloading': return 'bg-yellow-100 text-yellow-800';
    case 'Not Downloaded': return 'bg-gray-100 text-gray-800';
    default: return 'bg-gray-100 text-gray-800';
  }
};

const getEpisodeStatusText = (status: string) => {
  switch (status) {
    case 'Downloaded': return '已下载';
    case 'Downloading': return '下载中';
    case 'Not Downloaded': return '未下载';
    default: return status;
  }
};
</script>
