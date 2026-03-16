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
            <label class="block text-sm font-medium text-gray-700 mb-1">更新源选择</label>
            <div class="flex items-center gap-6">
              <label class="inline-flex items-center">
                <input
                  v-model="config.update_source"
                  type="radio"
                  value="github"
                  class="h-4 w-4 border-gray-300 text-blue-600 focus:ring-blue-500"
                />
                <span class="ml-2 text-sm text-gray-700">GitHub</span>
              </label>
              <label class="inline-flex items-center">
                <input
                  v-model="config.update_source"
                  type="radio"
                  value="gitee"
                  class="h-4 w-4 border-gray-300 text-blue-600 focus:ring-blue-500"
                />
                <span class="ml-2 text-sm text-gray-700">Gitee</span>
              </label>
            </div>
            <p class="mt-1 text-sm text-gray-500">检查更新与执行更新会使用你选择的更新源。</p>
          </div>

          <div class="rounded-md border border-gray-200 p-4 space-y-3">
            <div class="flex items-center justify-between">
              <div>
                <p class="text-sm font-medium text-gray-700">版本更新</p>
                <p class="text-xs text-gray-500">
                  当前版本：{{ updateInfo?.currentVersion || '未知' }}
                </p>
              </div>
              <button
                type="button"
                class="bg-indigo-600 text-black px-4 py-2 rounded-md hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50 flex items-center"
                :disabled="checkingUpdate || loading"
                @click="checkUpdate"
              >
                <LoadingSpinner v-if="checkingUpdate" inline size="sm" class="mr-2" />
                检查更新
              </button>
            </div>

            <div v-if="updateInfo" class="text-sm text-gray-700 space-y-1">
              <p>最新版本：{{ updateInfo.latestVersion || '未知' }}</p>
              <p>更新来源：{{ updateInfo.source || '未知' }}</p>
              <p>检测结果：{{ updateInfo.message || '无' }}</p>
            </div>

            <button
              v-if="updateInfo && updateInfo.hasUpdate && !updateInfo.isSkipped"
              type="button"
              class="bg-green-600 text-black px-4 py-2 rounded-md hover:bg-green-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-green-500 disabled:opacity-50 flex items-center"
              :disabled="updating || loading"
              @click="startUpdate"
            >
              <LoadingSpinner v-if="updating" inline size="sm" class="mr-2" />
              立即更新到 {{ updateInfo.latestVersion }}
            </button>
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
import { apiClient, type UpdateInfo } from '../api/client';
import type { Config } from '../types/config';
import LoadingSpinner from '../components/LoadingSpinner.vue';

const config = ref<Config>({
  download_path: '',
  download_speed_limit: 0,
  max_concurrent_downloads: 0,
  open_browser_on_startup: true,
  auto_check_update: true,
  update_source: 'github',
  skipped_update_version: ''
});
const loading = ref(false);
const initialLoading = ref(true);
const message = ref('');
const messageType = ref<'success' | 'error'>('success');
const checkingUpdate = ref(false);
const updating = ref(false);
const updateInfo = ref<UpdateInfo | null>(null);

const fetchConfig = async () => {
  try {
    const res = await apiClient.getConfig();
    config.value = res;
    if (config.value.update_source !== 'github' && config.value.update_source !== 'gitee') {
      config.value.update_source = 'github';
    }
    try {
      updateInfo.value = await apiClient.checkForUpdate();
    } catch (error) {
      console.error('Failed to fetch update info while loading settings:', error);
    }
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
  if (config.value.update_source !== 'github' && config.value.update_source !== 'gitee') {
    message.value = '更新源只能选择 GitHub 或 Gitee。';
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

const checkUpdate = async () => {
  checkingUpdate.value = true;
  message.value = '';
  try {
    updateInfo.value = await apiClient.checkForUpdate();
    if (updateInfo.value.hasUpdate && !updateInfo.value.isSkipped) {
      message.value = `检测到新版本 ${updateInfo.value.latestVersion}，可点击“立即更新”执行升级。`;
      messageType.value = 'success';
      return;
    }
    message.value = updateInfo.value.message || '当前已是最新版本。';
    messageType.value = 'success';
  } catch (error) {
    console.error('Failed to check update:', error);
    message.value = '检查更新失败，请确认网络连接并重试。';
    messageType.value = 'error';
  } finally {
    checkingUpdate.value = false;
  }
};

const startUpdate = async () => {
  if (!updateInfo.value || !updateInfo.value.hasUpdate || updateInfo.value.isSkipped) {
    message.value = '当前没有可更新的版本。';
    messageType.value = 'error';
    return;
  }
  const confirmed = window.confirm(`确认更新到 ${updateInfo.value.latestVersion} 吗？更新后程序会自动重启。`);
  if (!confirmed) {
    return;
  }
  updating.value = true;
  message.value = '';
  try {
    const result = await apiClient.startUpdate();
    message.value = result;
    messageType.value = 'success';
  } catch (error) {
    console.error('Failed to start update:', error);
    message.value = error instanceof Error ? error.message : '启动更新失败，请稍后重试。';
    messageType.value = 'error';
  } finally {
    updating.value = false;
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
