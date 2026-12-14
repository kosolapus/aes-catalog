<script setup lang="ts">
import { pluginName } from '~/composables/packageExport'

type CreateKind = 'rule' | 'skill' | 'prompt' | 'tool' | 'package' | 'openspec_change'

const props = withDefaults(defineProps<{
  open: boolean
  /** Locks the kind (packages page creates packages only). */
  fixedKind?: CreateKind | null
}>(), {
  fixedKind: null
})

const emit = defineEmits<{
  'update:open': [open: boolean]
  'created': [artifact: { id: string, name: string }]
}>()

const { t } = useI18n()
const api = useAesApi()
const toast = useToast()

const name = ref('')
const kind = ref<CreateKind>(props.fixedKind ?? 'skill')
const delivery = ref<'agent' | 'command'>('command')
const description = ref('')
const busy = ref(false)

watch(() => props.open, (open) => {
  if (!open) return
  name.value = ''
  description.value = ''
  delivery.value = 'command'
  kind.value = props.fixedKind ?? 'skill'
})

const kindOptions: Array<{ label: string, value: CreateKind }> = [
  { label: 'skill', value: 'skill' },
  { label: 'rule', value: 'rule' },
  { label: 'prompt', value: 'prompt' },
  { label: 'tool', value: 'tool' },
  { label: 'openspec_change', value: 'openspec_change' },
  { label: 'package', value: 'package' }
]

const deliveryOptions = computed(() => [
  { label: t('artifacts.create.deliveryCommand'), value: 'command' },
  { label: t('artifacts.create.deliveryAgent'), value: 'agent' }
])

const normalizedName = computed(() => pluginName(name.value))
const nameValid = computed(() => name.value.trim() !== '' && normalizedName.value === name.value.trim())
const canSubmit = computed(() => nameValid.value && description.value.trim() !== '' && !busy.value)

const TYPE_BY_KIND: Record<CreateKind, string> = {
  rule: 'ARTIFACT_TYPE_RULE',
  skill: 'ARTIFACT_TYPE_SKILL',
  prompt: 'ARTIFACT_TYPE_PROMPT',
  tool: 'ARTIFACT_TYPE_TOOL',
  package: 'ARTIFACT_TYPE_PACKAGE',
  openspec_change: 'ARTIFACT_TYPE_PROMPT'
}

/** Minimal valid content per kind; the body is what the harness will read. */
function templateContent(k: CreateKind, slug: string): Record<string, unknown> {
  switch (k) {
    case 'rule':
      return { catalog_kind: 'rule', body: `# ${slug}\n\n`, always_apply: false, globs: [] }
    case 'skill':
      return { catalog_kind: 'skill', body: `# ${slug}\n\n## When to use\n\n## Instructions\n\n`, front_matter: {}, scripts: {} }
    case 'prompt':
      return {
        catalog_kind: 'prompt',
        delivery: delivery.value,
        role: delivery.value === 'agent' ? slug : '',
        body: `# ${slug}\n\n`,
        variables: [],
        ...(delivery.value === 'agent' ? { front_matter: { model: 'inherit' } } : {})
      }
    case 'tool':
      return { catalog_kind: 'tool', backend: 'mcp', mcp_source: '', mcp_tool: '' }
    case 'package':
      return { catalog_kind: 'package', pins: [], changelog: '' }
    case 'openspec_change':
      return { catalog_kind: 'openspec_change', change_id: slug, meta: {}, artifacts: [] }
  }
}

async function submit() {
  if (!canSubmit.value) return
  busy.value = true
  const slug = normalizedName.value
  try {
    const res = await api.upsertArtifact({
      artifact: {
        name: slug,
        type: TYPE_BY_KIND[kind.value],
        status: 'ARTIFACT_STATUS_DRAFT',
        riskLevel: 'RISK_LEVEL_LOW',
        version: '0.1.0',
        description: description.value.trim(),
        ontologyRefs: [`kind.${kind.value}`],
        content: templateContent(kind.value, slug),
        provenance: { createdBy: 'admin-ui' }
      },
      refreshMetadata: true
    }) as { artifact?: { id?: string, name?: string } }
    const created = res.artifact ?? {}
    toast.add({ title: t('artifacts.create.created'), description: slug, color: 'success' })
    emit('created', { id: String(created.id ?? ''), name: String(created.name ?? slug) })
    emit('update:open', false)
  } catch (e) {
    toast.add({
      title: t('artifacts.create.failed'),
      description: e instanceof Error ? e.message : String(e),
      color: 'error'
    })
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <UModal
    :open="open"
    :title="fixedKind === 'package' ? t('artifacts.create.packageTitle') : t('artifacts.create.title')"
    @update:open="emit('update:open', $event)"
  >
    <template #body>
      <form
        class="create-form"
        data-action="artifact.create.form"
        @submit.prevent="submit"
      >
        <UFormField
          :label="t('artifacts.create.name')"
          :hint="t('artifacts.create.nameHint')"
          :error="name && !nameValid ? normalizedName : undefined"
          required
        >
          <UInput
            v-model="name"
            autofocus
            placeholder="my-skill"
            class="w-full"
            data-action="artifact.create.name"
          />
        </UFormField>
        <UFormField
          v-if="!fixedKind"
          :label="t('artifacts.create.kind')"
        >
          <USelect
            v-model="kind"
            :items="kindOptions"
            class="w-full"
            data-action="artifact.create.kind"
          />
        </UFormField>
        <UFormField
          v-if="kind === 'prompt'"
          :label="t('artifacts.create.delivery')"
        >
          <USelect
            v-model="delivery"
            :items="deliveryOptions"
            class="w-full"
            data-action="artifact.create.delivery"
          />
        </UFormField>
        <UFormField
          :label="t('artifacts.create.description')"
          :hint="t('artifacts.create.descriptionHint')"
          required
        >
          <UTextarea
            v-model="description"
            :rows="3"
            autoresize
            class="w-full"
            data-action="artifact.create.description"
          />
        </UFormField>
      </form>
    </template>
    <template #footer>
      <UButton
        variant="ghost"
        :label="t('actions.cancel')"
        @click="emit('update:open', false)"
      />
      <UButton
        :label="t('artifacts.create.submit')"
        :loading="busy"
        :disabled="!canSubmit"
        data-action="artifact.create.submit"
        @click="submit"
      />
    </template>
  </UModal>
</template>

<style scoped>
.create-form {
  display: flex;
  flex-direction: column;
  gap: 0.875rem;
}
</style>
