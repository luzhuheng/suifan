<template>
  <div 
    @click="$emit('click')"
    class="bg-white rounded-xl shadow-md overflow-hidden cursor-pointer transform transition-transform duration-300 hover:scale-105 hover:shadow-lg"
  >
    <div class="relative">
      <img 
        :src="anime.coverImage" 
        alt="Anime Cover" 
        :class="imageClass"
      />
    </div>
    <div class="p-4">
      <h3 class="font-bold text-lg text-gray-800 truncate">{{ anime.title }}</h3>
      <p class="text-gray-600 text-sm mt-1 truncate">{{ anime.lastUpdated }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Anime } from '../types/anime';

withDefaults(defineProps<{
  anime: Anime;
  imageClass?: string;
}>(), {
  imageClass: 'w-[400px] h-[560px] object-cover'
});

defineEmits<{
  (e: 'click'): void
}>()
</script>
