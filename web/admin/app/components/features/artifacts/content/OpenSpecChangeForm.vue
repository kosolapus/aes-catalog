<script setup lang="ts">
/** Typed editor for `catalog_kind: openspec_change` (change folder as an artifact set). */
type DocRef = { role: string, artifact_id: string, version: string }

const props = defineProps<{
  content: Record<string, unknown>
}>()

const emit = defineEmits<{
  'update:content': [content: Record<string, unknown>]
}>()

const { t } = useI18n()

const roleOptions = [
  { label: 'proposal', value: 'proposal' },
  { label: 'design', value: 'design' },
  { label: 'tasks', value: 'tasks' },
  { label: 'spec', value: 'spec' }
]

const changeId = computed({
  get: () => String(props.content.change_id ?? ''),
  set: v => patch({ change_id: v })
})

const docs = computed<DocRef[]>(() => {
  const raw = Array.isArray(props.content.artifacts) ? props.content.artifacts : []
  return raw.map((d) => {
    const o = (d ?? {}) as Record<string, unknown>
    return { role: String(o.role ?? 'proposal'), artifact_id: String(o.artifact_id ?? ''), version: String(o.version ?? '') }
  })
})

function patch(fields: Record<string, unknown>) {
  emit('update:content', { ...props.content, ...fields, catalog_kind: 'openspec_change' })
}

function setDocs(next: DocRef[]) {
  patch({ artifacts: next.map(d => ({ role: d.role, artifact_id: d.artifact_id, ...(d.version ? { version: d.version } : {}) })) })
}

function updateDoc(i: number, field: Partial<DocRef>) {
  setDocs(docs.value.map((d, idx) => (idx === i ? { ...d, ...field } : d)))
}

function addDoc() {
  const used = new Set(docs.value.map(d => d.role))
  const role = roleOptions.find(r => !used.has(r.value))?.value ?? 'spec'
  setDocs([...docs.value, { role, artifact_id: '', version: '' }])
}

function removeDoc(i: number) {
  setDocs(docs.value.filter((_, idx) => idx !== i))
}
</script>

<template>
  <div
    class="change-form"
    data-action="artifact.content.openspecForm"
  >
    <UFormField
      :label="t('artifacts.content.openspec.changeId')"
      required
    >
      <UInput
        v-model="changeId"
        size="sm"
        placeholder="2026-09-16-catalog-collections-export"
        class="w-full"
        data-action="artifact.content.openspec.changeId"
      />
    </UFormField>

    <div class="change-form__docs">
      <div class="change-form__head">
        <span class="change-form__title">{{ t('artifacts.content.openspec.documents') }}</span>
        <UButton
          size="xs"
          variant="soft"
          icon="i-lucide-plus"
          :label="t('artifacts.content.openspec.addDocument')"
          data-action="artifact.content.openspec.add"
          @click="addDoc"
        />
      </div>
      <table class="change-form__table">
        <thead>
          <tr>
            <th>{{ t('artifacts.content.openspec.role') }}</th>
            <th>{{ t('artifacts.content.openspec.artifact') }}</th>
            <th>{{ t('artifacts.content.openspec.version') }}</th>
            <th />
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="(doc, i) in docs"
            :key="i"
            data-action="artifact.content.openspec.row"
          >
            <td>
              <USelect
                :model-value="doc.role"
                :items="roleOptions"
                size="xs"
                class="change-form__role"
                @update:model-value="updateDoc(i, { role: String($event) })"
              />
            </td>
            <td>
              <UInput
                :model-value="doc.artifact_id"
                size="xs"
                :placeholder="t('artifacts.package.pinId')"
                class="w-full"
                @update:model-value="updateDoc(i, { artifact_id: String($event ?? '') })"
              />
            </td>
            <td>
              <UInput
                :model-value="doc.version"
                size="xs"
                placeholder="latest"
                class="change-form__ver"
                @update:model-value="updateDoc(i, { version: String($event ?? '') })"
              />
            </td>
            <td>
              <UButton
                size="xs"
                variant="ghost"
                color="error"
                icon="i-lucide-trash-2"
                data-action="artifact.content.openspec.remove"
                @click="removeDoc(i)"
              />
            </td>
          </tr>
          <tr v-if="!docs.length">
            <td
              colspan="4"
              class="change-form__empty"
            >
              —
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<style scoped>
.change-form {
  display: flex;
  flex-direction: column;
  gap: 0.875rem;
  padding: 1rem 1.125rem;
  max-width: 48rem;
}

.change-form__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 0.375rem;
}

.change-form__title {
  font-size: 0.8125rem;
  font-weight: 600;
}

.change-form__table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.8125rem;
}

.change-form__table th,
.change-form__table td {
  padding: 0.375rem 0.5rem;
  text-align: left;
  border-bottom: 1px solid color-mix(in oklab, var(--ui-border) 85%, transparent);
  vertical-align: middle;
}

.change-form__table th {
  font-size: 0.6875rem;
  font-weight: 600;
  letter-spacing: 0.03em;
  text-transform: uppercase;
  color: var(--ui-text-dimmed);
}

.change-form__role {
  min-width: 7rem;
}

.change-form__ver {
  max-width: 7rem;
}

.change-form__empty {
  text-align: center;
  color: var(--ui-text-dimmed);
}
</style>
