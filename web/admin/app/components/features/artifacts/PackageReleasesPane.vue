<script setup lang="ts">
/**
 * Package releases: immutable, revision-pinned snapshots projects lock to.
 * "Plan" runs a dry run and shows what changed since the previous release
 * with the suggested semver bump; "Publish" freezes it.
 */
type ReleaseAtom = { kind: string, name: string, revision: string, label?: string, alias?: string }
type Release = { version: string, digest: string, notes?: string, actor?: string, created_at: string, atoms: ReleaseAtom[] }
type Plan = { release: Release, previous?: string, suggested_bump?: string, dry_run?: boolean }

const props = defineProps<{ packageName: string }>()
const emit = defineEmits<{ published: [version: string] }>()
const { t } = useI18n()
const api = useAesApi()
const toast = useToast()

const { data, error, refresh, pending } = await useAsyncData(
  () => `package-releases-${props.packageName}`,
  () => api.packageReleases(props.packageName) as Promise<{ releases?: Release[] }>,
  { watch: [() => props.packageName] }
)
const releases = computed(() => data.value?.releases ?? [])
const latest = computed(() => releases.value[0])

const plan = ref<Plan | null>(null)
const planError = ref('')
const notes = ref('')
const version = ref('')
const busy = ref(false)

function detail(e: unknown) {
  // The BFF re-throws upstream problems with the problem document in data.
  const err = e as { data?: { detail?: string, data?: { detail?: string } }, message?: string }
  return err?.data?.detail || err?.data?.data?.detail || err?.message || String(e)
}

async function planRelease() {
  busy.value = true
  planError.value = ''
  try {
    plan.value = await api.publishRelease(props.packageName, { dry_run: true }) as Plan
    version.value = plan.value.release.version
  } catch (e) {
    plan.value = null
    planError.value = detail(e)
  } finally {
    busy.value = false
  }
}

// Imported and agent-built sets arrive as drafts: the release cannot
// freeze an atom that was never published, so offer to approve them.
const draftsBlock = computed(() => /never published/.test(planError.value))

async function publishDrafts() {
  busy.value = true
  try {
    const res = await api.publishPackageDrafts(props.packageName)
    toast.add({ title: t('releases.draftsPublished', { count: res.published.length }), color: 'success' })
  } catch (e) {
    planError.value = detail(e)
    busy.value = false
    return
  }
  busy.value = false
  await planRelease()
}

async function publish() {
  busy.value = true
  try {
    const res = await api.publishRelease(props.packageName, { version: version.value, notes: notes.value }) as Plan
    toast.add({ title: t('releases.published', { version: res.release.version }), color: 'success' })
    plan.value = null
    notes.value = ''
    await refresh()
    emit('published', res.release.version)
  } catch (e) {
    planError.value = detail(e)
  } finally {
    busy.value = false
  }
}

type Change = { ref: string, change: 'added' | 'removed' | 'changed', from?: string, to?: string }
const changes = computed<Change[]>(() => {
  if (!plan.value) return []
  const prev = new Map((latest.value?.atoms ?? []).map(a => [`${a.kind}:${a.name}`, a]))
  const out: Change[] = []
  for (const a of plan.value.release.atoms) {
    const key = `${a.kind}:${a.name}`
    const before = prev.get(key)
    if (!before) out.push({ ref: key, change: 'added', to: a.revision })
    else if (before.revision !== a.revision) out.push({ ref: key, change: 'changed', from: before.revision, to: a.revision })
    prev.delete(key)
  }
  for (const [key, a] of prev) out.push({ ref: key, change: 'removed', from: a.revision })
  return out
})

const short = (h?: string) => (h ?? '').slice(0, 12)
const when = (iso: string) => new Date(iso).toLocaleString()
const expanded = ref<string | null>(null)
</script>

