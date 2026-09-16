<script setup lang="ts">
export type GraphNode = {
  id: string
  name: string
  kind: string
  x: number
  y: number
}

export type GraphEdge = {
  id: string
  fromId: string
  toId: string
  type: string
}

const props = defineProps<{
  nodes: GraphNode[]
  edges: GraphEdge[]
  selectedId?: string
}>()

const emit = defineEmits<{
  select: [node: GraphNode]
}>()

const { formatEnum } = useFormatEnum()

const edgeColor: Record<string, string> = {
  RELATION_TYPE_REQUIRES: '#f59e0b',
  RELATION_TYPE_COMPOSED_OF: '#10b981',
  RELATION_TYPE_EVOLVES_TO: '#6366f1'
}

const positionedEdges = computed(() =>
  props.edges
    .map((edge) => {
      const from = props.nodes.find(n => n.id === edge.fromId)
      const to = props.nodes.find(n => n.id === edge.toId)
      if (!from || !to) return null
      return { ...edge, from, to }
    })
    .filter(Boolean) as Array<GraphEdge & { from: GraphNode, to: GraphNode }>
)

function nodeFill(kind: string) {
  switch (kind) {
    case 'ENTITY_KIND_DSL_TOOL':
      return '#dbeafe'
    case 'ENTITY_KIND_SKILL':
      return '#d1fae5'
    case 'ENTITY_KIND_ROUTINE':
      return '#fef3c7'
    case 'ENTITY_KIND_REFLEX':
      return '#ede9fe'
    default:
      return '#f4f4f5'
  }
}

function nodeLabel(node: GraphNode) {
  return formatEnum(node.kind, 'ENTITY_KIND_')
}

const viewBox = computed(() => {
  if (!props.nodes.length) {
    return '0 0 960 560'
  }
  const pad = 96
  const xs = props.nodes.map(n => n.x)
  const ys = props.nodes.map(n => n.y)
  const minX = Math.min(...xs) - pad
  const minY = Math.min(...ys) - pad
  const maxX = Math.max(...xs) + pad
  const maxY = Math.max(...ys) + pad
  return `${minX} ${minY} ${maxX - minX} ${maxY - minY}`
})
</script>

<template>
  <div class="ontology-graph">
    <svg
      class="ontology-graph__canvas"
      :viewBox="viewBox"
      role="img"
      aria-label="Ontology graph"
    >
      <defs>
        <marker
          id="arrow-requires"
          markerWidth="8"
          markerHeight="8"
          refX="7"
          refY="3"
          orient="auto"
        >
          <path
            d="M0,0 L7,3 L0,6"
            fill="#f59e0b"
          />
        </marker>
        <marker
          id="arrow-composed"
          markerWidth="8"
          markerHeight="8"
          refX="7"
          refY="3"
          orient="auto"
        >
          <path
            d="M0,0 L7,3 L0,6"
            fill="#10b981"
          />
        </marker>
        <marker
          id="arrow-evolves"
          markerWidth="8"
          markerHeight="8"
          refX="7"
          refY="3"
          orient="auto"
        >
          <path
            d="M0,0 L7,3 L0,6"
            fill="#6366f1"
          />
        </marker>
      </defs>

      <g class="ontology-graph__edges">
        <line
          v-for="edge in positionedEdges"
          :key="edge.id"
          :x1="edge.from.x"
          :y1="edge.from.y"
          :x2="edge.to.x"
          :y2="edge.to.y"
          :stroke="edgeColor[edge.type] ?? '#a1a1aa'"
          stroke-width="1.5"
          :marker-end="edge.type === 'RELATION_TYPE_REQUIRES'
            ? 'url(#arrow-requires)'
            : edge.type === 'RELATION_TYPE_COMPOSED_OF'
              ? 'url(#arrow-composed)'
              : 'url(#arrow-evolves)'"
        />
      </g>

      <g class="ontology-graph__nodes">
        <g
          v-for="node in nodes"
          :key="node.id"
          class="ontology-graph__node"
          :class="{ 'ontology-graph__node--selected': selectedId === node.id }"
          @click="emit('select', node)"
        >
          <rect
            :x="node.x - 72"
            :y="node.y - 22"
            width="144"
            height="44"
            rx="10"
            :fill="nodeFill(node.kind)"
            stroke="currentColor"
            stroke-width="1"
          />
          <text
            :x="node.x"
            :y="node.y - 4"
            text-anchor="middle"
            class="ontology-graph__node-name"
          >
            {{ node.name.length > 18 ? `${node.name.slice(0, 16)}…` : node.name }}
          </text>
          <text
            :x="node.x"
            :y="node.y + 12"
            text-anchor="middle"
            class="ontology-graph__node-kind"
          >
            {{ nodeLabel(node) }}
          </text>
        </g>
      </g>
    </svg>
  </div>
</template>

<style scoped>
.ontology-graph {
  overflow: auto;
  border-radius: 0.75rem;
  border: 1px solid var(--ui-border);
  background: var(--ui-bg-elevated);
}

.ontology-graph__canvas {
  width: 100%;
  min-width: 48rem;
  min-height: 20rem;
  height: auto;
  display: block;
  color: var(--ui-border-accented);
}

.ontology-graph__node {
  cursor: pointer;
}

.ontology-graph__node--selected rect {
  stroke: var(--ui-color-primary-500);
  stroke-width: 2;
}

.ontology-graph__node-name {
  font-size: 11px;
  font-weight: 600;
  fill: var(--ui-text-highlighted, #18181b);
}

.ontology-graph__node-kind {
  font-size: 9px;
  fill: var(--ui-text-muted, #71717a);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
</style>
