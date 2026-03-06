<template>
  <nav class="bg-white shadow-md py-4 px-8 flex justify-between items-center sticky top-0 z-50">
    <div class="flex items-center space-x-2">
      <i class="fas fa-play-circle text-blue-500 text-2xl"></i>
      <h1 class="text-xl font-bold text-gray-800">随番</h1>
    </div>
    <div class="flex items-center space-x-6">
      <router-link to="/" class="text-gray-600 hover:text-blue-500 transition-colors duration-200 flex items-center">
        <i class="fas fa-home mr-1"></i> 首页
      </router-link>
      <router-link to="/downloads" class="text-gray-600 hover:text-blue-500 transition-colors duration-200 flex items-center">
        <i class="fas fa-download mr-1"></i> 下载管理
      </router-link>
      <router-link to="/mikan-season" class="text-gray-600 hover:text-blue-500 transition-colors duration-200 flex items-center">
        <i class="fas fa-calendar-alt mr-1"></i> 当季新番
      </router-link>
      <router-link to="/settings" class="text-gray-600 hover:text-blue-500 transition-colors duration-200 flex items-center">
        <i class="fas fa-cog mr-1"></i> 设置
      </router-link>
      <button 
        @click="$emit('open-add-modal')"
        class="!rounded-button whitespace-nowrap bg-blue-500 text-black px-4 py-2 rounded-lg hover:bg-blue-600 transition-colors duration-200 flex items-center"
      >
        <i class="fas fa-plus mr-2"></i> 添加订阅
      </button>
    </div>
  </nav>
</template>

<script setup lang="ts">
defineEmits<{
  (e: 'open-add-modal'): void
}>()
</script>
