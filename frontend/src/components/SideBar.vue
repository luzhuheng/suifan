<template>
  <nav 
    class="bg-white shadow-md h-screen flex flex-col justify-between sticky top-0 z-50 flex-shrink-0 border-r border-gray-200 transition-all duration-300"
    :class="[collapsed ? 'w-20' : 'w-64']"
  >
    <div>
      <div class="flex p-2" :class="collapsed ? 'justify-center' : 'justify-end'">
        <button 
          @click="collapsed = !collapsed"
          class="p-2 rounded-lg text-gray-400 hover:text-gray-600 hover:bg-gray-100 transition-colors"
        >
          <i class="fas" :class="collapsed ? 'fa-angle-double-right' : 'fa-angle-double-left'"></i>
        </button>
      </div>

      <div class="flex flex-col space-y-2 mt-2" :class="collapsed ? 'px-2' : 'px-4'">
        <router-link to="/" 
          class="text-gray-600 hover:text-blue-500 hover:bg-blue-50 py-3 rounded-lg transition-colors duration-200 flex items-center group" 
          active-class="text-blue-600 bg-blue-50 font-medium"
          :class="collapsed ? 'justify-center px-2' : 'px-4'"
          :title="collapsed ? '首页' : ''"
        >
          <i class="fas fa-home w-5 text-center group-hover:text-blue-500" :class="{ 'mr-3': !collapsed }"></i> 
          <span v-if="!collapsed" class="whitespace-nowrap">首页</span>
        </router-link>
        <router-link to="/downloads" 
          class="text-gray-600 hover:text-blue-500 hover:bg-blue-50 py-3 rounded-lg transition-colors duration-200 flex items-center group" 
          active-class="text-blue-600 bg-blue-50 font-medium"
          :class="collapsed ? 'justify-center px-2' : 'px-4'"
          :title="collapsed ? '下载管理' : ''"
        >
          <i class="fas fa-download w-5 text-center group-hover:text-blue-500" :class="{ 'mr-3': !collapsed }"></i> 
          <span v-if="!collapsed" class="whitespace-nowrap">下载管理</span>
        </router-link>
        <router-link to="/auto-downloads" 
          class="text-gray-600 hover:text-blue-500 hover:bg-blue-50 py-3 rounded-lg transition-colors duration-200 flex items-center group" 
          active-class="text-blue-600 bg-blue-50 font-medium"
          :class="collapsed ? 'justify-center px-2' : 'px-4'"
          :title="collapsed ? '自动下载' : ''"
        >
          <i class="fas fa-robot w-5 text-center group-hover:text-blue-500" :class="{ 'mr-3': !collapsed }"></i> 
          <span v-if="!collapsed" class="whitespace-nowrap">自动下载</span>
        </router-link>
        <router-link to="/mikan-season" 
          class="text-gray-600 hover:text-blue-500 hover:bg-blue-50 py-3 rounded-lg transition-colors duration-200 flex items-center group" 
          active-class="text-blue-600 bg-blue-50 font-medium"
          :class="collapsed ? 'justify-center px-2' : 'px-4'"
          :title="collapsed ? '当季新番' : ''"
        >
          <i class="fas fa-calendar-alt w-5 text-center group-hover:text-blue-500" :class="{ 'mr-3': !collapsed }"></i> 
          <span v-if="!collapsed" class="whitespace-nowrap">当季新番</span>
        </router-link>
        <router-link to="/settings" 
          class="text-gray-600 hover:text-blue-500 hover:bg-blue-50 py-3 rounded-lg transition-colors duration-200 flex items-center group" 
          active-class="text-blue-600 bg-blue-50 font-medium"
          :class="collapsed ? 'justify-center px-2' : 'px-4'"
          :title="collapsed ? '设置' : ''"
        >
          <i class="fas fa-cog w-5 text-center group-hover:text-blue-500" :class="{ 'mr-3': !collapsed }"></i> 
          <span v-if="!collapsed" class="whitespace-nowrap">设置</span>
        </router-link>
        <router-link to="/logs" 
          class="text-gray-600 hover:text-blue-500 hover:bg-blue-50 py-3 rounded-lg transition-colors duration-200 flex items-center group" 
          active-class="text-blue-600 bg-blue-50 font-medium"
          :class="collapsed ? 'justify-center px-2' : 'px-4'"
          :title="collapsed ? '运行日志' : ''"
        >
          <i class="fas fa-file-alt w-5 text-center group-hover:text-blue-500" :class="{ 'mr-3': !collapsed }"></i> 
          <span v-if="!collapsed" class="whitespace-nowrap">运行日志</span>
        </router-link>
      </div>
    </div>
    
    <div class="p-6 border-t border-gray-100" :class="{ 'px-2': collapsed }">
      <button 
        @click="$emit('open-add-modal')"
        class="w-full !rounded-button whitespace-nowrap bg-blue-500 text-black px-4 py-2 rounded-lg hover:bg-blue-600 transition-colors duration-200 flex items-center justify-center font-medium shadow-sm"
        :title="collapsed ? '添加订阅' : ''"
      >
        <i class="fas fa-plus" :class="{ 'mr-2': !collapsed }"></i> 
        <span v-if="!collapsed">添加订阅</span>
      </button>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';

defineEmits<{
  (e: 'open-add-modal'): void
}>()

const collapsedStorageKey = 'sidebar-collapsed';
const storedCollapsed = window.localStorage.getItem(collapsedStorageKey);
const collapsed = ref(storedCollapsed === null ? false : storedCollapsed === '1');

watch(collapsed, (value) => {
  window.localStorage.setItem(collapsedStorageKey, value ? '1' : '0');
});
</script>
