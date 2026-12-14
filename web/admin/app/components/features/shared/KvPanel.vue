<script setup lang="ts">
import type { DisplayField } from '~/composables/useDisplayValue'

defineProps<{
  fields: DisplayField[]
  emptyLabel?: string
}>()
</script>

<template>
  <dl
    v-if="fields.length"
    class="kv-panel"
  >
    <template
      v-for="field in fields"
      :key="field.key"
    >
      <dt>{{ field.key }}</dt>
      <dd>{{ field.value }}</dd>
    </template>
  </dl>
  <p
    v-else
    class="kv-panel__empty"
  >
    {{ emptyLabel ?? '—' }}
  </p>
</template>

<style scoped>
.kv-panel {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 0.25rem 1rem;
  font-size: 0.8125rem;
}

.kv-panel dt {
  color: var(--ui-text-muted);
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}

.kv-panel dd {
  word-break: break-word;
}

.kv-panel__empty {
  font-size: 0.8125rem;
  color: var(--ui-text-muted);
}
</style>
