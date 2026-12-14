<script setup lang="ts">
/** Contract (requires / provides / applies) and content-addressed revisions of an atom. */
type Revision = { revision: string, parent?: string, label?: string, author?: string, published?: boolean, current?: boolean, created_at?: string }
type Contract = { requires?: string[], provides?: string[], conflicts_with?: string[], applies_when?: { stack?: string[] }, inferred?: string[] }

const props = defineProps<{ kind: string, name: string }>()
const { t } = useI18n()
const api = useAesApi()

const { data } = await useAsyncData(
  () => `atom-revisions-${props.kind}-${props.name}`,
  () => (api.atomRevisions(props.kind, props.name) as Promise<{ revisions?: Revision[], contract?: Contract }>).catch(() => null),
  { watch: [() => props.kind, () => props.name] }
)
const contract = computed<Contract>(() => data.value?.contract ?? {})
const inferred = computed(() => new Set(contract.value.inferred ?? []))
const rows = computed(() => [
  { key: 'requires', label: t('contract.requires'), items: contract.value.requires ?? [] },
  { key: 'provides', label: t('contract.provides'), items: contract.value.provides ?? [] },
  { key: 'conflicts', label: t('contract.conflicts'), items: contract.value.conflicts_with ?? [] },
  { key: 'stack', label: t('contract.stack'), items: contract.value.applies_when?.stack ?? [] }
].filter(r => r.items.length))
const revisions = computed(() => (data.value?.revisions ?? []).slice(0, 8))
/** A revision whose parent is simply the next row is a linear history; show the parent only when it branches. */
function isPrevious(r: Revision) {
  const list = revisions.value
  const i = list.indexOf(r)
  return i >= 0 && list[i + 1]?.revision === r.parent
}
</script>

<template>
  <div
    class="atom-registry"
    data-action="artifact.registry"
  >
    <div
      v-if="rows.length"
      class="atom-registry__contract"
      data-action="artifact.contract"
    >
      <div
        v-for="row in rows"
        :key="row.key"
        class="atom-registry__row"
      >
        <span class="atom-registry__key">{{ row.label }}</span>
        <span class="atom-registry__chips">
          <UBadge
            v-for="item in row.items"
            :key="item"
            :label="item"
            :color="inferred.has(item) ? 'neutral' : row.key === 'provides' ? 'success' : row.key === 'conflicts' ? 'error' : 'info'"
            :variant="inferred.has(item) ? 'outline' : 'subtle'"
            size="sm"
            :title="inferred.has(item) ? t('contract.inferred') : ''"
          />
        </span>
      </div>
    </div>
    <div
      v-else
      class="atom-registry__empty"
    >
      {{ t('contract.none') }}
    </div>
    <ul class="atom-registry__revs">
      <li
        v-for="r in revisions"
        :key="r.revision"
        :class="{ 'is-current': r.current }"
      >
        <code>{{ r.revision.slice(0, 12) }}</code>
        <UBadge
          v-if="r.published"
          label="published"
          color="success"
          variant="subtle"
          size="sm"
        />
        <UBadge
          v-else-if="r.current"
          label="draft"
          color="neutral"
          variant="subtle"
          size="sm"
        />
        <span
          v-if="r.parent && !isPrevious(r)"
          class="atom-registry__parent"
          :title="r.parent"
        >↳ {{ r.parent.slice(0, 7) }}</span>
        <span class="atom-registry__who">{{ r.author || '' }}</span>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.atom-registry { display: flex; flex-direction: column; gap: 8px; font-size: 12px; }
.atom-registry__row { display: flex; gap: 8px; align-items: flex-start; }
.atom-registry__key { color: var(--ui-text-muted); min-width: 72px; padding-top: 2px; }
.atom-registry__chips { display: flex; flex-wrap: wrap; gap: 4px; }
.atom-registry__empty { color: var(--ui-text-muted); }
.atom-registry__revs { list-style: none; margin: 0; padding: 0; display: grid; gap: 3px; }
.atom-registry__revs li { display: flex; gap: 6px; align-items: center; }
.atom-registry__revs li.is-current code { font-weight: 600; }
.atom-registry__parent { color: var(--ui-warning); font-family: var(--font-mono, monospace); }
.atom-registry__who { color: var(--ui-text-dimmed); margin-left: auto; }
</style>
