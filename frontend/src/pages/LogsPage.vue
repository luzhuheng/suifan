<template>
  <div class="app-container bg-gray-50 min-h-screen">
    <main class="container mx-auto px-8 py-10">
      <div class="bg-white rounded-lg shadow-md p-6">
        <div class="flex items-center justify-between mb-4">
          <div>
            <h2 class="text-2xl font-bold text-gray-800">运行日志</h2>
            <p class="text-sm text-gray-500 mt-1">日志文件：{{ logPath || '-' }}</p>
          </div>
          <button
            class="bg-blue-600 text-black px-4 py-2 rounded-md hover:bg-blue-700 disabled:opacity-50"
            :disabled="loading"
            @click="fetchLogs"
          >
            刷新
          </button>
        </div>

        <div v-if="errorMessage" class="mb-4 p-3 rounded-md bg-red-50 text-red-700">
          {{ errorMessage }}
        </div>

        <div class="rounded-md border border-gray-200 bg-black text-green-400 p-4 h-[70vh] overflow-auto font-mono text-xs leading-5 whitespace-pre-wrap break-all">
          <template v-if="loading && !logContent">
            正在加载日志...
          </template>
          <template v-else-if="logContent">
            {{ logContent }}
          </template>
          <template v-else>
            暂无日志内容
          </template>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue';
import { apiClient } from '../api/client';

const loading = ref(false);
const logPath = ref('');
const logContent = ref('');
const errorMessage = ref('');
let timer: number | null = null;

const fetchLogs = async () => {
  loading.value = true;
  errorMessage.value = '';
  try {
    const res = await apiClient.getLogContent();
    logPath.value = res.path;
    logContent.value = res.content;
  } catch (error) {
    errorMessage.value = '获取日志失败，请检查后端服务。';
    console.error('Failed to get log content:', error);
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  fetchLogs();
  timer = window.setInterval(fetchLogs, 3000);
});

onUnmounted(() => {
  if (timer !== null) {
    window.clearInterval(timer);
  }
});
</script>

<style scoped>
.app-container {
  min-width: 100%;
  min-height: 100vh;
}
</style>
