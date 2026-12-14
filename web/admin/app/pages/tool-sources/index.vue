<script setup lang="ts">
import {
  configFromForm,
  emptyToolSourceForm,
  formFromSource,
  validateToolSourceForm
} from '~/composables/useToolSourceForm'

const { t } = useI18n()
const { formatEnum } = useFormatEnum()
const { formatTime } = useFormatTime()
const api = useAesApi()
const toast = useToast()

usePageChrome(computed(() => t('pages.toolSources')))

const ERROR_RETRY_SEC = 120

const validationHints: Record<string, string> = {
  name: 'toolSources.hintName',
  slug: 'toolSources.hintSlug',
  slugFormat: 'toolSources.hintSlugFormat',
  url: 'toolSources.hintUrl',
  command: 'toolSources.hintCommand',
  tools: 'toolSources.hintTools',
  toolsJson: 'toolSources.hintToolsJson'
}

function showValidationError(code: string | null) {
  if (!code) return
  toast.add({
    title: t('toolSources.invalidConfig'),
    description: t(validationHints[code] ?? 'toolSources.invalidConfig'),
    color: 'error'
  })
}

const { data, error, refresh, pending } = await useAsyncData('tool-sources', () => api.toolSources())

const createForm = reactive(emptyToolSourceForm())
const editForm = reactive(emptyToolSourceForm())
const showCreateModal = ref(false)
const editTarget = ref<{ id: string } | null>(null)
const deleteTarget = ref<{ id: string, name: string } | null>(null)
const deleting = ref(false)
const saving = ref(false)
const syncing = ref<Record<string, boolean>>({})

function statusColor(status: string) {
  if (status.includes('ACTIVE')) return 'success'
  if (status.includes('ERROR')) return 'error'
  if (status.includes('DISABLED')) return 'neutral'
  return 'info'
}

function parseTimestamp(row: Record<string, unknown>) {
  return row.lastSyncAt ?? row.last_sync_at
}

function nextRetryLabel(row: Record<string, unknown>) {
  const status = String(row.statusRaw ?? row.status ?? '')
  if (!status.includes('ERROR')) return '—'
  const lastSync = parseTimestamp(row)
  if (lastSync == null) return t('toolSources.retryNow')
  const lastMs = Date.parse(formatTime(lastSync))
  if (Number.isNaN(lastMs)) return t('toolSources.retrySoon')
  const remainingMs = ERROR_RETRY_SEC * 1000 - (Date.now() - lastMs)
  if (remainingMs <= 0) return t('toolSources.retryNow')
  const mins = Math.ceil(remainingMs / 60_000)
  return t('toolSources.retryIn', { min: mins })
}

type ToolSourceRow = Record<string, unknown> & {
  id: string
  name: string
  kind: string
  status: string
  statusRaw: string
  lastSyncLabel: string
  nextRetry: string
  lastError?: string
  last_error?: string
}

const rows = computed<ToolSourceRow[]>(() => {
  const list = (data.value as { sources?: Array<Record<string, unknown>> })?.sources ?? []
  return list.map(row => ({
    ...row,
    id: String(row.id),
    name: String(row.name),
    kind: formatEnum(String(row.kind ?? ''), 'TOOL_SOURCE_KIND_'),
    status: formatEnum(String(row.status ?? ''), 'TOOL_SOURCE_STATUS_'),
    statusRaw: String(row.status ?? ''),
    lastSyncLabel: formatTime(parseTimestamp(row)),
    nextRetry: nextRetryLabel(row),
    lastError: row.lastError as string | undefined,
    last_error: row.last_error as string | undefined
  }))
})

const hasErrorSources = computed(() =>
  rows.value.some(r => String(r.statusRaw).includes('ERROR'))
)

let refreshTimer: number | undefined

function startPolling() {
  if (refreshTimer != null) window.clearInterval(refreshTimer)
  const intervalMs = hasErrorSources.value ? 15_000 : 60_000
  refreshTimer = window.setInterval(() => refresh(), intervalMs)
}

onMounted(() => {
  startPolling()
  document.addEventListener('visibilitychange', onVisibility)
})

onUnmounted(() => {
  if (refreshTimer != null) window.clearInterval(refreshTimer)
  document.removeEventListener('visibilitychange', onVisibility)
})

watch(hasErrorSources, () => startPolling())

function onVisibility() {
  if (document.visibilityState === 'visible') refresh()
}

const columns = computed(() => [
  { accessorKey: 'name', header: t('columns.name') },
  { accessorKey: 'kind', header: t('columns.kind') },
  { accessorKey: 'status', header: t('columns.status') },
  { accessorKey: 'lastSyncLabel', header: t('toolSources.lastSync') },
  { accessorKey: 'nextRetry', header: t('toolSources.nextRetry') },
  { accessorKey: 'lastError', header: t('columns.lastError') },
  { id: 'actions', header: '' }
])

