<script setup lang="ts">
const props = defineProps<{
  versions: Array<Record<string, unknown>>
}>()

const { t } = useI18n()
const { formatTime } = useFormatTime()

const rows = computed(() =>
  props.versions.map(v => ({
    version: v.version ?? '—',
    contentHash: v.contentHash ?? v.content_hash ?? '—',
    createdAt: formatTime(v.createdAt ?? v.created_at)
  }))
)

const columns = computed(() => [
  { accessorKey: 'version', header: t('columns.version') },
  { accessorKey: 'contentHash', header: t('artifacts.versions.contentHash') },
  { accessorKey: 'createdAt', header: t('columns.time') }
])
</script>

<template>
  <UTable
    v-if="rows.length > 0"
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
  font-size: 0.875rem;
}
</style>
