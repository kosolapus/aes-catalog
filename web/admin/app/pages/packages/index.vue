<script setup lang="ts">
import { downloadBlob, packageZipName, refZipName } from '~/composables/packageExport'
import { DEFAULT_EXPORT_TARGET } from '~/composables/useAesApi'

const { t } = useI18n()
const { formatEnum } = useFormatEnum()
const api = useAesApi()
const toast = useToast()
const pager = useCursorPager(50)
const exportingId = ref('')
const showArchived = ref(false)
const importOpen = ref(false)
const exportRef = ref('')
const exportingRef = ref(false)

async function exportRow(row: { id: string, name: string, version: string }) {
  exportingId.value = row.id
  try {
    const blob = await api.packageExportZip(row.id) as Blob
    downloadBlob(blob, packageZipName(row.name, row.version, DEFAULT_EXPORT_TARGET))
  } catch (e) {
    toast.add({
      title: t('artifacts.package.exportFailed'),
      description: e instanceof Error ? e.message : String(e),
      color: 'error'
    })
  } finally {
    exportingId.value = ''
  }
}

async function exportByRef() {
  const ref = exportRef.value.trim()
  if (!ref) return
  exportingRef.value = true
  try {
    const blob = await api.refExportZip(ref) as Blob
    downloadBlob(blob, refZipName(ref, DEFAULT_EXPORT_TARGET))
  } catch (e) {
    const err = e as { data?: { detail?: string }, message?: string }
    toast.add({
      title: t('artifacts.package.exportFailed'),
      description: err.data?.detail || err.message || String(e),
      color: 'error'
    })
  } finally {
    exportingRef.value = false
  }
}

usePageChrome(computed(() => t('pages.packages')))

const { data, error, refresh, pending } = await useAsyncData(
  () => `packages-${pager.pageToken.value}`,
  () => api.artifacts({ ...pager.queryParams.value, type: 'ARTIFACT_TYPE_PACKAGE' }),
  { watch: [() => pager.pageToken.value] }
)

type Row = {
  id: string
  name: string
  description: string
  type: string
  status: string
  rawStatus: string
  pins: number
  version: string
  group: 'set' | 'import'
}

/**
 * A package is a curated set when an operator tagged it with a role or
 * package taxonomy ref; archive imports (`kind.package` only, "Imported from"
 * changelog) stay in the Imports group until tagged.
 */
function groupOf(refs: string[], changelog: string): Row['group'] {
  const curated = refs.some(r => r.startsWith('role.') || r.startsWith('package.'))
  if (curated) return 'set'
  if (changelog.startsWith('Imported from')) return 'import'
  return refs.some(r => r.startsWith('source.')) ? 'import' : 'set'
}

const allRows = computed<Row[]>(() => {
  const list = (data.value as { artifacts?: Array<Record<string, unknown>> })?.artifacts ?? []
  return list.map((a) => {
    const content = (a.content ?? {}) as Record<string, unknown>
    const pins = Array.isArray(content.pins) ? content.pins.length : 0
    const refs = (a.ontologyRefs ?? a.ontology_refs ?? []) as string[]
    const rawStatus = String(a.status ?? '')
    return {
      id: String(a.id ?? ''),
      name: String(a.name ?? ''),
      description: String(a.description ?? ''),
      type: formatEnum(String(a.type ?? ''), 'ARTIFACT_TYPE_'),
      status: formatEnum(rawStatus, 'ARTIFACT_STATUS_'),
      rawStatus,
      pins,
      version: String(a.version ?? ''),
      group: groupOf(refs, String(content.changelog ?? ''))
    }
  })
})

const visibleRows = computed(() => allRows.value.filter(r => showArchived.value || !r.rawStatus.endsWith('DEPRECATED')))
const setRows = computed(() => visibleRows.value.filter(r => r.group === 'set'))
const importRows = computed(() => visibleRows.value.filter(r => r.group === 'import'))
const archivedCount = computed(() => allRows.value.filter(r => r.rawStatus.endsWith('DEPRECATED')).length)

const nextPageToken = computed(() => pager.extractNextToken(data.value))