async function createSource() {
  const invalid = validateToolSourceForm(createForm)
  if (invalid) {
    showValidationError(invalid)
    return
  }
  saving.value = true
  try {
    let config: Record<string, unknown>
    try {
      config = configFromForm(createForm)
    } catch {
      toast.add({ title: t('toolSources.invalidConfig'), color: 'error' })
      return
    }
    const res = await api.createToolSource({
      name: createForm.name.trim(),
      slug: createForm.slug.trim(),
      kind: createForm.kind,
      config
    }) as { source?: { id?: string } }
    toast.add({ title: t('toolSources.created'), color: 'success' })
    Object.assign(createForm, emptyToolSourceForm())
    showCreateModal.value = false
    await refresh()
    const id = res.source?.id
    if (id) {
      await syncSource(id, false)
    }
  } catch (e: unknown) {
    const err = e as { data?: { message?: string }, message?: string }
    toast.add({
      title: t('toolSources.createFailed'),
      description: err.data?.message ?? err.message ?? String(e),
      color: 'error'
    })
  } finally {
    saving.value = false
  }
}

async function openEdit(row: Record<string, unknown>) {
  try {
    const res = await api.toolSource(String(row.id)) as { source?: Record<string, unknown> }
    if (res.source) {
      Object.assign(editForm, formFromSource(res.source))
      editTarget.value = { id: String(row.id) }
    }
  } catch (e: unknown) {
    const err = e as { data?: { message?: string }, message?: string }
    toast.add({
      title: t('errors.loadFailed'),
      description: err.data?.message ?? err.message ?? String(e),
      color: 'error'
    })
  }
}

async function saveEdit() {
  if (!editTarget.value) return
  const invalid = validateToolSourceForm(editForm, 'edit')
  if (invalid) {
    showValidationError(invalid)
    return
  }
  saving.value = true
  try {
    let config: Record<string, unknown>
    try {
      config = configFromForm(editForm)
    } catch {
      toast.add({ title: t('toolSources.invalidConfig'), color: 'error' })
      return
    }
    await api.updateToolSource(editTarget.value.id, {
      name: editForm.name.trim(),
      kind: editForm.kind,
      config
    })
    toast.add({ title: t('toolSources.updated'), color: 'success' })
    editTarget.value = null
    await refresh()
  } catch (e: unknown) {
    const err = e as { data?: { message?: string }, message?: string }
    toast.add({
      title: t('toolSources.updateFailed'),
      description: err.data?.message ?? err.message ?? String(e),
      color: 'error'
    })
  } finally {
    saving.value = false
  }
}

async function syncSource(id: string, notify = true) {
  syncing.value[id] = true
  try {
    const res = await api.syncToolSource(id) as { toolsSynced?: number }
    if (notify) {
      toast.add({
        title: `${t('toolSources.syncStarted')} · ${res.toolsSynced ?? 0}`,
        color: 'success'
      })
    }
    await refresh()
  } catch (e: unknown) {
    const err = e as { data?: { message?: string }, message?: string }
    if (notify) {
      toast.add({
        title: t('toolSources.syncFailed'),
        description: err.data?.message ?? err.message ?? String(e),
        color: 'error'
      })
    }
    await refresh()
  } finally {
    syncing.value[id] = false
  }
}

async function healthCheck(id: string) {
  try {
    const res = await api.healthCheckToolSource(id) as { healthy?: boolean, message?: string }
    toast.add({
      title: res.healthy ? t('toolSources.healthOk') : t('toolSources.healthFailed'),
      description: res.message,
      color: res.healthy ? 'success' : 'error'
    })
  } catch (e: unknown) {
    const err = e as { data?: { message?: string }, message?: string }
    toast.add({
      title: t('toolSources.healthFailed'),
      description: err.data?.message ?? err.message ?? String(e),
      color: 'error'
    })
  }
}

function confirmDelete(row: { id: string, name: string }) {
  deleteTarget.value = row
}

