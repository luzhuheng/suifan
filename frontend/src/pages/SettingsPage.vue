<template>
  <div class="app-container bg-gray-50 min-h-screen">
    <!-- 主要内容 -->
    <main class="container mx-auto px-8 py-10">
      <div v-if="initialLoading" class="flex justify-center py-20">
        <LoadingSpinner />
      </div>

      <div v-else class="bg-white rounded-lg shadow-md p-6 max-w-2xl mx-auto">
        <h2 class="text-2xl font-bold mb-6 text-gray-800">系统设置</h2>
        
        <form @submit.prevent="saveSettings" class="space-y-6">
          <div>
            <label for="downloadPath" class="block text-sm font-medium text-gray-700 mb-1">下载路径</label>
            <div class="flex">
              <input 
                type="text" 
                id="downloadPath" 
                v-model="config.download_path" 
                class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm p-2 border"
                placeholder="例如: D:\AnimeDownloads"
                required
              />
            </div>
            <p class="mt-1 text-sm text-gray-500">番剧将会下载到此文件夹中。</p>
          </div>

          <div>
            <label for="downloadSpeedLimit" class="block text-sm font-medium text-gray-700 mb-1">下载限速 (KB/s)</label>
            <div class="flex">
              <input 
                type="number" 
                id="downloadSpeedLimit" 
                v-model.number="config.download_speed_limit" 
                class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm p-2 border"
                placeholder="0"
                min="0"
              />
            </div>
            <p class="mt-1 text-sm text-gray-500">设置全局最大下载速度。设置为 0 表示不限速。</p>
          </div>

          <div>
            <label for="maxConcurrentDownloads" class="block text-sm font-medium text-gray-700 mb-1">最大下载任务数</label>
            <div class="flex">
              <input
                type="number"
                id="maxConcurrentDownloads"
                v-model.number="config.max_concurrent_downloads"
                class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm p-2 border"
                placeholder="0"
                min="0"
              />
            </div>
            <p class="mt-1 text-sm text-gray-500">设置同时下载的最大任务数。设置为 0 表示不限制。</p>
          </div>

          <div>
            <label for="openBrowserOnStartup" class="block text-sm font-medium text-gray-700 mb-1">启动时自动打开网页</label>
            <div class="flex items-center">
              <input
                id="openBrowserOnStartup"
                v-model="config.open_browser_on_startup"
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
              />
              <span class="ml-2 text-sm text-gray-700">
                启用后，程序启动时会自动在浏览器打开页面。
              </span>
            </div>
          </div>

          <div>
            <label for="autoCheckUpdate" class="block text-sm font-medium text-gray-700 mb-1">启动时自动检查更新</label>
            <div class="flex items-center">
              <input
                id="autoCheckUpdate"
                v-model="config.auto_check_update"
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
              />
              <span class="ml-2 text-sm text-gray-700">
                启用后，软件启动会自动检查是否有新版本。
              </span>
            </div>
          </div>

          <div>
            <label for="githubLatestReleaseApi" class="block text-sm font-medium text-gray-700 mb-1">GitHub 最新发布 API</label>
            <div class="flex">
              <input
                type="text"
                id="githubLatestReleaseApi"
                v-model="config.github_latest_release_api"
                class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm p-2 border"
                placeholder="https://api.github.com/repos/用户名/仓库/releases/latest"
              />
            </div>
          </div>

          <div>
            <label for="giteeLatestReleaseApi" class="block text-sm font-medium text-gray-700 mb-1">Gitee 最新发布 API</label>
            <div class="flex">
              <input
                type="text"
                id="giteeLatestReleaseApi"
                v-model="config.gitee_latest_release_api"
                class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm p-2 border"
                placeholder="https://gitee.com/api/v5/repos/用户名/仓库/releases/latest"
              />
            </div>
          </div>

          <div class="flex items-center justify-end pt-4 border-t border-gray-200">
            <button 
              type="submit" 
              class="bg-blue-600 text-black px-4 py-2 rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 flex items-center"
              :disabled="loading"
            >
              <LoadingSpinner v-if="loading" inline size="sm" class="mr-2" />
              保存配置
            </button>
          </div>
        </form>

        <!-- 状态提示 -->
        <div v-if="message" :class="['mt-4 p-3 rounded-md', messageType === 'success' ? 'bg-green-50 text-green-700' : 'bg-red-50 text-red-700']">
          {{ message }}
        </div>
      </div>
    </main>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted } from 'vue';
import { apiClient } from '../api/client';
import type { Config } from '../types/config';
import LoadingSpinner from '../components/LoadingSpinner.vue';

const config = ref<Config>({
  download_path: '',
  download_speed_limit: 0,
  max_concurrent_downloads: 0,
  open_browser_on_startup: true,
  auto_check_update: true,
  github_latest_release_api: '',
  gitee_latest_release_api: '',
  skipped_update_version: ''
});
const loading = ref(false);
const initialLoading = ref(true);
const message = ref('');
const messageType = ref<'success' | 'error'>('success');

const fetchConfig = async () => {
  try {
    const res = await apiClient.getConfig();
    config.value = res;
  } catch (error) {
    console.error('Failed to load config:', error);
    message.value = '无法加载配置，请检查后端服务。';
    messageType.value = 'error';
  } finally {
    initialLoading.value = false;
  }
};

const saveSettings = async () => {
  if (config.value.max_concurrent_downloads < 0) {
    message.value = '最大下载任务数不能小于 0。';
    messageType.value = 'error';
    return;
  }

  loading.value = true;
  message.value = '';
  
  try {
    await apiClient.saveConfig(config.value);
    message.value = '配置已保存成功！';
    messageType.value = 'success';
  } catch (error) {
    console.error('Failed to save config:', error);
    message.value = '保存配置失败，请重试。';
    messageType.value = 'error';
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  fetchConfig();
});
</script>

<style scoped>
.app-container {
  min-width: 100%;
  min-height: 100vh;
}
</style>