const columns = computed(() => [
  { accessorKey: 'name', header: t('columns.name') },
  { accessorKey: 'version', header: t('artifacts.package.colVersion') },
  { accessorKey: 'pins', header: t('artifacts.package.pinsColumn') },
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
          to="/packages/new"
          data-action="packages.create"
        />
        <UButton
          icon="i-lucide-upload"
          variant="outline"
          color="neutral"
          :label="t('packagesPage.import.button')"
          data-action="packages.import"
          @click="importOpen = true"
        />
        <UButton
          icon="i-lucide-refresh-cw"
          variant="ghost"
          color="neutral"
          :label="t('actions.refresh')"
          :loading="pending"
          data-action="packages.refresh"
          @click="refresh()"
        />
      </template>
    </FeaturesShellPageToolbar>

    <div class="list-page__filters">
      <form
        class="ref-export"
        data-action="packages.exportRef.form"
        @submit.prevent="exportByRef"
      >
        <UInput
          v-model="exportRef"
          size="sm"
          icon="i-lucide-tag"
          :placeholder="t('packagesPage.exportRefPlaceholder')"
          :title="t('packagesPage.exportRefHint')"
          class="ref-export__input"
          data-action="packages.exportRef.ref"
        />
        <UButton
          type="submit"
          size="sm"
          variant="soft"
          icon="i-lucide-download"
          :label="t('packagesPage.exportRef')"
          :loading="exportingRef"
          :disabled="!exportRef.trim()"
          data-action="packages.exportRef"
        />
      </form>
      <UCheckbox
        v-if="archivedCount"
        v-model="showArchived"
        :label="`${t('packagesPage.showArchived')} (${archivedCount})`"
        data-action="packages.showArchived"
      />
    </div>

    <UAlert
      v-if="error"
      color="error"
      :title="t('errors.loadFailed')"
      :description="error.message"
    />

    <template v-else>
      <section
        v-for="group in [
          { key: 'set', label: t('packagesPage.groupSets'), rows: setRows },
          { key: 'import', label: t('packagesPage.groupImports'), rows: importRows }
        ]"
        :key="group.key"
        class="pkg-group"
        :data-action="`packages.group.${group.key}`"
      >
        <header
          v-if="group.key === 'import' ? group.rows.length > 0 : true"
          class="pkg-group__head"
        >
          <span class="pkg-group__title">{{ group.label }}</span>
          <UBadge
            :label="String(group.rows.length)"
            color="neutral"
            variant="subtle"
            size="sm"
          />
          <span
            v-if="group.key === 'import'"
            class="pkg-group__hint"
          >{{ t('packagesPage.groupHint') }}</span>
        </header>
        <UCard
          v-if="group.key === 'set' || group.rows.length > 0"
          :ui="{ body: 'p-0 sm:p-0' }"
        >
          <UTable
            v-if="group.rows.length > 0"
            :data="group.rows"
            :columns="columns"
          >
            <template #name-cell="{ row }">
              <div class="pkg-name">
                <span class="pkg-name__id">{{ row.original.name }}</span>
                <span
                  v-if="row.original.description"
                  class="pkg-name__desc"
                >{{ row.original.description }}</span>
              </div>
            </template>
            <template #actions-cell="{ row }">
              <UButton
                size="xs"
                variant="ghost"
                icon="i-lucide-download"
                :label="t('artifacts.package.export')"
                :loading="exportingId === row.original.id"
                data-action="packages.export"
                @click="exportRow(row.original)"
              />
              <UButton
                :to="`/artifacts/${row.original.id}`"
                size="xs"
                variant="ghost"
                :label="t('actions.open')"
                data-action="packages.open"
              />
            </template>
          </UTable>
          <FeaturesSharedEmptyState v-else />
        </UCard>
      </section>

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
    </template>

    <FeaturesArtifactsImportArchiveModal
      v-model:open="importOpen"
      @imported="refresh()"
    />
  </div>
</template>

<style scoped>
.list-page {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.list-page__filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
}

.ref-export {
  display: flex;
  gap: 0.375rem;
  align-items: center;
}

.ref-export__input {
  min-width: 14rem;
}

.pkg-group {
  display: flex;
  flex-direction: column;
  gap: 0.375rem;
}

.pkg-group__head {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0 0.125rem;
}

.pkg-group__title {
  font-size: 0.8125rem;
  font-weight: 600;
  letter-spacing: -0.01em;
}

.pkg-group__hint {
  font-size: 0.75rem;
  color: var(--ui-text-dimmed);
}

.pkg-name {
  display: flex;
  flex-direction: column;
  gap: 0.125rem;
  min-width: 0;
}

.pkg-name__id {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 0.8125rem;
}

.pkg-name__desc {
  font-size: 0.75rem;
  color: var(--ui-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 40rem;
}

.list-page__pager {
  display: flex;
  gap: 0.5rem;
  justify-content: flex-end;
  padding: 0.75rem 1rem;
  border-top: 1px solid var(--ui-border);
}
</style>
