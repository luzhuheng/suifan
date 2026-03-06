<script setup lang="ts">
import { ref, provide } from 'vue';
import SideBar from './components/SideBar.vue';
import AddSubscriptionModal from './components/AddSubscriptionModal.vue';
import { apiClient } from './api/client';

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
