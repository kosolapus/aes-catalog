<script setup lang="ts">
const { t } = useI18n()
const { formatEnum } = useFormatEnum()
const api = useAesApi()
const pager = useCursorPager(50)

usePageChrome(computed(() => t('pages.openspec')))

const { data, error, refresh, pending } = await useAsyncData(
  () => `openspec-${pager.pageToken.value}`,
  () => api.artifacts({ ...pager.queryParams.value, type: 'ARTIFACT_TYPE_OPENSPEC_CHANGE' }),
  { watch: [() => pager.pageToken.value] }
)

const rows = computed(() => {
  const list = (data.value as { artifacts?: Array<Record<string, string>> })?.artifacts ?? []
  return list.map(a => ({
    id: a.id,
    name: a.name,
    type: formatEnum(a.type, 'ARTIFACT_TYPE_'),
    status: formatEnum(a.status, 'ARTIFACT_STATUS_')
  }))
})

const nextPageToken = computed(() => pager.extractNextToken(data.value))

const columns = computed(() => [
  { accessorKey: 'name', header: t('columns.name') },
  { accessorKey: 'type', header: t('columns.type') },
  { accessorKey: 'status', header: t('columns.status') },
  { id: 'actions', header: '' }
])
</script>

<template>
  <div class="list-page">
    <FeaturesShellPageToolbar>
      <template #actions>
        <UButton
          icon="i-lucide-refresh-cw"
          :label="t('actions.refresh')"
          :loading="pending"
          @click="refresh()"
        />
      </template>
    </FeaturesShellPageToolbar>

    <UAlert
      v-if="error"
      color="error"
      :title="t('errors.loadFailed')"
      :description="error.message"
    />

    <UCard
      v-else
      :ui="{ body: 'p-0 sm:p-0' }"
    >
      <UTable
        v-if="rows.length > 0"
        :data="rows"
        :columns="columns"
      >
        <template #actions-cell="{ row }">
          <UButton
            :to="`/artifacts/${row.original.id}`"
            size="xs"
            variant="ghost"
            :label="t('actions.open')"
          />
        </template>
      </UTable>
      <FeaturesSharedEmptyState v-else />

      <div
        v-if="pager.canPrev || nextPageToken"
        class="list-page__pager"
      >
        <UButton
          size="sm"
          variant="outline"
          :label="t('actions.prevPage')"
          :disabled="!pager.canPrev"
          @click="pager.goPrev()"
        />
        <UButton
          size="sm"
          variant="outline"
          :label="t('actions.nextPage')"
          :disabled="!nextPageToken"
          @click="pager.goNext(nextPageToken)"
        />
      </div>
    </UCard>
  </div>
</template>

<style scoped>
.list-page {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.list-page__pager {
  display: flex;
  gap: 0.5rem;
  justify-content: flex-end;
  padding: 0.75rem 1rem;
  border-top: 1px solid var(--ui-border);
}
</style>
