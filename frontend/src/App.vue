<script setup lang="ts">
import { onMounted, provide, ref } from 'vue';
import SideBar from './components/SideBar.vue';
import AddSubscriptionModal from './components/AddSubscriptionModal.vue';
import { apiClient, type UpdateInfo } from './api/client';

const showAddModal = ref(false);
const lastSubscriptionUpdate = ref(Date.now());

provide('lastSubscriptionUpdate', lastSubscriptionUpdate);

const handleAddSubscription = async (payload: { rssUrl: string; animeTitle: string }) => {
  try {
    await apiClient.addBangumiSubscription(payload.rssUrl);
    showAddModal.value = false;
    lastSubscriptionUpdate.value = Date.now();
    // Maybe show a success message?
    alert('订阅成功！');
  } catch (error) {
    console.error('Failed to add subscription:', error);
    alert('订阅失败: ' + (error instanceof Error ? error.message : String(error)));
  }
};

const promptUpdate = async (updateInfo: UpdateInfo) => {
  const detail = `发现新版本 ${updateInfo.latestVersion}（当前 ${updateInfo.currentVersion}）\n来源：${updateInfo.source}\n\n${updateInfo.releaseNotes || '暂无更新说明'}\n\n是否立即更新？`;
  const shouldUpdateNow = window.confirm(detail);
  if (shouldUpdateNow) {
    const result = await apiClient.startUpdate();
    alert(result);
    return;
  }
  const shouldSkip = window.confirm(`是否跳过版本 ${updateInfo.latestVersion} 的提醒？`);
  if (shouldSkip) {
    await apiClient.skipUpdateVersion(updateInfo.latestVersion);
    alert(`已跳过版本 ${updateInfo.latestVersion}`);
  }
};

const checkUpdateOnStartup = async () => {
  try {
    const config = await apiClient.getConfig();
    if (!config.auto_check_update) {
      return;
    }
    const updateInfo = await apiClient.checkForUpdate();
    if (updateInfo.hasUpdate && !updateInfo.isSkipped) {
      await promptUpdate(updateInfo);
    }
  } catch (error) {
    console.error('Failed to check update on startup:', error);
  }
};

onMounted(() => {
  checkUpdateOnStartup();
});
</script>

<template>
  <div class="flex h-screen bg-gray-50 overflow-hidden">
    <!-- Sidebar -->
    <SideBar @open-add-modal="showAddModal = true" />
    
    <!-- Main Content Area -->
    <div class="flex-1 flex flex-col min-w-0 overflow-hidden">
      <div class="flex-1 overflow-y-auto">
        <router-view />
      </div>
    </div>
    
    <!-- Global Modal -->
    <AddSubscriptionModal 
      :show="showAddModal" 
      @close="showAddModal = false"
      @submit="handleAddSubscription"
    />
  </div>
</template>

<style>
body {
  margin: 0;
  padding: 0;
  overflow: hidden; /* Prevent body scroll since we use flex layout */
}
</style>
