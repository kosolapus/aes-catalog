<script setup lang="ts">
defineProps<{
  title?: string
}>()
</script>

<template>
  <div
    v-if="$slots.actions || $slots.default"
    class="page-toolbar"
  >
    <slot />
    <div
      v-if="$slots.actions"
      class="page-toolbar__actions"
    >
      <slot name="actions" />
    </div>
  </div>
</template>

<style scoped>
.page-toolbar {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 0.5rem;
  margin-bottom: 0.75rem;
  min-height: 0;
}

.page-toolbar__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  flex-shrink: 0;
}
</style>
