<script setup lang="ts">
const { t } = useI18n()
const { formatEnum } = useFormatEnum()
const api = useAesApi()
const route = useRoute()
const router = useRouter()
const pager = useCursorPager(50)

usePageChrome(computed(() => t('pages.artifacts')))

type CatalogTab = 'tools' | 'skills' | 'rules' | 'prompts' | 'packages' | 'routines' | 'reflexes'

/** Prefer type filter for collection kinds; catalog_kind kept for legacy tool tabs. */
const tabQuery: Record<CatalogTab, { type?: string, catalog_kind?: string | string[] }> = {
  tools: { catalog_kind: ['federated_tool', 'baseline_dsl'] },
  skills: { type: 'ARTIFACT_TYPE_SKILL' },
  rules: { type: 'ARTIFACT_TYPE_RULE' },
  prompts: { type: 'ARTIFACT_TYPE_PROMPT' },
  packages: { type: 'ARTIFACT_TYPE_PACKAGE' },
  routines: { type: 'ARTIFACT_TYPE_ROUTINE' },
  reflexes: { type: 'ARTIFACT_TYPE_REFLEX' }
}

const activeTab = ref<CatalogTab>((route.query.tab as CatalogTab) || 'tools')

watch(activeTab, (tab) => {
  router.replace({ query: { ...route.query, tab } })
})

const ALL_STATUSES = '__all__'

const statusFilter = ref(ALL_STATUSES)
const searchName = ref('')

const statusOptions = [
  { label: t('filters.allStatuses'), value: ALL_STATUSES },
  { label: 'DRAFT', value: 'ARTIFACT_STATUS_DRAFT' },
  { label: 'PUBLISHED', value: 'ARTIFACT_STATUS_PUBLISHED' },
  { label: 'DEPRECATED', value: 'ARTIFACT_STATUS_DEPRECATED' }
]

const catalogTabs = computed(() => [
  { label: t('catalog.tools'), value: 'tools' as CatalogTab, action: 'catalog.tab.tools' },
  { label: t('catalog.rules'), value: 'rules' as CatalogTab, action: 'catalog.tab.rules' },
  { label: t('catalog.skills'), value: 'skills' as CatalogTab, action: 'catalog.tab.skills' },
  { label: t('catalog.prompts'), value: 'prompts' as CatalogTab, action: 'catalog.tab.prompts' },
  { label: t('catalog.packages'), value: 'packages' as CatalogTab, action: 'catalog.tab.packages' },
  { label: t('catalog.routines'), value: 'routines' as CatalogTab, action: 'catalog.tab.routines' },
  { label: t('catalog.reflexes'), value: 'reflexes' as CatalogTab, action: 'catalog.tab.reflexes' }
])

function baseQuery() {
  return {
    ...pager.queryParams.value,
    ...(statusFilter.value !== ALL_STATUSES ? { status: statusFilter.value } : {}),
    ...(searchName.value.trim() ? { name: searchName.value.trim() } : {})
  }
}

async function fetchCatalog() {
  const q = tabQuery[activeTab.value]
  if (q.type) {
    return api.artifacts({ ...baseQuery(), type: q.type })
  }
  const kind = q.catalog_kind
  if (Array.isArray(kind)) {
    const results = await Promise.all(
      kind.map(catalogKind => api.artifacts({ ...baseQuery(), catalog_kind: catalogKind }))
    )
    const merged = new Map<string, Record<string, string>>()
    let nextToken = ''
    for (const res of results) {
      const list = (res as { artifacts?: Array<Record<string, string>> })?.artifacts ?? []
      for (const a of list) {
        if (a.id) merged.set(a.id, a)
      }
      const token = pager.extractNextToken(res)
      if (token) nextToken = token
    }
    return { artifacts: [...merged.values()], nextPageToken: nextToken }
  }
  return api.artifacts({ ...baseQuery(), ...(kind ? { catalog_kind: kind } : {}) })
}

function applyFilters() {
  pager.reset()
  refresh()
}

const { data, error, refresh, pending } = await useAsyncData(
  () => `artifacts-${activeTab.value}-${statusFilter.value}-${searchName.value}-${pager.pageToken.value}`,
  fetchCatalog,
  { watch: [activeTab, statusFilter, searchName, () => pager.pageToken.value] }
)

/** Deprecated rows are hidden unless the status filter asks for them (A5). */
const rows = computed(() => {
  const list = (data.value as { artifacts?: Array<Record<string, string>> })?.artifacts ?? []
  return list
    .filter(a => statusFilter.value === 'ARTIFACT_STATUS_DEPRECATED' || !String(a.status ?? '').endsWith('DEPRECATED'))
    .map(a => ({
      id: a.id,
      name: a.name,
      type: formatEnum(a.type, 'ARTIFACT_TYPE_'),
      status: formatEnum(a.status, 'ARTIFACT_STATUS_')
    }))
})

const createOpen = ref(false)
function onCreated(created: { id: string }) {
  if (created.id) router.push(`/artifacts/${created.id}`)
  else refresh()
}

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
          icon="i-lucide-plus"
          :label="t('artifacts.create.action')"
          data-action="catalog.create"
          @click="createOpen = true"
        />
        <UButton
          icon="i-lucide-refresh-cw"
          variant="ghost"
          color="neutral"
          :label="t('actions.refresh')"
          :loading="pending"
          data-action="catalog.refresh"
          @click="refresh()"
        />
      </template>
    </FeaturesShellPageToolbar>

    <FeaturesArtifactsArtifactCreateModal
      v-model:open="createOpen"
      @created="onCreated"
    />

    <div
      class="catalog-tabs"
      role="tablist"
    >
      <UButton
        v-for="tab in catalogTabs"
        :key="tab.value"
        size="sm"
        :variant="activeTab === tab.value ? 'solid' : 'ghost'"
        :label="tab.label"
        :data-action="tab.action"
        role="tab"
        :aria-selected="activeTab === tab.value"
        @click="activeTab = tab.value"
      />
    </div>

    <div class="list-page__filters">
      <UInput
        v-model="searchName"
        :placeholder="t('filters.searchName')"
        class="list-page__search"
        data-action="catalog.filter.name"
        @keyup.enter="applyFilters"
      />
      <div data-action="catalog.filter.status">
        <USelect
          v-model="statusFilter"
          :items="statusOptions"
          :placeholder="t('columns.status')"
          @update:model-value="applyFilters"
        />
      </div>
    </div>

    <UAlert
      v-if="error"
      color="error"
      :title="t('errors.loadFailed')"
      :description="error.message"
    />

    <div
      v-else-if="pending && rows.length === 0"
      class="list-page__skeleton"
    >
      <USkeleton class="h-10 w-full" />
      <USkeleton class="h-10 w-full" />
      <USkeleton class="h-10 w-full" />
    </div>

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
          <span data-action="catalog.open">
            <UButton
              :to="`/artifacts/${row.original.id}`"
              size="xs"
              variant="ghost"
              :label="t('actions.open')"
            />
          </span>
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

.catalog-tabs {
  margin-bottom: 0.25rem;
}

.list-page__filters {
  display: grid;
  grid-template-columns: 1fr;
  gap: 0.5rem;
}

@media (min-width: 768px) {
  .list-page__filters {
    grid-template-columns: 1fr 10rem;
  }
}

.list-page__skeleton {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.list-page__pager {
  display: flex;
  gap: 0.5rem;
  justify-content: flex-end;
  padding: 0.75rem 1rem;
  border-top: 1px solid var(--ui-border);
}
</style>
