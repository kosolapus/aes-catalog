<script setup lang="ts">
type PinRow = {
  kind: string
  id: string
  version: string
  raw: string
}

const props = defineProps<{
  content?: Record<string, unknown> | null
}>()

const { t } = useI18n()

const pins = computed<PinRow[]>(() => {
  const raw = props.content?.pins
  if (!Array.isArray(raw)) return []
  return raw.map((p) => {
    if (typeof p === 'string') {
      const [kindRest = '', version = ''] = p.split('@')
      const [kind = '', id = ''] = kindRest.split(':')
      return { kind, id, version, raw: p }
    }
    if (p && typeof p === 'object') {
      const obj = p as Record<string, unknown>
      const kind = String(obj.kind ?? '')
      const id = String(obj.id ?? '')
      const version = String(obj.version ?? '')
      const rawPin = version ? `${kind}:${id}@${version}` : `${kind}:${id}`
      return { kind, id, version, raw: rawPin }
    }
    return { kind: '', id: '', version: '', raw: String(p) }
  }).filter(p => p.kind && p.id)
})

const changelog = computed(() => String(props.content?.changelog ?? ''))
</script>

<template>
  <div
    class="package-pins"
    data-action="artifact.package.pins"
  >
    <p
      v-if="changelog"
      class="package-pins__changelog"
    >
      {{ changelog }}
    </p>
    <p class="package-pins__count">
      {{ t('artifacts.package.pinCount', { n: pins.length }) }}
    </p>
    <ul
      v-if="pins.length"
      class="package-pins__list"
    >
      <li
        v-for="pin in pins"
        :key="pin.raw"
        class="package-pins__item"
      >
        <UBadge
          :label="pin.kind"
          color="neutral"
          variant="subtle"
        />
        <span class="package-pins__id">{{ pin.id }}</span>
        <span
          v-if="pin.version"
          class="package-pins__ver"
        >@{{ pin.version }}</span>
      </li>
    </ul>
    <FeaturesSharedEmptyState v-else />
    <p
      v-if="!pins.length"
      class="package-pins__count"
    >
      {{ t('artifacts.package.noPins') }}
    </p>
  </div>
</template>

<style scoped>
.package-pins {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.package-pins__changelog,
.package-pins__count {
  margin: 0;
  color: var(--ui-text-muted);
  font-size: 0.875rem;
}

.package-pins__list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.375rem;
}

.package-pins__item {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
  padding: 0.375rem 0.5rem;
  border: 1px solid var(--ui-border);
  border-radius: 0.375rem;
}

.package-pins__id {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.8125rem;
}

.package-pins__ver {
  color: var(--ui-text-muted);
  font-size: 0.75rem;
}
</style>
