<script setup lang="ts">
import {
  canAddScript,
  contentToFiles,
  defaultActivePath,
  detectCatalogKind,
  filesToContent,
  filesToTreeItems,
  languageForPath,
  suggestScriptPath,
  type CatalogKind,
  type VirtualFiles
} from '~/composables/catalogVirtualFs'

const props = defineProps<{
  contentText: string
  description: string
  parseError: string
  busy?: boolean
  artifactType?: string
  /** When set by parent tabs, locks editor surface. */
  embeddedSurface?: 'source' | 'raw' | null
  showSurfaceToggle?: boolean
  hideActions?: boolean
}>()

const emit = defineEmits<{
  'update:contentText': [value: string]
  'update:description': [value: string]
  'save': []
  'reset': []
}>()

const { t } = useI18n()

const showToggle = computed(() => props.showSurfaceToggle !== false && props.embeddedSurface == null)

/** Primary = source files; raw JSON is advanced escape hatch only. */
const surfaceInternal = ref<'source' | 'raw'>('source')
const surface = computed({
  get: () => props.embeddedSurface ?? surfaceInternal.value,
  set: (v: 'source' | 'raw') => {
    surfaceInternal.value = v
  }
})

watch(() => props.embeddedSurface, (v) => {
  if (v) surfaceInternal.value = v
})
const files = ref<VirtualFiles>({})
const activePath = ref('content.json')
const kind = ref<CatalogKind>('unknown')
const vfsError = ref('')
const syncing = ref(false)
const advancedOpen = ref(false)
let lastEmitted = ''

const treeItems = computed(() => filesToTreeItems(files.value))
const activeText = computed({
  get: () => files.value[activePath.value] ?? '',
  set: (v: string) => {
    files.value = { ...files.value, [activePath.value]: v }
    pushFilesToParent()
  }
})
const activeLanguage = computed(() => languageForPath(activePath.value))

function parseContentObject(): Record<string, unknown> {
  const parsed = JSON.parse(props.contentText || '{}') as unknown
  if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) {
    throw new Error('Expected a JSON object')
  }
  return parsed as Record<string, unknown>
}

function hydrateFromText() {
  try {
    const content = parseContentObject()
    kind.value = detectCatalogKind(content, props.artifactType)
    files.value = contentToFiles(content, kind.value)
    if (!(activePath.value in files.value)) {
      activePath.value = defaultActivePath(kind.value, files.value)
    }
    vfsError.value = ''
  } catch (e) {
    vfsError.value = e instanceof Error ? e.message : String(e)
    surface.value = 'raw'
    advancedOpen.value = true
  }
}

function pushFilesToParent() {
  try {
    const previous = parseContentObject()
    const next = filesToContent(files.value, kind.value, previous)
    const text = JSON.stringify(next, null, 2)
    lastEmitted = text
    syncing.value = true
    emit('update:contentText', text)
    vfsError.value = ''
    nextTick(() => {
      syncing.value = false
    })
  } catch (e) {
    vfsError.value = e instanceof Error ? e.message : String(e)
  }
}

watch(() => [props.contentText, props.artifactType] as const, () => {
  if (syncing.value) return
  if (props.contentText === lastEmitted) return
  hydrateFromText()
}, { immediate: true })

function selectPath(path: string) {
  activePath.value = path
  surface.value = 'source'
}

function addFile() {
  const name = window.prompt(t('artifacts.content.addFilePrompt'), 'scripts/helper.sh')
  if (!name) return
  const path = suggestScriptPath(files.value, name)
  files.value = { ...files.value, [path]: '' }
  activePath.value = path
  surface.value = 'source'
  pushFilesToParent()
}

function removeFile(path: string) {
  if (path === 'SKILL.md' || path === 'RULE.mdc' || path === 'PROMPT.md' || path === 'tool.json' || path === 'package.json' || path === 'change.json' || path === 'content.json') {
    return
  }
  files.value = Object.fromEntries(Object.entries(files.value).filter(([p]) => p !== path))
  if (activePath.value === path) {
    activePath.value = defaultActivePath(kind.value, files.value)
  }
  pushFilesToParent()
}

function showSource() {
  surface.value = 'source'
  hydrateFromText()
}

function showRaw() {
  surface.value = 'raw'
  advancedOpen.value = true
}

const saveDisabled = computed(() => Boolean(props.parseError || vfsError.value))

function onRawInput(event: Event) {
  emit('update:contentText', (event.target as HTMLTextAreaElement).value)
}

