<script setup lang="ts">
export type TaxonomyNode = {
  id: string
  name: string
  label: string
  parentId: string
  children: TaxonomyNode[]
}

const props = defineProps<{
  domains: Array<{ id: string, name: string, label: string, parentId: string }>
  selectedId?: string
}>()

const emit = defineEmits<{
  select: [node: { id: string, name: string, label: string, parentId: string }]
  edit: [node: { id: string, name: string, label: string, parentId: string }]
  delete: [node: { id: string, name: string }]
}>()

const { t } = useI18n()

const tree = computed<TaxonomyNode[]>(() => buildTree(props.domains))

const expanded = ref<Record<string, boolean>>({})

watch(
  () => props.domains,
  (list) => {
    for (const d of list) {
      if (d.parentId) expanded.value[d.parentId] = true
    }
  },
  { immediate: true }
)

function buildTree(domains: typeof props.domains): TaxonomyNode[] {
  const byParent = new Map<string, typeof domains>()
  for (const d of domains) {
    const key = d.parentId || ''
    const bucket = byParent.get(key) ?? []
    bucket.push(d)
    byParent.set(key, bucket)
  }
  const walk = (parentId: string): TaxonomyNode[] =>
    (byParent.get(parentId) ?? [])
      .sort((a, b) => a.name.localeCompare(b.name))
      .map(d => ({
        ...d,
        children: walk(d.id)
      }))
  return walk('')
}

function toggle(id: string) {
  expanded.value[id] = !expanded.value[id]
}

function isOpen(node: TaxonomyNode) {
  return expanded.value[node.id] !== false
}
</script>

<template>
  <ul
    v-if="tree.length"
    class="taxonomy-tree"
    role="tree"
  >
    <li
      v-for="node in tree"
      :key="node.id"
      class="taxonomy-tree__branch"
      role="treeitem"
      :aria-expanded="node.children.length ? isOpen(node) : undefined"
    >
      <FeaturesOntologyTaxonomyTreeNode
        :node="node"
        :depth="0"
        :selected-id="selectedId"
        :expanded="expanded"
        @toggle="toggle"
        @select="emit('select', $event)"
        @edit="emit('edit', $event)"
        @delete="emit('delete', $event)"
      />
    </li>
  </ul>
  <FeaturesSharedEmptyState
    v-else
    icon="i-lucide-folder-tree"
  />
</template>

<style scoped>
.taxonomy-tree {
  list-style: none;
  margin: 0;
  padding: 0.5rem 0;
}

.taxonomy-tree__branch {
  margin: 0;
}
</style>