async function deleteSource() {
  if (!deleteTarget.value) {
    return
  }
  deleting.value = true
  try {
    await api.deleteToolSource(deleteTarget.value.id)
    toast.add({ title: t('toolSources.deleted'), color: 'success' })
    deleteTarget.value = null
    await refresh()
  } catch (e: unknown) {
    const err = e as { data?: { message?: string }, message?: string }
    toast.add({
      title: t('toolSources.deleteFailed'),
      description: err.data?.message ?? err.message ?? String(e),
      color: 'error'
    })
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <div class="space-y-6">
    <FeaturesShellPageToolbar>
      <template #actions>
        <UButton
          icon="i-lucide-plus"
          :label="t('actions.create')"
          data-action="toolSources.create"
          @click="showCreateModal = true"
        />
        <UButton
          icon="i-lucide-refresh-cw"
          :label="t('actions.refresh')"
          :loading="pending"
          data-action="toolSources.refresh"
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
        <template #name-cell="{ row }">
          <span data-action="toolSources.openTools">
            <UButton
              :to="`/tool-sources/${row.original.id}/tools`"
              size="xs"
              variant="link"
              :label="String(row.original.name)"
            />
          </span>
        </template>
        <template #status-cell="{ row }">
          <div class="tool-source-status">
            <UBadge
              :color="statusColor(String(row.original.statusRaw))"
              :label="String(row.original.status)"
            />
            <UButton
              size="xs"
              variant="ghost"
              icon="i-lucide-refresh-cw"
              :loading="Boolean(syncing[row.original.id as string])"
              :aria-label="t('actions.sync')"
              data-action="toolSources.sync"
              @click="syncSource(String(row.original.id))"
            />
            <UButton
              size="xs"
              variant="ghost"
              icon="i-lucide-heart-pulse"
              :aria-label="t('toolSources.healthCheck')"
              data-action="toolSources.healthCheck"
              @click="healthCheck(String(row.original.id))"
            />
          </div>
        </template>
        <template #lastError-cell="{ row }">
          <span class="tool-source-error">{{ row.original.lastError || row.original.last_error || '—' }}</span>
        </template>
        <template #actions-cell="{ row }">
          <div class="tool-source-actions">
            <UButton
              size="xs"
              variant="ghost"
              icon="i-lucide-pencil"
              :aria-label="t('actions.edit')"
              data-action="toolSources.edit"
              @click="openEdit(row.original)"
            />
            <UButton
              size="xs"
              variant="ghost"
              color="error"
              icon="i-lucide-trash-2"
              :aria-label="t('actions.delete')"
              data-action="toolSources.delete"
              @click="confirmDelete({ id: String(row.original.id), name: String(row.original.name) })"
            />
          </div>
        </template>
      </UTable>
      <FeaturesSharedEmptyState v-else />
    </UCard>

    <UModal
      :open="showCreateModal"
      :title="t('toolSources.addTitle')"
      @update:open="(open) => { if (!open) showCreateModal = false }"
    >
      <template #body>
        <FeaturesToolSourcesToolSourceForm
          :model-value="createForm"
          @update:model-value="(v) => Object.assign(createForm, v)"
        />
      </template>
      <template #footer>
        <UButton
          variant="ghost"
          :label="t('actions.cancel')"
          @click="showCreateModal = false"
        />
        <UButton
          :label="t('actions.create')"
          :loading="saving"
          @click="createSource"
        />
      </template>
    </UModal>

    <UModal
      :open="Boolean(editTarget)"
      :title="t('toolSources.editTitle', { name: editForm.name })"
      @update:open="(open) => { if (!open) editTarget = null }"
    >
      <template #body>
        <FeaturesToolSourcesToolSourceForm
          :model-value="editForm"
          mode="edit"
          @update:model-value="(v) => Object.assign(editForm, v)"
        />
      </template>
      <template #footer>
        <UButton
          variant="ghost"
          :label="t('actions.cancel')"
          @click="editTarget = null"
        />
        <UButton
          :label="t('actions.save')"
          :loading="saving"
          @click="saveEdit"
        />
      </template>
    </UModal>

    <UModal
      :open="Boolean(deleteTarget)"
      :title="t('toolSources.deleteTitle')"
      @update:open="(open) => { if (!open) deleteTarget = null }"
    >
      <template #body>
        <p class="delete-copy">
          {{ t('toolSources.deleteBody', { name: deleteTarget?.name ?? '' }) }}
        </p>
      </template>
      <template #footer>
        <UButton
          variant="ghost"
          :label="t('actions.cancel')"
          @click="deleteTarget = null"
        />
        <UButton
          color="error"
          :label="t('actions.delete')"
          :loading="deleting"
          @click="deleteSource"
        />
      </template>
    </UModal>
  </div>
</template>

<style scoped>
.tool-source-status,
.tool-source-actions {
  display: flex;
  align-items: center;
  gap: 0.25rem;
}

.tool-source-error {
  font-size: 0.75rem;
  color: var(--ui-text-muted);
  max-width: 16rem;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.delete-copy {
  font-size: 0.875rem;
}

.delete-copy--muted {
  margin-top: 0.5rem;
  color: var(--ui-text-muted);
}

.list-page__skeleton {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
</style>
