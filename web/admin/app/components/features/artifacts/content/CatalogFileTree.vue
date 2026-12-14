<script setup lang="ts">
import type { FileTreeItem } from '~/composables/catalogVirtualFs'

const props = defineProps<{
  items: FileTreeItem[]
  selectedPath?: string
  canAdd?: boolean
  kindLabel?: string
}>()

const emit = defineEmits<{
  select: [path: string]
  add: []
  remove: [path: string]
}>()

const { t } = useI18n()

const selected = computed({
  get() {
    return findItem(props.items, props.selectedPath)
  },
  set(item: FileTreeItem | undefined) {
    if (item?.path) emit('select', item.path)
  }
})

function findItem(items: FileTreeItem[], path?: string): FileTreeItem | undefined {
  if (!path) return undefined
  for (const item of items) {
    if (item.path === path) return item
    if (item.children?.length) {
      const found = findItem(item.children, path)
      if (found) return found
    }
  }
  return undefined
}

function onSelect(_e: unknown, item: FileTreeItem) {
  if (item.path) emit('select', item.path)
}

function removeSelected() {
  if (props.selectedPath) emit('remove', props.selectedPath)
}
</script>

<template>
  <div
    class="catalog-tree"
    data-action="artifact.content.tree"
  >
    <div
      v-if="kindLabel || canAdd"
      class="catalog-tree__toolbar"
    >
      <span
        v-if="kindLabel"
        class="catalog-tree__kind"
      >{{ kindLabel }}</span>
      <div class="catalog-tree__actions">
        <UButton
          v-if="canAdd"
          size="xs"
          variant="ghost"
          color="neutral"
          icon="i-lucide-file-plus"
          :aria-label="t('artifacts.content.addFile')"
          data-action="artifact.content.addFile"
          @click="emit('add')"
        />
        <UButton
          v-if="canAdd && selectedPath && selectedPath !== 'SKILL.md'"
          size="xs"
          variant="ghost"
          color="error"
          icon="i-lucide-trash-2"
          data-action="artifact.content.removeFile"
          @click="removeSelected"
        />
      </div>
    </div>
    <div class="catalog-tree__body">
      <UTree
        v-model="selected"
        :items="items"
        :get-key="(item) => item.path || item.label"
        color="primary"
        size="sm"
        @select="onSelect"
      />
    </div>
  </div>
</template>

<style scoped>
.catalog-tree {
  display: flex;
  flex-direction: column;
  min-height: 100%;
  background: color-mix(in oklab, var(--ui-bg-muted) 55%, var(--ui-bg));
}

.catalog-tree__toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.25rem;
  min-height: 2rem;
  padding: 0 0.375rem 0 0.625rem;
  border-bottom: 1px solid var(--ui-border);
}

.catalog-tree__kind {
  font-size: 0.6875rem;
  font-weight: 600;
  color: var(--ui-text-dimmed);
  text-transform: lowercase;
}

.catalog-tree__actions {
  display: flex;
  gap: 0;
}

.catalog-tree__body {
  flex: 1;
  padding: 0.375rem 0.25rem 0.75rem;
  overflow: auto;
}
</style>
