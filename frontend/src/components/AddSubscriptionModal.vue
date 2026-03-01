<template>
  <div 
    v-if="show" 
    class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4"
  >
    <div class="bg-white rounded-xl shadow-2xl w-full max-w-md p-6">
      <div class="flex justify-between items-center mb-4">
        <h3 class="text-xl font-bold text-gray-800">添加新订阅</h3>
        <button 
          @click="$emit('close')"
          class="text-gray-500 hover:text-gray-700"
        >
          <i class="fas fa-times"></i>
        </button>
      </div>
      <div class="space-y-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">RSS 链接</label>
          <input 
            v-model="rssUrl"
            type="text" 
            placeholder="请输入 RSS 订阅链接"
            class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">动漫标题</label>
          <input 
            v-model="animeTitle"
            type="text" 
            placeholder="请输入动漫标题"
            class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
          />
        </div>
        <div class="flex justify-end space-x-3">
          <button 
            @click="$emit('close')"
            class="!rounded-button whitespace-nowrap px-4 py-2 border border-gray-300 rounded-lg text-gray-700 hover:bg-gray-100"
          >
            取消
          </button>
          <button 
            @click="handleSubmit"
            class="!rounded-button whitespace-nowrap px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600"
          >
            订阅
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'submit', payload: { rssUrl: string; animeTitle: string }): void
}>()

const rssUrl = ref('');
const animeTitle = ref('');

// Reset fields when modal is opened
watch(() => props.show, (newVal) => {
  if (newVal) {
    rssUrl.value = '';
    animeTitle.value = '';
  }
});

const handleSubmit = () => {
  if (!rssUrl.value || !animeTitle.value) return;
  emit('submit', { rssUrl: rssUrl.value, animeTitle: animeTitle.value });
};
</script>
