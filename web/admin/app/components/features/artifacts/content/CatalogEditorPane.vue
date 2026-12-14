<script setup lang="ts">
import {
  editorSurfaceForPath,
  joinMarkdownSource,
  splitMarkdownSource
} from '~/composables/catalogVirtualFs'

const props = withDefaults(defineProps<{
  modelValue: string
  language?: string
  path?: string
}>(), {
  language: 'plaintext'
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const { t } = useI18n()

const surface = computed(() => editorSurfaceForPath(props.path || '', props.language))

/**
 * Markdown files edit as source by default: the file text (front matter +
 * body) is the artefact that lands in the harness, so what is typed is what
 * ships. The rich editor is an alternative view of the same text.
 */
type MarkdownMode = 'source' | 'prose'
const markdownMode = useState<MarkdownMode>('catalog-editor-markdown-mode', () => 'source')
const showSource = computed(() => surface.value === 'code' || markdownMode.value === 'source')

const proseParts = computed(() => splitMarkdownSource(props.modelValue ?? ''))

const frontMatterText = computed({
  get: () => proseParts.value.frontMatterText ?? '',
  set: (yaml: string) => {
    emit('update:modelValue', joinMarkdownSource(yaml, proseParts.value.body))
  }
})

const proseBody = computed({
  get: () => proseParts.value.body,
  set: (body: string) => {
    emit('update:modelValue', joinMarkdownSource(proseParts.value.frontMatterText, body ?? ''))
  }
})

const codeText = computed({
  get: () => props.modelValue ?? '',
  set: (v: string) => emit('update:modelValue', v ?? '')
})

const hasFrontMatter = computed(() => proseParts.value.frontMatterText != null)

const codeRows = computed(() => {
  const lines = (props.modelValue ?? '').split('\n').length
  return Math.min(40, Math.max(20, lines + 2))
})
</script>

<template>
  <div
    class="catalog-editor"
    data-action="artifact.content.editor"
    :data-editor-surface="surface"
    :data-editor-mode="surface === 'prose' ? markdownMode : 'code'"
  >
    <div
      v-if="surface === 'prose'"
      class="catalog-editor__modes"
      role="tablist"
    >
      <button
        type="button"
        class="catalog-editor__mode"
        :class="{ 'catalog-editor__mode--active': markdownMode === 'source' }"
        role="tab"
        :aria-selected="markdownMode === 'source'"
        data-action="artifact.content.editor.source"
        @click="markdownMode = 'source'"
      >
        {{ t('artifacts.content.editorSource') }}
      </button>
      <button
        type="button"
        class="catalog-editor__mode"
        :class="{ 'catalog-editor__mode--active': markdownMode === 'prose' }"
        role="tab"
        :aria-selected="markdownMode === 'prose'"
        data-action="artifact.content.editor.prose"
        @click="markdownMode = 'prose'"
      >
        {{ t('artifacts.content.editorProse') }}
      </button>
    </div>
    <template v-if="surface === 'prose' && !showSource">
      <div
        v-if="hasFrontMatter"
        class="catalog-editor__fm"
      >
        <span class="catalog-editor__fm-label">frontmatter</span>
        <UTextarea
          :key="`${props.path || 'prose'}-fm`"
          v-model="frontMatterText"
          :rows="Math.min(8, Math.max(2, frontMatterText.split('\n').length))"
          autoresize
          class="catalog-editor__fm-input"
          data-action="artifact.content.frontmatter"
        />
      </div>
      <div class="catalog-editor__prose-wrap">
        <UEditor
          :key="`${props.path || 'prose'}-body`"
          v-model="proseBody"
          content-type="markdown"
          :placeholder="t('artifacts.content.editorPlaceholder')"
          class="catalog-editor__prose"
          :ui="{ base: 'min-h-[28rem] px-6 py-5 sm:px-10' }"
        />
      </div>
    </template>
    <UTextarea
      v-else
      :key="`${props.path || 'code'}-${surface}`"
      v-model="codeText"
      :rows="codeRows"
      autoresize
      spellcheck="false"
      class="catalog-editor__code"
      :data-action="surface === 'prose' ? 'artifact.content.editor.sourceText' : 'artifact.content.editor.codeText'"
      :placeholder="t('artifacts.content.codePlaceholder')"
    />
  </div>
</template>

<style scoped>
.catalog-editor {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 24rem;
  max-height: min(76vh, 48rem);
  overflow: auto;
  background: var(--ui-bg);
}

.catalog-editor__modes {
  display: flex;
  gap: 0.125rem;
  padding: 0.25rem 0.75rem 0;
  border-bottom: 1px solid color-mix(in oklab, var(--ui-border) 90%, transparent);
}

.catalog-editor__mode {
  appearance: none;
  border: 0;
  background: transparent;
  padding: 0.25rem 0.5rem 0.375rem;
  font-size: 0.6875rem;
  font-weight: 600;
  letter-spacing: 0.03em;
  text-transform: uppercase;
  color: var(--ui-text-dimmed);
  border-bottom: 2px solid transparent;
  margin-bottom: -1px;
  cursor: pointer;
}

.catalog-editor__mode--active {
  color: var(--ui-text);
  border-bottom-color: var(--ui-primary);
}

.catalog-editor__fm {
  display: grid;
  grid-template-columns: 5.5rem 1fr;
  gap: 0.5rem;
  align-items: start;
  padding: 0.5rem 0.875rem;
  border-bottom: 1px dashed color-mix(in oklab, var(--ui-border) 90%, transparent);
  background: color-mix(in oklab, var(--ui-bg-muted) 45%, var(--ui-bg));
}

.catalog-editor__fm-label {
  margin-top: 0.4rem;
  font-size: 0.625rem;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: lowercase;
  color: var(--ui-text-dimmed);
}

.catalog-editor__fm-input :deep(textarea) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 0.75rem;
  line-height: 1.45;
  border: 0 !important;
  box-shadow: none !important;
  background: transparent !important;
  padding: 0.25rem 0 !important;
  resize: vertical;
}

.catalog-editor__prose-wrap {
  flex: 1;
}

.catalog-editor__prose {
  min-height: 28rem;
}

.catalog-editor__prose :deep(.ProseMirror) {
  max-width: 68ch;
  font-size: 0.9375rem;
  line-height: 1.65;
  letter-spacing: -0.01em;
}

.catalog-editor__prose :deep(.ProseMirror h1) {
  font-size: 1.5rem;
  font-weight: 650;
  letter-spacing: -0.025em;
  line-height: 1.25;
  margin: 0 0 0.75rem;
}

.catalog-editor__prose :deep(.ProseMirror h2) {
  font-size: 1.125rem;
  font-weight: 600;
  letter-spacing: -0.02em;
  margin: 1.25rem 0 0.5rem;
}

.catalog-editor__prose :deep(.ProseMirror p) {
  margin: 0 0 0.75rem;
}

.catalog-editor__prose :deep(.ProseMirror code) {
  font-size: 0.85em;
  padding: 0.1em 0.3em;
  border-radius: 0.25rem;
  background: color-mix(in oklab, var(--ui-bg-muted) 80%, transparent);
}

.catalog-editor__code :deep(textarea) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 0.8125rem;
  line-height: 1.55;
  min-height: 24rem;
  border: 0 !important;
  box-shadow: none !important;
  border-radius: 0 !important;
  background: transparent !important;
  padding: 1rem 1.125rem !important;
}
</style>
