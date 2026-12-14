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

const { t, locale } = useI18n()

function formatPromoAt(value: unknown): string {
  if (value == null || value === '') return ''
  const d = new Date(String(value))
  if (Number.isNaN(d.getTime())) return String(value)
  return d.toLocaleString(locale.value, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  })
}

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
  <div
    class="provenance"
    data-section="provenance"
  >
    <USkeleton
      v-if="loading"
      class="h-24"
    />
    <p
      v-else-if="!data || !hasContent"
      class="provenance__empty"
      data-section="provenance-empty"
    >
      {{ isToolLike ? t('provenance.emptyTool') : t('provenance.emptyGeneric') }}
    </p>
    <template v-else-if="data">
      <div
        v-if="createdBy"
        class="provenance__row"
      >
        <span class="provenance__key">{{ t('provenance.createdBy') }}</span>
        <span class="provenance__value">{{ createdBy }}</span>
      </div>

      <section
        v-if="parents.length"
        class="provenance__block"
      >
        <span class="provenance__label">{{ t('provenance.parents') }}</span>
        <ul class="provenance__list">
          <li
            v-for="p in parents"
            :key="p.id"
            class="provenance__item"
          >
            <NuxtLink
              v-if="p.id"
              :to="`/artifacts/${p.id}`"
              class="provenance__link"
            >
              {{ p.name || p.id }}
            </NuxtLink>
            <span
              v-else
              class="provenance__value"
            >{{ p.name || '—' }}</span>
            <span class="provenance__meta">
              {{ [p.type, p.status, p.version ? `v${p.version}` : null].filter(Boolean).join(' · ') }}
            </span>
          </li>
        </ul>
      </section>

      <section
        v-if="sessions.length"
        class="provenance__block"
      >
        <span class="provenance__label">{{ t('provenance.sessions') }}</span>
        <ul class="provenance__list">
          <li
            v-for="s in sessions"
            :key="sessionId(s)"
            class="provenance__item"
          >
            <NuxtLink
              v-if="sessionId(s)"
              :to="`/sessions/${sessionId(s)}`"
              class="provenance__link"
            >
              {{ sessionId(s) }}
            </NuxtLink>
            <span class="provenance__meta">{{ sessionAgent(s) }}</span>
          </li>
        </ul>
      </section>

      <section
        v-if="promotions.length"
        class="provenance__block"
      >
        <span class="provenance__label">{{ t('provenance.promotionChain') }}</span>
        <ol class="provenance__timeline">
          <li
            v-for="(r, idx) in promotions"
            :key="idx"
            class="provenance__step"
          >
            <span
              class="provenance__dot"
              aria-hidden="true"
            />
            <div class="provenance__step-body">
              <span class="provenance__transition">{{ promoFrom(r) }} → {{ promoTo(r) }}</span>
              <span
                v-if="r.actor"
                class="provenance__meta"
              >{{ r.actor }}</span>
              <span
                v-if="r.reason"
                class="provenance__meta"
              >{{ r.reason }}</span>
              <span
                v-if="r.at"
                class="provenance__meta provenance__time"
              >{{ formatPromoAt(r.at) }}</span>
            </div>
          </li>
        </ol>
      </section>
    </template>
  </div>
</template>

<style scoped>
.provenance {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.provenance__empty {
  margin: 0;
  font-size: 0.75rem;
  line-height: 1.45;
  color: var(--ui-text-muted);
}

.provenance__row {
  display: grid;
  grid-template-columns: 5.25rem minmax(0, 1fr);
  gap: 0.5rem;
  align-items: baseline;
}

.provenance__key,
.provenance__label {
  font-size: 0.75rem;
  color: var(--ui-text-muted);
  line-height: 1.2;
}

.provenance__label {
  display: block;
  margin-bottom: 0.375rem;
  font-weight: 500;
}

.provenance__value {
  font-size: 0.8125rem;
  color: var(--ui-text-highlighted);
  word-break: break-word;
}

.provenance__block {
  min-width: 0;
}

.provenance__list,
.provenance__timeline {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}

.provenance__list {
  gap: 0.5rem;
}

.provenance__item {
  display: flex;
  flex-direction: column;
  gap: 0.125rem;
  min-width: 0;
}

.provenance__link {
  font-size: 0.8125rem;
  font-weight: 500;
  color: var(--ui-text-highlighted);
  text-decoration: underline;
  text-decoration-color: color-mix(in oklab, var(--ui-border) 80%, transparent);
  text-underline-offset: 0.15em;
}

.provenance__link:hover {
  color: var(--ui-primary);
  text-decoration-color: var(--ui-primary);
}

.provenance__meta {
  font-size: 0.6875rem;
  line-height: 1.4;
  color: var(--ui-text-dimmed);
}

.provenance__timeline {
  gap: 0;
}

.provenance__step {
  position: relative;
  display: grid;
  grid-template-columns: 0.75rem minmax(0, 1fr);
  gap: 0.5rem;
  padding-bottom: 0.75rem;
}

.provenance__step:last-child {
  padding-bottom: 0;
}

.provenance__step:not(:last-child)::before {
  content: '';
  position: absolute;
  left: 0.3rem;
  top: 0.7rem;
  bottom: 0;
  width: 1px;
  background: var(--ui-border);
}

.provenance__dot {
  width: 0.375rem;
  height: 0.375rem;
  margin-top: 0.4rem;
  border-radius: 999px;
  background: var(--ui-text-dimmed);
  justify-self: center;
  box-shadow: 0 0 0 2px color-mix(in oklab, var(--ui-bg-muted) 40%, var(--ui-bg));
}

.provenance__step-body {
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
  min-width: 0;
}

.provenance__transition {
  display: inline-flex;
  align-items: center;
  width: fit-content;
  max-width: 100%;
  font-size: 0.75rem;
  font-weight: 550;
  line-height: 1.3;
  letter-spacing: -0.01em;
  color: var(--ui-text-highlighted);
  padding: 0.15rem 0.4rem;
  border-radius: 0.25rem;
  background: color-mix(in oklab, var(--ui-bg-elevated) 88%, var(--ui-bg-muted));
  border: 1px solid color-mix(in oklab, var(--ui-border) 85%, transparent);
}

.provenance__time {
  font-variant-numeric: tabular-nums;
}
</style>
