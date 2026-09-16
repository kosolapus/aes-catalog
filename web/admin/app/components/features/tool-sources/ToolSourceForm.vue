<script setup lang="ts">
import type { ToolSourceFormValue } from '~/composables/useToolSourceForm'

const props = defineProps<{
  modelValue: ToolSourceFormValue
  mode?: 'create' | 'edit'
}>()

const emit = defineEmits<{
  'update:modelValue': [value: ToolSourceFormValue]
}>()

const { t } = useI18n()

const kindOptions = [
  { label: 'MCP HTTP', value: 'TOOL_SOURCE_KIND_MCP_HTTP' },
  { label: 'MCP STDIO', value: 'TOOL_SOURCE_KIND_MCP_STDIO' },
  { label: 'Script', value: 'TOOL_SOURCE_KIND_SCRIPT' }
]

const form = computed({
  get: () => props.modelValue,
  set: v => emit('update:modelValue', v)
})

function patch(partial: Partial<ToolSourceFormValue>) {
  emit('update:modelValue', { ...props.modelValue, ...partial })
}
</script>

<template>
  <div class="tool-source-form">
    <UInput
      :model-value="form.name"
      :placeholder="t('toolSources.namePlaceholder')"
      :disabled="mode === 'edit'"
      @update:model-value="patch({ name: String($event) })"
    />
    <UInput
      v-if="mode !== 'edit'"
      :model-value="form.slug"
      :placeholder="t('toolSources.slugPlaceholder')"
      @update:model-value="patch({ slug: String($event) })"
    />
    <USelect
      :model-value="form.kind"
      :items="kindOptions"
      :disabled="mode === 'edit'"
      @update:model-value="patch({ kind: String($event) })"
    />

    <template v-if="form.kind === 'TOOL_SOURCE_KIND_MCP_HTTP'">
      <UInput
        :model-value="form.url"
        :placeholder="t('toolSources.urlPlaceholder')"
        @update:model-value="patch({ url: String($event) })"
      />
    </template>

    <template v-else-if="form.kind === 'TOOL_SOURCE_KIND_MCP_STDIO'">
      <UInput
        :model-value="form.command"
        :placeholder="t('toolSources.commandPlaceholder')"
        @update:model-value="patch({ command: String($event) })"
      />
      <UTextarea
        :model-value="form.argsText"
        :placeholder="t('toolSources.argsPlaceholder')"
        :rows="2"
        @update:model-value="patch({ argsText: String($event) })"
      />
    </template>

    <template v-else-if="form.kind === 'TOOL_SOURCE_KIND_SCRIPT'">
      <UTextarea
        :model-value="form.toolsJson"
        :placeholder="t('toolSources.toolsJsonPlaceholder')"
        :rows="6"
        class="tool-source-form__json"
        @update:model-value="patch({ toolsJson: String($event) })"
      />
    </template>
  </div>
</template>

<style scoped>
.tool-source-form {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.tool-source-form__json {
  font-family: ui-monospace, monospace;
  font-size: 0.8125rem;
}
</style>
