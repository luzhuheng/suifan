<template>
  <div 
    @click="$emit('click')"
    class="bg-white rounded-xl shadow-md overflow-hidden cursor-pointer transform transition-transform duration-300 hover:scale-105 hover:shadow-lg"
  >
    <div class="relative">
      <img 
        :src="anime.coverImage" 
        alt="Anime Cover" 
        class="w-[400px] h-[560px] object-cover"
      />
      <div class="absolute top-2 right-2 bg-black bg-opacity-50 text-white text-xs px-2 py-1 rounded">
        {{ anime.episodes.length }} 集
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
        <span class="text-xs text-gray-500 capitalize">{{ getStatusText(anime.status) }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Anime } from '../types/anime';

defineProps<{
  anime: Anime
}>()

defineEmits<{
  (e: 'click'): void
}>()

const getStatusColor = (status: string) => {
  switch (status) {
    case 'active': return 'bg-green-500';
    case 'completed': return 'bg-blue-500';
    case 'paused': return 'bg-yellow-500';
    default: return 'bg-gray-500';
  }
};

const getStatusText = (status: string) => {
  switch (status) {
    case 'active': return '连载中';
    case 'completed': return '已完结';
    case 'paused': return '暂停';
    default: return '未知';
  }
};
</script>
