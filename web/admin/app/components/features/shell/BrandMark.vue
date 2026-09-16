<script setup lang="ts">
defineProps<{
  collapsed?: boolean
}>()
</script>

<template>
  <div
    class="brand-mark"
    :class="{ 'brand-mark--collapsed': collapsed }"
  >
    <span
      class="brand-mark__icon"
      aria-hidden="true"
    >
      <UIcon name="i-lucide-hexagon" />
    </span>
    <div
      v-if="!collapsed"
      class="brand-mark__text"
    >
      <span class="brand-mark__title">AES</span>
    </div>
  </div>
</template>

<style scoped>
.brand-mark {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  min-height: 2.5rem;
}

.brand-mark--collapsed {
  justify-content: center;
}

.brand-mark__icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 2.25rem;
  height: 2.25rem;
  border-radius: 0.75rem;
  background: color-mix(in srgb, var(--ui-color-primary-500) 14%, transparent);
  color: var(--ui-color-primary-600);
}

.brand-mark__text {
  display: flex;
  flex-direction: column;
  line-height: 1.15;
}

.brand-mark__title {
  font-size: 1rem;
  font-weight: 700;
  letter-spacing: 0.03em;
}
</style>
