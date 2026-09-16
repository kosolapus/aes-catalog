<script setup lang="ts">
type SchemaProperty = {
  name: string
  type: string
  required: boolean
}

const { t } = useI18n()

const model = defineModel<Record<string, unknown>>({ required: true })

const propertyTypes = [
  { label: 'string', value: 'string' },
  { label: 'number', value: 'number' },
  { label: 'integer', value: 'integer' },
  { label: 'boolean', value: 'boolean' },
  { label: 'object', value: 'object' },
  { label: 'array', value: 'array' }
]

const properties = ref<SchemaProperty[]>([])
let syncing = false

function readProperties(schema: Record<string, unknown>) {
  const props = (schema.properties ?? {}) as Record<string, Record<string, unknown>>
  const required = new Set((schema.required as string[] | undefined) ?? [])
  return Object.entries(props).map(([name, def]) => ({
    name,
    type: String(def.type ?? 'string'),
    required: required.has(name)
  }))
}

function writeSchema(rows: SchemaProperty[]) {
  const properties: Record<string, Record<string, string>> = {}
  const required: string[] = []
  for (const row of rows) {
    const name = row.name.trim()
    if (!name) continue
    properties[name] = { type: row.type }
    if (row.required) required.push(name)
  }
  model.value = {
    type: 'object',
    properties,
    ...(required.length ? { required } : {})
  }
}

watch(
  () => model.value,
  (schema) => {
    if (syncing) return
    properties.value = readProperties(schema ?? { type: 'object', properties: {} })
  },
  { immediate: true, deep: true }
)

watch(
  properties,
  (rows) => {
    syncing = true
    writeSchema(rows)
    syncing = false
  },
  { deep: true }
)

function addProperty() {
  properties.value.push({ name: '', type: 'string', required: false })
}

function removeProperty(index: number) {
  properties.value.splice(index, 1)
}
</script>

<template>
  <div class="schema-editor">
    <div
      v-for="(row, index) in properties"
      :key="index"
      class="schema-editor__row"
    >
      <UInput
        v-model="row.name"
        :placeholder="t('ontology.fieldNamePlaceholder')"
      />
      <USelect
        v-model="row.type"
        :items="propertyTypes"
      />
      <label class="schema-editor__required">
        <UCheckbox v-model="row.required" />
        <span>{{ $t('ontology.requiredField') }}</span>
      </label>
      <UButton
        size="xs"
        variant="ghost"
        color="error"
        icon="i-lucide-trash-2"
        @click="removeProperty(index)"
      />
    </div>
    <UButton
      size="sm"
      variant="outline"
      icon="i-lucide-plus"
      :label="$t('ontology.addField')"
      @click="addProperty"
    />
  </div>
</template>

<style scoped>
.schema-editor {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.schema-editor__row {
  display: grid;
  grid-template-columns: 1fr 8rem auto auto;
  gap: 0.5rem;
  align-items: center;
}

.schema-editor__required {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
  font-size: 0.75rem;
  color: var(--ui-text-muted);
  white-space: nowrap;
}

@media (max-width: 768px) {
  .schema-editor__row {
    grid-template-columns: 1fr;
  }
}
</style>