const typedContent = computed<Record<string, unknown>>(() => {
  try {
    return parseContentObject()
  } catch {
    return {}
  }
})

/**
 * Structured kinds (mcp/dsl tool, openspec_change) edit through typed forms.
 * A `script` tool is source first: its `tools/<file>` is what the bundle
 * ships, so it goes through the file tree like a skill.
 */
const typedForm = computed(() => {
  if (kind.value === 'openspec_change') return true
  if (kind.value !== 'tool') return false
  return !(typedContent.value.backend === 'script' && typeof typedContent.value.script_file === 'string' && typedContent.value.script_file !== '')
})

function onTypedUpdate(next: Record<string, unknown>) {
  const text = JSON.stringify(next, null, 2)
  lastEmitted = text
  syncing.value = true
  emit('update:contentText', text)
  // The form may have just turned an mcp tool into a script tool: keep the
  // file tree in step so the switch to source editing shows `tools/<file>`.
  files.value = contentToFiles(next, kind.value)
  if (!(activePath.value in files.value)) {
    activePath.value = defaultActivePath(kind.value, files.value)
  }
  nextTick(() => {
    syncing.value = false
  })
}

function onTypedError(message: string) {
  vfsError.value = message
}
</script>

<template>
  <div
    class="artifact-content"
    data-action="artifact.tab.content"
  >
    <div
      v-if="showToggle || (!hideActions && kind !== 'unknown')"
      class="artifact-content__toolbar"
    >
      <div class="artifact-content__modes">
        <template v-if="showToggle">
          <UButton
            size="xs"
            :variant="surface === 'source' ? 'solid' : 'ghost'"
            :label="t('artifacts.content.modeSource')"
            data-action="artifact.content.mode.files"
            @click="showSource"
          />
          <UButton
            size="xs"
            :variant="surface === 'raw' ? 'solid' : 'ghost'"
            :label="t('artifacts.content.modeRaw')"
            data-action="artifact.content.mode.raw"
            @click="showRaw"
          />
        </template>
        <span
          v-if="!hideActions && kind !== 'unknown'"
          class="artifact-content__kind"
        >{{ kind }}</span>
      </div>
      <div
        v-if="!hideActions"
        class="artifact-content__actions"
      >
        <UButton
          size="sm"
          :label="t('actions.save')"
          :loading="props.busy"
          :disabled="saveDisabled"
          data-action="artifact.content.save"
          @click="emit('save')"
        />
        <UButton
          size="sm"
          variant="ghost"
          :label="t('artifacts.content.reset')"
          :disabled="props.busy"
          data-action="artifact.content.reset"
          @click="emit('reset')"
        />
      </div>
    </div>

    <div
      v-if="surface === 'source' && typedForm"
      class="artifact-content__typed"
    >
      <FeaturesArtifactsContentToolContentForm
        v-if="kind === 'tool'"
        :content="typedContent"
        @update:content="onTypedUpdate"
        @error="onTypedError"
      />
      <FeaturesArtifactsContentOpenSpecChangeForm
        v-else
        :content="typedContent"
        @update:content="onTypedUpdate"
      />
    </div>

    <div
      v-else-if="surface === 'source'"
      class="artifact-content__vfs"
    >
      <FeaturesArtifactsContentCatalogFileTree
        :items="treeItems"
        :selected-path="activePath"
        :can-add="canAddScript(kind)"
        :kind-label="kind !== 'unknown' ? kind : ''"
        @select="selectPath"
        @add="addFile"
        @remove="removeFile"
      />
      <div class="artifact-content__pane">
        <div class="artifact-content__pathbar">
          <span class="artifact-content__path">{{ activePath }}</span>
          <span class="artifact-content__lang">{{ activeLanguage }}</span>
        </div>
        <ClientOnly>
          <FeaturesArtifactsContentCatalogEditorPane
            v-model="activeText"
            :language="activeLanguage"
            :path="activePath"
          />
          <template #fallback>
            <div
              data-action="artifact.content.editor"
              class="artifact-content__fallback"
            >
              <UTextarea
                v-model="activeText"
                :rows="18"
                class="artifact-content__mono"
              />
            </div>
          </template>
        </ClientOnly>
      </div>
    </div>

    <div
      v-else
      class="artifact-content__raw"
      data-action="artifact.content.editor"
    >
      <div class="artifact-content__pathbar">
        <span class="artifact-content__path">content.json</span>
        <span class="artifact-content__lang">json</span>
      </div>
      <div class="artifact-content__raw-body">
        <textarea
          class="artifact-content__raw-textarea"
          :value="props.contentText"
          spellcheck="false"
          wrap="off"
          :placeholder="t('artifacts.content.json')"
          @input="onRawInput"
        />
      </div>
    </div>

    <UAlert
      v-if="props.parseError || vfsError"
      color="error"
      :title="t('artifacts.content.invalidJson')"
      :description="props.parseError || vfsError"
      data-action="artifact.content.parseError"
    />

    <div
      v-if="!hideActions"
      class="artifact-content__advanced"
    >
      <UButton
        size="xs"
        variant="ghost"
        color="neutral"
        :label="t('artifacts.content.advanced')"
        :trailing-icon="advancedOpen ? 'i-lucide-chevron-up' : 'i-lucide-chevron-down'"
        data-action="artifact.content.advanced"
        @click="advancedOpen = !advancedOpen"
      />
      <div
        v-if="advancedOpen"
        class="artifact-content__advanced-body"
      >
        <UFormField :label="t('artifacts.content.description')">
          <div data-action="artifact.content.description">
            <UTextarea
              :model-value="props.description"
              :rows="2"
              autoresize
              @update:model-value="emit('update:description', String($event ?? ''))"
            />
          </div>
        </UFormField>
      </div>
    </div>
  </div>
