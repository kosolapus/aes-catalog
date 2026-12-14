<script setup lang="ts">
/** Typed editor for `catalog_kind: tool` (ToolContent). */
const props = defineProps<{
  content: Record<string, unknown>
}>()

const emit = defineEmits<{
  'update:content': [content: Record<string, unknown>]
  'error': [message: string]
}>()

const { t } = useI18n()

const backendOptions = [
  { label: 'mcp', value: 'mcp' },
  { label: 'script', value: 'script' },
  { label: 'dsl', value: 'dsl' }
]

const backend = computed({
  get: () => String(props.content.backend ?? 'mcp'),
  set: v => patch({ backend: v })
})
const mcpSource = computed({
  get: () => String(props.content.mcp_source ?? ''),
  set: v => patch({ mcp_source: v })
})
const mcpTool = computed({
  get: () => String(props.content.mcp_tool ?? ''),
  set: v => patch({ mcp_tool: v })
})
const scriptFile = computed({
  get: () => String(props.content.script_file ?? ''),
  set: v => patch({ script_file: v })
})
const usage = computed({
  get: () => String(props.content.usage ?? ''),
  set: v => patch({ usage: v })
})

/** JSON sub-documents keep their own text so half-typed input is not lost. */
const serverText = ref(jsonText(props.content.mcp_server))
const schemaText = ref(jsonText(props.content.input_schema))
const envText = ref(jsonText(props.content.env))
const serverError = ref('')
const schemaError = ref('')
const envError = ref('')

watch(() => props.content, (c) => {
  if (!serverError.value) serverText.value = jsonText(c.mcp_server)
  if (!schemaError.value) schemaText.value = jsonText(c.input_schema)
  if (!envError.value) envText.value = jsonText(c.env)
})

function jsonText(v: unknown): string {
  if (v == null || (typeof v === 'object' && !Object.keys(v as object).length)) return ''
  return JSON.stringify(v, null, 2)
}

/** `env` is a list of {name, description, default, required}; empty text clears it. */
function commitEnv(text: string) {
  if (!text.trim()) {
    envError.value = ''
    const next = Object.fromEntries(Object.entries(props.content).filter(([k]) => k !== 'env'))
    emit('update:content', { ...next, catalog_kind: 'tool' })
    emit('error', '')
    return
  }
  try {
    const parsed = JSON.parse(text) as unknown
    if (!Array.isArray(parsed) || parsed.some(e => !e || typeof e !== 'object' || typeof (e as { name?: unknown }).name !== 'string')) {
      throw new Error(t('artifacts.content.tool.envMustBeList'))
    }
    envError.value = ''
    patch({ env: parsed })
    emit('error', '')
  } catch (e) {
    envError.value = e instanceof Error ? e.message : String(e)
    emit('error', `env: ${envError.value}`)
  }
}

function patch(fields: Record<string, unknown>) {
  emit('update:content', { ...props.content, ...fields, catalog_kind: 'tool' })
}

function commitJson(key: 'mcp_server' | 'input_schema', text: string) {
  const errRef = key === 'mcp_server' ? serverError : schemaError
  if (!text.trim()) {
    errRef.value = ''
    const next = Object.fromEntries(Object.entries(props.content).filter(([k]) => k !== key))
    emit('update:content', { ...next, catalog_kind: 'tool' })
    emit('error', '')
    return
  }
  try {
    const parsed = JSON.parse(text) as unknown
    if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) {
      throw new Error(t('artifacts.content.mustBeObject'))
    }
    errRef.value = ''
    patch({ [key]: parsed })
    emit('error', '')
  } catch (e) {
    errRef.value = e instanceof Error ? e.message : String(e)
    emit('error', `${key}: ${errRef.value}`)
  }
}
</script>

<template>
  <div
    class="tool-form"
    data-action="artifact.content.toolForm"
  >
    <UFormField :label="t('artifacts.content.tool.backend')">
      <USelect
        v-model="backend"
        :items="backendOptions"
        size="sm"
        class="tool-form__short"
        data-action="artifact.content.tool.backend"
      />
    </UFormField>
    <template v-if="backend === 'mcp'">
      <div class="tool-form__grid">
        <UFormField
          :label="t('artifacts.content.tool.mcpSource')"
          required
        >
          <UInput
            v-model="mcpSource"
            size="sm"
            placeholder="github"
            class="w-full"
            data-action="artifact.content.tool.mcpSource"
          />
        </UFormField>
        <UFormField :label="t('artifacts.content.tool.mcpTool')">
          <UInput
            v-model="mcpTool"
            size="sm"
            placeholder="create_pull_request"
            class="w-full"
            data-action="artifact.content.tool.mcpTool"
          />
        </UFormField>
      </div>
      <UFormField
        :label="t('artifacts.content.tool.mcpServer')"
        :hint="t('artifacts.content.tool.mcpServerHint')"
        :error="serverError || undefined"
      >
        <UTextarea
          v-model="serverText"
          :rows="5"
          autoresize
          spellcheck="false"
          class="tool-form__json w-full"
          data-action="artifact.content.tool.mcpServer"
          @blur="commitJson('mcp_server', serverText)"
        />
      </UFormField>
    </template>
    <template v-if="backend === 'script'">
      <div class="tool-form__grid">
        <UFormField
          :label="t('artifacts.content.tool.scriptFile')"
          :hint="t('artifacts.content.tool.scriptFileHint')"
          required
        >
          <UInput
            v-model="scriptFile"
            size="sm"
            placeholder="gitlab-mr-create.mjs"
            class="w-full"
            data-action="artifact.content.tool.scriptFile"
          />
        </UFormField>
        <UFormField :label="t('artifacts.content.tool.usage')">
          <UInput
            v-model="usage"
            size="sm"
            placeholder="gitlab-mr-create --title <t> --description-file <path>"
            class="w-full"
            data-action="artifact.content.tool.usage"
          />
        </UFormField>
      </div>
      <UFormField
        :label="t('artifacts.content.tool.env')"
        :hint="t('artifacts.content.tool.envHint')"
        :error="envError || undefined"
      >
        <UTextarea
          v-model="envText"
          :rows="5"
          autoresize
          spellcheck="false"
          placeholder="[{ &quot;name&quot;: &quot;GITLAB_TOKEN&quot;, &quot;required&quot;: true }]"
          class="tool-form__json w-full"
          data-action="artifact.content.tool.env"
          @blur="commitEnv(envText)"
        />
      </UFormField>
    </template>
    <UFormField
      :label="t('artifacts.content.tool.inputSchema')"
      :error="schemaError || undefined"
    >
      <UTextarea
        v-model="schemaText"
        :rows="6"
        autoresize
        spellcheck="false"
        class="tool-form__json w-full"
        data-action="artifact.content.tool.inputSchema"
        @blur="commitJson('input_schema', schemaText)"
      />
    </UFormField>
  </div>
</template>

<style scoped>
.tool-form {
  display: flex;
  flex-direction: column;
  gap: 0.875rem;
  padding: 1rem 1.125rem;
  max-width: 48rem;
}

.tool-form__grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.75rem;
}

.tool-form__short {
  min-width: 8rem;
}

.tool-form__json :deep(textarea) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 0.8125rem;
}

@media (max-width: 640px) {
  .tool-form__grid {
    grid-template-columns: 1fr;
  }
}
</style>
