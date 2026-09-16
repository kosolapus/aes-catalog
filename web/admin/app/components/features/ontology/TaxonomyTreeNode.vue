<script setup lang="ts">
import type { TaxonomyNode } from './TaxonomyTree.vue'

defineProps<{
  node: TaxonomyNode
  depth: number
  selectedId?: string
  expanded: Record<string, boolean>
}>()

const emit = defineEmits<{
  toggle: [id: string]
  select: [node: { id: string, name: string, label: string, parentId: string }]
  edit: [node: { id: string, name: string, label: string, parentId: string }]
  delete: [node: { id: string, name: string }]
}>()

const { t } = useI18n()

function isOpen(node: TaxonomyNode, expanded: Record<string, boolean>) {
  return expanded[node.id] !== false
}
</script>

<template>
  <div
    class="taxonomy-node"
    :class="{ 'taxonomy-node--selected': selectedId === node.id }"
    :style="{ paddingLeft: `${depth * 1.25 + 0.75}rem` }"
  >
    <button
      v-if="node.children.length"
      type="button"
      class="taxonomy-node__toggle"
      data-action="ontology.domains.expand"
      :aria-label="isOpen(node, expanded) ? t('actions.collapse') : t('actions.expand')"
      @click="emit('toggle', node.id)"
    >
      <UIcon
        :name="isOpen(node, expanded) ? 'i-lucide-chevron-down' : 'i-lucide-chevron-right'"
        class="taxonomy-node__chevron"
      />
    </button>
    <span
      v-else
      class="taxonomy-node__spacer"
    />

    <button
      type="button"
      class="taxonomy-node__label"
      @click="emit('select', node)"
    >
      <UIcon
        name="i-lucide-folder"
        class="taxonomy-node__icon"
      />
      <span class="taxonomy-node__name">{{ node.label || node.name }}</span>
      <span class="taxonomy-node__id">{{ node.name }}</span>
    </button>

    <div class="taxonomy-node__actions">
      <UButton
        size="xs"
        variant="ghost"
        icon="i-lucide-pencil"
        :aria-label="t('actions.edit')"
        data-action="ontology.domains.edit"
        @click="emit('edit', node)"
      />
      <UButton
        size="xs"
        variant="ghost"
        color="error"
        icon="i-lucide-trash-2"
        :aria-label="t('actions.delete')"
        data-action="ontology.domains.delete"
        @click="emit('delete', { id: node.id, name: node.name })"
      />
    </div>
  </div>

  <ul
    v-if="node.children.length && isOpen(node, expanded)"
    class="taxonomy-node__children"
    role="group"
  >
    <li
      v-for="child in node.children"
      :key="child.id"
      role="treeitem"
    >
      <FeaturesOntologyTaxonomyTreeNode
        :node="child"
        :depth="depth + 1"
        :selected-id="selectedId"
        :expanded="expanded"
        @toggle="emit('toggle', $event)"
        @select="emit('select', $event)"
        @edit="emit('edit', $event)"
        @delete="emit('delete', $event)"
      />
    </li>
  </ul>
</template>

<style scoped>
.taxonomy-node {
  display: flex;
  align-items: center;
  gap: 0.25rem;
  min-height: 2.25rem;
  border-radius: 0.375rem;
}

.taxonomy-node--selected {
  background: color-mix(in srgb, var(--ui-color-primary-500) 10%, transparent);
}

.taxonomy-node__toggle,
.taxonomy-node__spacer {
  width: 1.25rem;
  flex-shrink: 0;
}

.taxonomy-node__toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: none;
  background: transparent;
  color: var(--ui-text-muted);
  cursor: pointer;
  padding: 0;
}

.taxonomy-node__chevron {
  width: 0.875rem;
  height: 0.875rem;
}

.taxonomy-node__label {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  min-width: 0;
  border: none;
  background: transparent;
  text-align: left;
  cursor: pointer;
  padding: 0.25rem 0;
}

.taxonomy-node__icon {
  width: 1rem;
  height: 1rem;
  color: var(--ui-color-primary-500);
  flex-shrink: 0;
}

.taxonomy-node__name {
  font-size: 0.875rem;
  font-weight: 500;
}

.taxonomy-node__id {
  font-size: 0.75rem;
  color: var(--ui-text-muted);
  font-family: ui-monospace, monospace;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.taxonomy-node__actions {
  display: flex;
  gap: 0.125rem;
  opacity: 0;
  transition: opacity 0.15s ease;
}

.taxonomy-node:hover .taxonomy-node__actions,
.taxonomy-node--selected .taxonomy-node__actions {
  opacity: 1;
}

.taxonomy-node__children {
  list-style: none;
  margin: 0;
  padding: 0;
}
</style>
