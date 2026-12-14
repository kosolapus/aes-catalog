<script setup lang="ts">
const props = withDefaults(defineProps<{
  versions: Array<Record<string, unknown>>
  compact?: boolean
}>(), {
  compact: false
})

const { t } = useI18n()
const { formatTime } = useFormatTime()

const rows = computed(() =>
  props.versions.map(v => ({
    version: String(v.version ?? '—'),
    contentHash: String(v.contentHash ?? v.content_hash ?? '—'),
    createdAt: formatTime(v.createdAt ?? v.created_at)
  }))
)

const columns = computed(() => [
  { accessorKey: 'version', header: t('columns.version') },
  { accessorKey: 'contentHash', header: t('artifacts.versions.contentHash') },
  { accessorKey: 'createdAt', header: t('columns.time') }
])

function shortHash(hash: string) {
  if (!hash || hash === '—') return hash
  return hash.length > 12 ? `${hash.slice(0, 10)}…` : hash
}
</script>

<template>
  <ul
    v-if="compact && rows.length > 0"
    class="version-list"
  >
    <li
      v-for="(row, i) in rows"
      :key="`${row.version}-${i}`"
      class="version-list__item"
    >
      <span class="version-list__ver">{{ row.version }}</span>
      <span
        class="version-list__hash"
        :title="row.contentHash"
      >{{ shortHash(row.contentHash) }}</span>
    </li>
  </ul>
  <UTable
    v-else-if="rows.length > 0"
    :data="rows"
    :columns="columns"
  />
  <p
    v-else
    class="version-table__empty"
  >
    {{ t('empty') }}
  </p>
</template>

<style scoped>
.version-table__empty {
  color: var(--ui-text-muted);
  font-size: 0.8125rem;
  margin: 0;
}

.version-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.version-list__item {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.5rem;
  padding: 0.25rem 0;
  font-size: 0.75rem;
}

.version-list__ver {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-weight: 600;
  color: var(--ui-text-highlighted);
}

.version-list__hash {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  color: var(--ui-text-dimmed);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
