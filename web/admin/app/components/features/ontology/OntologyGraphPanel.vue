<script setup lang="ts">
import type { GraphEdge, GraphNode } from '~/components/features/ontology/OntologyGraph.vue'

const { t } = useI18n()
const { formatEnum } = useFormatEnum()
const api = useAesApi()

const selectedId = ref<string>()

const { data, error, pending, refresh } = await useAsyncData('ontology-graph', () => api.ontologyGraph(), {
  server: false
})

const kindOrder = [
  'ENTITY_KIND_DSL_TOOL',
  'ENTITY_KIND_SKILL',
  'ENTITY_KIND_ROUTINE',
  'ENTITY_KIND_REFLEX'
]

const graph = computed(() => {
  const rawNodes = (data.value as { nodes?: Array<Record<string, unknown>> })?.nodes ?? []
  const rawEdges = (data.value as { edges?: Array<Record<string, unknown>> })?.edges ?? []

  const grouped = new Map<string, Array<{ id: string, name: string, kind: string }>>()
  for (const kind of kindOrder) grouped.set(kind, [])

  for (const node of rawNodes) {
    const kind = String(node.kind ?? '')
    const bucket = grouped.get(kind) ?? []
    bucket.push({
      id: String(node.id),
      name: String(node.name ?? ''),
      kind
    })
    grouped.set(kind, bucket)
  }

  const nodes: GraphNode[] = []
  const rowHeight = 120
  const colWidth = 180
  const colsPerRow = 5
  let row = 0
  for (const kind of kindOrder) {
    const items = (grouped.get(kind) ?? []).sort((a, b) => a.name.localeCompare(b.name))
    if (!items.length) continue
    items.forEach((item, index) => {
      nodes.push({
        ...item,
        x: 120 + (index % colsPerRow) * colWidth,
        y: 80 + row * rowHeight + Math.floor(index / colsPerRow) * rowHeight
      })
    })
    row += Math.ceil(items.length / colsPerRow)
  }

  const orphanKind = [...grouped.entries()].filter(([kind]) => !kindOrder.includes(kind))
  for (const [, items] of orphanKind) {
    items.forEach((item, index) => {
      nodes.push({
        ...item,
        x: 120 + (index % colsPerRow) * colWidth,
        y: 80 + row * rowHeight + Math.floor(index / colsPerRow) * rowHeight
      })
    })
    row += Math.ceil(items.length / colsPerRow)
  }

  const edges: GraphEdge[] = rawEdges.map(edge => ({
    id: String(edge.id),
    fromId: String(edge.fromEntityId ?? edge.from_entity_id ?? ''),
    toId: String(edge.toEntityId ?? edge.to_entity_id ?? ''),
    type: String(edge.type ?? '')
  }))

  return { nodes, edges }
})

const selectedNode = computed(() => graph.value.nodes.find(n => n.id === selectedId.value))

const selectedEdges = computed(() =>
  graph.value.edges.filter(e => e.fromId === selectedId.value || e.toId === selectedId.value)
)

function edgeLabel(type: string) {
  return formatEnum(type, 'RELATION_TYPE_')
}

function nodeName(id: string) {
  return graph.value.nodes.find(n => n.id === id)?.name ?? id
}
</script>

<template>
  <div class="ontology-graph-panel">
    <FeaturesShellPageToolbar>
      <template #actions>
        <UButton
          icon="i-lucide-refresh-cw"
          :label="t('actions.refresh')"
          size="sm"
          variant="outline"
          :loading="pending"
          data-action="ontology.graph.refresh"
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

    <template v-else-if="pending && graph.nodes.length === 0">
      <div class="ontology-graph-panel__skeleton">
        <USkeleton class="h-64 w-full" />
      </div>
    </template>

    <div
      v-else-if="graph.nodes.length === 0"
      class="ontology-graph-panel__empty"
    >
      <p class="ontology-graph-panel__empty-title">
        {{ t('ontology.graphEmpty') }}
      </p>
      <p class="ontology-graph-panel__empty-hint">
        {{ t('ontology.graphEmptyHint') }}
      </p>
    </div>

    <template v-else>
      <FeaturesOntologyGraph
        :nodes="graph.nodes"
        :edges="graph.edges"
        :selected-id="selectedId"
        @select="(node: GraphNode) => { selectedId = node.id }"
      />

      <UCard
        v-if="selectedNode"
        class="ontology-graph-panel__detail"
      >
        <dl class="ontology-graph-panel__meta">
          <div>
            <dt>{{ t('columns.name') }}</dt>
            <dd>{{ selectedNode.name }}</dd>
          </div>
          <div>
            <dt>{{ t('columns.type') }}</dt>
            <dd>{{ formatEnum(selectedNode.kind, 'ENTITY_KIND_') }}</dd>
          </div>
        </dl>
        <ul
          v-if="selectedEdges.length"
          class="ontology-graph-panel__edges"
        >
          <li
            v-for="edge in selectedEdges"
            :key="edge.id"
          >
            <UBadge
              size="xs"
              :label="edgeLabel(edge.type)"
            />
            <span v-if="edge.fromId === selectedId">
              → {{ nodeName(edge.toId) }}
            </span>
            <span v-else>
              ← {{ nodeName(edge.fromId) }}
            </span>
          </li>
        </ul>
      </UCard>
    </template>
  </div>
</template>

<style scoped>
.ontology-graph-panel {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.ontology-graph-panel__detail {
  max-width: 28rem;
}

.ontology-graph-panel__meta {
  display: grid;
  gap: 0.5rem;
}

.ontology-graph-panel__meta dt {
  font-size: 0.6875rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--ui-text-muted);
}

.ontology-graph-panel__meta dd {
  font-weight: 500;
}

.ontology-graph-panel__edges {
  list-style: none;
  padding: 0;
  margin: 0.75rem 0 0;
  display: flex;
  flex-direction: column;
  gap: 0.375rem;
  font-size: 0.8125rem;
}

.ontology-graph-panel__edges li {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.ontology-graph-panel__empty {
  padding: 2rem 1rem;
  text-align: center;
  color: var(--ui-text-muted);
}

.ontology-graph-panel__empty-title {
  font-weight: 600;
  color: var(--ui-text-highlighted);
  margin: 0 0 0.375rem;
}

.ontology-graph-panel__empty-hint {
  margin: 0;
  font-size: 0.875rem;
}

.ontology-graph-panel__skeleton {
  padding: 0.25rem 0;
}
</style>
