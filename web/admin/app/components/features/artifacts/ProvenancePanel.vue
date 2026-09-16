<script setup lang="ts">
export type ProvenanceParent = {
  id?: string
  name?: string
  type?: string
  status?: string
  version?: string
}

export type ProvenanceSession = {
  sessionId?: string
  session_id?: string
  agentId?: string
  agent_id?: string
  startedAt?: string
  started_at?: string
}

export type PromotionRecord = {
  fromStatus?: string
  from_status?: string
  toStatus?: string
  to_status?: string
  at?: string
  actor?: string
  reason?: string
  trigger?: string
}

export type ProvenanceData = {
  artifactId?: string
  artifact_id?: string
  createdBy?: string
  created_by?: string
  parents?: ProvenanceParent[]
  sourceSessions?: ProvenanceSession[]
  source_sessions?: ProvenanceSession[]
  promotionChain?: PromotionRecord[]
  promotion_chain?: PromotionRecord[]
}

const props = defineProps<{
  data: ProvenanceData | null | undefined
  loading?: boolean
}>()

const { t } = useI18n()

const createdBy = computed(() => props.data?.createdBy ?? props.data?.created_by ?? '')
const parents = computed(() => props.data?.parents ?? [])
const sessions = computed(() => props.data?.sourceSessions ?? props.data?.source_sessions ?? [])
const promotions = computed(() => props.data?.promotionChain ?? props.data?.promotion_chain ?? [])

function sessionId(s: ProvenanceSession) {
  return s.sessionId ?? s.session_id ?? ''
}

function sessionAgent(s: ProvenanceSession) {
  return s.agentId ?? s.agent_id ?? '—'
}

function promoFrom(r: PromotionRecord) {
  return r.fromStatus ?? r.from_status ?? '—'
}

function promoTo(r: PromotionRecord) {
  return r.toStatus ?? r.to_status ?? '—'
}
const hasContent = computed(() =>
  Boolean(createdBy.value || parents.value.length || sessions.value.length || promotions.value.length)
)

const isToolLike = computed(() => {
  const empty = !props.data
    || (!createdBy.value && !parents.value.length && !sessions.value.length && !promotions.value.length)
  return empty
})
</script>

<template>
  <div class="provenance-panel">
    <USkeleton
      v-if="loading"
      class="h-32"
    />
    <p
      v-else-if="!data || !hasContent"
      class="provenance-empty"
      data-section="provenance-empty"
    >
      {{ isToolLike ? t('provenance.emptyTool') : t('provenance.emptyGeneric') }}
    </p>
    <template v-else-if="data">
      <section
        v-if="createdBy"
        class="provenance-section"
      >
        <h3 class="provenance-heading">
          {{ t('provenance.createdBy') }}
        </h3>
        <p>{{ createdBy }}</p>
      </section>

      <section
        v-if="parents.length"
        class="provenance-section"
      >
        <h3 class="provenance-heading">
          {{ t('provenance.parents') }}
        </h3>
        <ul class="provenance-list">
          <li
            v-for="p in parents"
            :key="p.id"
          >
            <NuxtLink
              v-if="p.id"
              :to="`/artifacts/${p.id}`"
              class="provenance-link"
            >
              {{ p.name || p.id }}
            </NuxtLink>
            <span v-else>{{ p.name || '—' }}</span>
            <span class="provenance-meta">
              {{ p.type }} · {{ p.status }} · v{{ p.version || '?' }}
            </span>
          </li>
        </ul>
      </section>

      <section
        v-if="sessions.length"
        class="provenance-section"
      >
        <h3 class="provenance-heading">
          {{ t('provenance.sessions') }}
        </h3>
        <ul class="provenance-list">
          <li
            v-for="s in sessions"
            :key="sessionId(s)"
          >
            <NuxtLink
              v-if="sessionId(s)"
              :to="`/sessions/${sessionId(s)}`"
              class="provenance-link"
            >
              {{ sessionId(s) }}
            </NuxtLink>
            <span class="provenance-meta">
              {{ t('columns.agent') }}: {{ sessionAgent(s) }}
            </span>
          </li>
        </ul>
      </section>

      <section
        v-if="promotions.length"
        class="provenance-section"
      >
        <h3 class="provenance-heading">
          {{ t('provenance.promotionChain') }}
        </h3>
        <ol class="provenance-promotions">
          <li
            v-for="(r, idx) in promotions"
            :key="idx"
          >
            <UBadge
              :label="`${promoFrom(r)} → ${promoTo(r)}`"
              color="info"
            />
            <span
              v-if="r.actor"
              class="provenance-meta"
            >{{ r.actor }}</span>
            <span
              v-if="r.reason"
              class="provenance-meta"
            >— {{ r.reason }}</span>
            <span
              v-if="r.at"
              class="provenance-meta"
            >{{ r.at }}</span>
          </li>
        </ol>
      </section>
    </template>
  </div>
</template>

<style scoped>
.provenance-panel {
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
}

.provenance-empty {
  font-size: 0.875rem;
  color: var(--ui-text-muted);
  padding: 0.5rem 0;
}

.provenance-section {
  padding: 0.25rem 0;
}

.provenance-section + .provenance-section {
  padding-top: 1rem;
  border-top: 1px solid var(--ui-border);
}

.provenance-heading {
  font-size: 0.75rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--ui-text-muted);
  margin-bottom: 0.5rem;
}

.provenance-list,
.provenance-promotions {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  list-style: none;
  padding: 0;
  margin: 0;
}

.provenance-promotions {
  list-style: decimal;
  padding-left: 1.25rem;
}

.provenance-link {
  font-weight: 500;
  color: var(--ui-primary);
}

.provenance-meta {
  display: block;
  font-size: 0.75rem;
  color: var(--ui-text-muted);
  margin-top: 0.125rem;
}
</style>
