<script setup lang="ts">
const { t } = useI18n()
const { formatTime } = useFormatTime()
const { flattenStruct } = useDisplayValue()
const api = useAesApi()
const pager = useCursorPager(50)
const route = useRoute()
const router = useRouter()

usePageChrome(computed(() => t('pages.audit')))

const actorFilter = ref(String(route.query.actor ?? ''))
const actionFilter = ref(String(route.query.action ?? ''))

watch(
  () => route.query,
  (q) => {
    actorFilter.value = String(q.actor ?? '')
    actionFilter.value = String(q.action ?? '')
  }
)

function buildQuery() {
  return {
    ...pager.queryParams.value,
    ...(actorFilter.value.trim() ? { actor: actorFilter.value.trim() } : {}),
    ...(actionFilter.value.trim() ? { action: actionFilter.value.trim() } : {})
  }
}

function applyFilters() {
  const q = { ...route.query } as Record<string, string | undefined>
  q.actor = actorFilter.value.trim() || undefined
  q.action = actionFilter.value.trim() || undefined
  q.page_token = undefined
  pager.reset()
  router.replace({ query: q })
}

const { data, error, refresh, pending } = await useAsyncData(
  () => `audit-${actorFilter.value}-${actionFilter.value}-${pager.pageToken.value}`,
  () => api.auditEvents(buildQuery()),
  { watch: [actorFilter, actionFilter, () => pager.pageToken.value] }
)

const expandedId = ref<string | null>(null)

type AuditRow = Record<string, unknown> & {
  id: string
  summary: string
  detailFields: ReturnType<typeof flattenStruct>
}

function auditSummary(action: string, details?: Record<string, unknown>) {
  if (!details) return '—'
  const parts: string[] = []
  const push = (key: string, label?: string) => {
    if (details[key] != null && details[key] !== '') {
      parts.push(`${label ?? key}: ${String(details[key])}`)
    }
  }
  push('source_name', 'source')
  push('tool_name', 'tool')
  push('namespaced_name', 'name')
  push('reason')
  if (details.tools_total != null) parts.push(`total=${details.tools_total}`)
  if (details.tools_added != null) parts.push(`+${details.tools_added}`)
  if (details.tools_removed != null) parts.push(`-${details.tools_removed}`)
  if (details.artifact_id != null) parts.push(`artifact=${details.artifact_id}`)
  if (parts.length) return parts.join(' · ')
  return action.replaceAll('.', ' · ')
}

const rows = computed<AuditRow[]>(() => {
  return ((data.value as { events?: Array<Record<string, unknown>> })?.events ?? []).map((ev, index) => {
    const details = ev.details as Record<string, unknown> | undefined
    const action = String(ev.action ?? '')
    return {
      ...ev,
      id: String(ev.id ?? index),
      createdAt: formatTime(ev.createdAt ?? ev.created_at),
      summary: auditSummary(action, details),
      detailFields: flattenStruct(details ?? {})
    }
  })
})

const nextPageToken = computed(() => pager.extractNextToken(data.value))

function toggleExpand(id: string) {
  expandedId.value = expandedId.value === id ? null : id
}
</script>

<template>
  <div class="list-page">
    <FeaturesShellPageToolbar>
      <template #actions>
        <UButton
          icon="i-lucide-refresh-cw"
          :label="t('actions.refresh')"
          :loading="pending"
          data-action="audit.refresh"
          @click="refresh()"
        />
      </template>
    </FeaturesShellPageToolbar>

    <div class="list-page__filters">
      <UInput
        v-model="actorFilter"
        :placeholder="t('audit.actorFilter')"
        data-action="audit.filter.actor"
        @keyup.enter="applyFilters"
      />
      <UInput
        v-model="actionFilter"
        :placeholder="t('audit.actionFilter')"
        data-action="audit.filter.action"
        @keyup.enter="applyFilters"
      />
      <UButton
        size="sm"
        variant="outline"
        :label="t('actions.filter')"
        data-action="audit.filter.apply"
        @click="applyFilters"
      />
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
      <USkeleton class="h-16 w-full" />
      <USkeleton class="h-16 w-full" />
      <USkeleton class="h-16 w-full" />
    </div>

    <UCard
      v-else
      :ui="{ body: 'p-0 sm:p-0' }"
    >
      <div class="audit-list">
        <article
          v-for="row in rows"
          :key="row.id"
          class="audit-row"
        >
          <div class="audit-row__main">
            <span class="audit-row__time">{{ row.createdAt }}</span>
            <span class="audit-row__actor">{{ row.actor }}</span>
            <UBadge
              size="sm"
              color="neutral"
              :label="String(row.action)"
              class="audit-row__badge"
            />
            <span class="audit-row__summary">{{ row.summary }}</span>
            <span
              v-if="row.artifactId"
              data-action="audit.openArtifact"
            >
              <UButton
                size="xs"
                variant="link"
                :to="`/artifacts/${row.artifactId}`"
                :label="String(row.artifactId)"
                class="audit-row__artifact"
              />
            </span>
            <UButton
              size="xs"
              variant="ghost"
              :icon="expandedId === row.id ? 'i-lucide-chevron-up' : 'i-lucide-chevron-down'"
              data-action="audit.expand"
              @click="toggleExpand(row.id)"
            />
          </div>
          <div
            v-if="expandedId === row.id"
            class="audit-row__details"
          >
            <FeaturesSharedKvPanel :fields="row.detailFields" />
          </div>
        </article>
        <FeaturesSharedEmptyState v-if="rows.length === 0" />
      </div>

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

.list-page__filters {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
}

.list-page__skeleton {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.audit-list {
  display: flex;
  flex-direction: column;
}

.audit-row {
  border-bottom: 1px solid var(--ui-border);
}

.audit-row:last-child {
  border-bottom: none;
}

.audit-row__main {
  display: grid;
  grid-template-columns: 11rem 8rem auto 1fr auto auto;
  gap: 0.75rem;
  align-items: center;
  padding: 0.75rem 1rem;
  font-size: 0.8125rem;
}

.audit-row__time,
.audit-row__actor {
  font-variant-numeric: tabular-nums;
}

.audit-row__actor {
  color: var(--ui-text-muted);
}

.audit-row__summary {
  color: var(--ui-text-toned);
}

.audit-row__details {
  padding: 0 1rem 1rem;
}

.list-page__pager {
  display: flex;
  gap: 0.5rem;
  justify-content: flex-end;
  padding: 0.75rem 1rem;
  border-top: 1px solid var(--ui-border);
}

@media (max-width: 960px) {
  .audit-row__main {
    grid-template-columns: 1fr;
    gap: 0.375rem;
  }

  .audit-row__time {
    font-size: 0.75rem;
    color: var(--ui-text-muted);
  }

  .audit-row__badge {
    justify-self: start;
  }

  .audit-row__artifact {
    justify-self: start;
  }
}
</style>
