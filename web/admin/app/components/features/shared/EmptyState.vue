<script setup lang="ts">
defineProps<{
  icon?: string
}>()
</script>

<template>
  <div class="empty-state">
    <UIcon
      :name="icon ?? 'i-lucide-inbox'"
      class="empty-state__icon"
    />
  </div>
</template>

<style scoped>
.empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 2rem 1.5rem;
}

.empty-state__icon {
  width: 1.5rem;
  height: 1.5rem;
  color: var(--ui-text-muted);
  opacity: 0.5;
}
</style>