</template>

<style scoped>
.artifact-content {
  display: flex;
  flex-direction: column;
  gap: 0;
  min-width: 0;
  min-height: 32rem;
  height: 100%;
}

.artifact-content__toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  padding: 0.5rem 0.75rem;
  border-bottom: 1px solid var(--ui-border);
}

.artifact-content__modes,
.artifact-content__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.375rem;
  align-items: center;
}

.artifact-content__kind {
  font-size: 0.6875rem;
  font-weight: 600;
  color: var(--ui-text-muted);
  text-transform: lowercase;
}

.artifact-content__vfs {
  display: grid;
  grid-template-columns: 12.5rem minmax(0, 1fr);
  align-items: stretch;
  flex: 1;
  min-height: 28rem;
}

@media (max-width: 900px) {
  .artifact-content__vfs {
    grid-template-columns: 1fr;
  }
}

.artifact-content__pane {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  border-inline-start: 1px solid var(--ui-border);
}

@media (max-width: 900px) {
  .artifact-content__pane {
    border-inline-start: 0;
    border-top: 1px solid var(--ui-border);
  }
}

.artifact-content__pathbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.5rem;
  min-height: 2rem;
  padding: 0 0.875rem;
  border-bottom: 1px solid var(--ui-border);
  background: color-mix(in oklab, var(--ui-bg-muted) 35%, var(--ui-bg));
}

.artifact-content__path {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.75rem;
  color: var(--ui-text-highlighted);
  font-weight: 500;
}

.artifact-content__lang {
  font-size: 0.625rem;
  font-weight: 600;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  color: var(--ui-text-dimmed);
}

.artifact-content__mono :deep(textarea) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.8125rem;
  line-height: 1.55;
  border: 0 !important;
  box-shadow: none !important;
  border-radius: 0 !important;
  background: transparent !important;
}

.artifact-content__raw {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 28rem;
  min-width: 0;
}

.artifact-content__raw-body {
  flex: 1;
  min-height: 0;
  min-width: 0;
  display: flex;
  background: var(--ui-bg);
}

.artifact-content__raw-textarea {
  flex: 1;
  width: 100%;
  min-width: 0;
  min-height: 100%;
  margin: 0;
  padding: 1rem 1.125rem;
  border: 0;
  outline: none;
  resize: none;
  background: transparent;
  color: var(--ui-text-highlighted);
  caret-color: var(--ui-primary);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.8125rem;
  line-height: 1.55;
  tab-size: 2;
  white-space: pre;
  overflow: auto;
}

.artifact-content__raw-textarea::placeholder {
  color: var(--ui-text-dimmed);
}

.artifact-content__raw-textarea::selection {
  background: color-mix(in oklab, var(--ui-primary) 28%, transparent);
}

.artifact-content__fallback {
  min-height: 18rem;
  padding: 0.5rem;
}

.artifact-content__advanced {
  border-top: 1px solid var(--ui-border);
  padding: 0.375rem 0.75rem;
}

.artifact-content__advanced-body {
  margin-top: 0.5rem;
  padding-bottom: 0.5rem;
}
</style>