<template>
  <div
    class="releases"
    data-action="artifact.package.releases"
  >
    <div class="releases__head">
      <div>
        <div class="releases__title">
          {{ t('releases.title') }}
        </div>
        <div class="releases__hint">
          {{ t('releases.hint') }}
        </div>
      </div>
      <UButton
        icon="i-lucide-package-plus"
        :label="t('releases.plan')"
        :loading="busy && !plan"
        data-action="release.plan"
        @click="planRelease"
      />
    </div>

    <UAlert
      v-if="planError"
      color="warning"
      variant="subtle"
      :title="t('releases.cannotPublish')"
      :description="planError"
      data-action="release.error"
    >
      <template
        v-if="draftsBlock"
        #actions
      >
        <UButton
          icon="i-lucide-badge-check"
          :label="t('releases.publishDrafts')"
          :loading="busy"
          data-action="release.publishDrafts"
          @click="publishDrafts"
        />
      </template>
    </UAlert>

    <div
      v-if="plan"
      class="releases__plan"
      data-action="release.plan.card"
    >
      <div class="releases__plan-head">
        <span>{{ plan.previous ? `${plan.previous} →` : t('releases.first') }}</span>
        <UInput
          v-model="version"
          size="sm"
          class="releases__version"
          data-action="release.version"
        />
        <UBadge
          v-if="plan.suggested_bump"
          :label="t('releases.suggested', { bump: plan.suggested_bump })"
          color="info"
          variant="subtle"
        />
      </div>
      <ul class="releases__changes">
        <li
          v-for="c in changes"
          :key="c.ref"
          :class="`releases__change releases__change--${c.change}`"
        >
          <span class="releases__mark">{{ c.change === 'added' ? '+' : c.change === 'removed' ? '−' : '~' }}</span>
          <code>{{ c.ref }}</code>
          <span class="releases__rev">{{ c.from ? short(c.from) : '' }}{{ c.from && c.to ? ' → ' : '' }}{{ c.to ? short(c.to) : '' }}</span>
        </li>
        <li
          v-if="!changes.length"
          class="releases__hint"
        >
          {{ t('releases.firstAtoms', { n: plan.release.atoms.length }) }}
        </li>
      </ul>
      <UTextarea
        v-model="notes"
        :rows="2"
        :placeholder="t('releases.notes')"
        data-action="release.notes"
      />
      <div class="releases__actions">
        <UButton
          variant="ghost"
          :label="t('actions.cancel')"
          @click="plan = null"
        />
        <UButton
          color="success"
          icon="i-lucide-rocket"
          :label="t('releases.publish', { version })"
          :loading="busy"
          data-action="release.publish"
          @click="publish"
        />
      </div>
    </div>

    <UAlert
      v-if="error"
      color="error"
      :description="detail(error)"
    />
    <div
      v-else-if="!pending && !releases.length"
      class="releases__empty"
    >
      {{ t('releases.empty') }}
    </div>
    <ul
      v-else
      class="releases__list"
    >
      <li
        v-for="r in releases"
        :key="r.version"
        class="releases__item"
        :data-release="r.version"
      >
        <button
          type="button"
          class="releases__row"
          @click="expanded = expanded === r.version ? null : r.version"
        >
          <span class="releases__ver">{{ r.version }}</span>
          <UBadge
            v-if="r === latest"
            label="latest"
            color="success"
            variant="subtle"
            size="sm"
          />
          <span class="releases__notes">{{ r.notes }}</span>
          <span class="releases__meta">{{ r.atoms.length }} {{ t('releases.atoms') }} · {{ r.actor || '—' }} · {{ when(r.created_at) }}</span>
          <code class="releases__digest">{{ short(r.digest) }}</code>
        </button>
        <ul
          v-if="expanded === r.version"
          class="releases__atoms"
        >
          <li
            v-for="a in r.atoms"
            :key="`${a.kind}:${a.name}`"
          >
            <code>{{ a.kind }}:{{ a.name }}</code>
            <span class="releases__rev">@{{ short(a.revision) }}</span>
            <span
              v-if="a.alias"
              class="releases__hint"
            >→ {{ a.alias }}</span>
          </li>
        </ul>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.releases { display: flex; flex-direction: column; gap: 12px; padding: 16px; }
.releases__head { display: flex; justify-content: space-between; align-items: flex-start; gap: 12px; }
.releases__title { font-weight: 600; font-size: 15px; }
.releases__hint { color: var(--ui-text-muted); font-size: 12px; }
.releases__plan { border: 1px solid var(--ui-border-accented); border-radius: 8px; padding: 12px; display: flex; flex-direction: column; gap: 10px; background: var(--ui-bg-elevated); }
.releases__plan-head { display: flex; align-items: center; gap: 8px; font-family: var(--font-mono, monospace); }
.releases__version { width: 110px; }
.releases__changes { list-style: none; margin: 0; padding: 0; max-height: 220px; overflow: auto; font-size: 12px; }
.releases__change { display: flex; gap: 8px; align-items: baseline; padding: 2px 0; }
.releases__change--added .releases__mark { color: var(--ui-success); }
.releases__change--removed .releases__mark { color: var(--ui-error); }
.releases__change--changed .releases__mark { color: var(--ui-warning); }
.releases__mark { width: 12px; font-weight: 700; }
.releases__rev { color: var(--ui-text-muted); font-family: var(--font-mono, monospace); }
.releases__actions { display: flex; justify-content: flex-end; gap: 8px; }
.releases__empty { color: var(--ui-text-muted); padding: 24px 0; text-align: center; }
.releases__list { list-style: none; margin: 0; padding: 0; border-top: 1px solid var(--ui-border); }
.releases__item { border-bottom: 1px solid var(--ui-border); }
.releases__row { display: flex; align-items: center; gap: 10px; width: 100%; padding: 10px 4px; text-align: left; }
.releases__row:hover { background: var(--ui-bg-elevated); }
.releases__ver { font-family: var(--font-mono, monospace); font-weight: 600; min-width: 64px; }
.releases__notes { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.releases__meta { color: var(--ui-text-muted); font-size: 12px; white-space: nowrap; }
.releases__digest { color: var(--ui-text-dimmed); font-size: 11px; }
.releases__atoms { list-style: none; margin: 0 0 8px 0; padding: 0 12px 8px 76px; font-size: 12px; display: grid; gap: 2px; }
</style>
