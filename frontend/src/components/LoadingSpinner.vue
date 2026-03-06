<template>
  <span :class="containerClass">
    <span :class="spinnerClass"></span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue';

const props = withDefaults(defineProps<{
  inline?: boolean;
  size?: 'sm' | 'md' | 'lg';
}>(), {
  inline: false,
  size: 'lg'
});

const containerClass = computed(() => {
  if (props.inline) {
    return 'inline-flex items-center justify-center';
  }
  return 'flex items-center justify-center p-8';
});

const spinnerClass = computed(() => {
  const sizeClass = props.size === 'sm'
    ? 'h-4 w-4'
    : props.size === 'md'
      ? 'h-8 w-8'
      : 'h-12 w-12';

  return `animate-spin rounded-full border-b-2 border-blue-500 ${sizeClass}`;
});
</script>
