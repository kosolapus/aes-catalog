<script setup lang="ts">
const props = defineProps<{
  metrics: Record<string, unknown> | null | undefined
}>()

const { t } = useI18n()

const rows = computed(() => {
  const m = props.metrics ?? {}
  const calls = m.usageCount ?? m.usage_count ?? 0
  const successRate = m.successRate ?? m.success_rate
  const avgLatency = m.avgLatencyMs ?? m.avg_latency_ms ?? 0
  const errorRate
    = typeof successRate === 'number' ? Math.max(0, 1 - successRate) : null

  return [
    { label: t('artifacts.metrics.calls'), value: String(calls) },
    {
      label: t('artifacts.metrics.successRate'),
      value: typeof successRate === 'number' ? `${(successRate * 100).toFixed(1)}%` : '—'
    },
    {
      label: t('artifacts.metrics.avgLatency'),
      value: typeof avgLatency === 'number' ? `${Math.round(Number(avgLatency))} ms` : '—'
    },
    {
      label: t('artifacts.metrics.errorRate'),
      value: errorRate != null ? `${(errorRate * 100).toFixed(1)}%` : '—'
    }
  ]
})

const hasData = computed(() => props.metrics && Object.keys(props.metrics).length > 0)
</script>

<template>
  <div class="metrics-panel">
    <dl
      v-if="hasData"
      class="metrics-panel__grid"
    >
      <div
        v-for="row in rows"
        :key="row.label"
        class="metrics-panel__cell"
      >
        <dt>{{ row.label }}</dt>
        <dd>{{ row.value }}</dd>
      </div>
    </dl>
  </div>
</template>

<style scoped>
.metrics-panel__grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 1rem;
}

@media (min-width: 640px) {
  .metrics-panel__grid {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}

.metrics-panel__cell {
  padding: 1rem;
  border-radius: 0.75rem;
  border: 1px solid var(--ui-border);
  background: var(--ui-bg-elevated);
}

.metrics-panel__cell dt {
  font-size: 0.75rem;
  color: var(--ui-text-muted);
}

.metrics-panel__cell dd {
  margin-top: 0.375rem;
  font-size: 1.375rem;
  font-weight: 600;
  letter-spacing: -0.02em;
}
</style>
