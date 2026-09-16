<script setup lang="ts">
const { t } = useI18n()
const { formatEnum } = useFormatEnum()
const api = useAesApi()
const toast = useToast()

const showCreateModal = ref(false)
const createForm = reactive({
  name: '',
  kind: 'ENTITY_KIND_SKILL',
  schema: { type: 'object', properties: {} } as Record<string, unknown>
})
const editTarget = ref<{ id: string, name: string, schema: Record<string, unknown> } | null>(null)
const deleteTarget = ref<{ id: string, name: string } | null>(null)
const relationTarget = ref<{ id: string, name: string } | null>(null)
const relationForm = reactive({ toEntityId: '', type: 'RELATION_TYPE_COMPOSED_OF' })
const relations = ref<Array<Record<string, string>>>([])
const saving = ref(false)
const deleting = ref(false)

const { data, error, refresh, pending } = await useAsyncData('ontology-entity-types-panel', () =>
  api.entityTypes({ page_size: 200 })
)

const entityTypeOptions = [
  { label: 'Skill', value: 'ENTITY_KIND_SKILL' },
  { label: 'Routine', value: 'ENTITY_KIND_ROUTINE' },
  { label: 'Reflex', value: 'ENTITY_KIND_REFLEX' }
]

const relationTypeOptions = [
  { label: 'requires', value: 'RELATION_TYPE_REQUIRES' },
  { label: 'composed_of', value: 'RELATION_TYPE_COMPOSED_OF' },
  { label: 'evolves_to', value: 'RELATION_TYPE_EVOLVES_TO' }
]

const canonicalKinds = ['ENTITY_KIND_SKILL', 'ENTITY_KIND_ROUTINE', 'ENTITY_KIND_REFLEX']

const schemaTypes = computed(() => {
  const list = (data.value as { entityTypes?: Array<Record<string, unknown>> })?.entityTypes ?? []
  return list.filter((row) => {
    const kind = String(row.kind ?? '')
    const name = String(row.name ?? '')
    if (!canonicalKinds.includes(kind)) return false
    if (name.includes('__')) return false
    if (kind === 'ENTITY_KIND_DSL_TOOL') return false
    return true
  })
})

const grouped = computed(() => {
  const map = new Map<string, Array<Record<string, unknown> & { id: string, name: string }>>()
  for (const kind of canonicalKinds) {
    map.set(kind, [])
  }
  for (const row of schemaTypes.value) {
    const kind = String(row.kind)
    const bucket = map.get(kind) ?? []
    bucket.push({
      ...row,
      id: String(row.id),
      name: String(row.name)
    })
    map.set(kind, bucket)
  }
  return [...map.entries()].map(([kind, items]) => ({
    kind,
    label: formatEnum(kind, 'ENTITY_KIND_'),
    items: items.sort((a, b) => a.name.localeCompare(b.name))
  }))
})

function entityName(id: string) {
  return schemaTypes.value.find(e => String(e.id) === id)?.name ?? id
}

async function createEntityType() {
  if (!createForm.name.trim()) return
  saving.value = true
  try {
    await api.createEntityType({
      name: createForm.name.trim(),
      kind: createForm.kind,
      schema: createForm.schema
    })
    toast.add({ title: t('ontology.created'), color: 'success' })
    createForm.name = ''
    createForm.schema = { type: 'object', properties: {} }
    showCreateModal.value = false
    await refresh()
  } catch (e: unknown) {
    const err = e as { data?: { message?: string }, message?: string }
    toast.add({
      title: t('ontology.createFailed'),
      description: err.data?.message ?? err.message ?? String(e),
      color: 'error'
    })
  } finally {
    saving.value = false
  }
}

function openEdit(row: { id: string, name: string, schema?: Record<string, unknown> }) {
  editTarget.value = {
    id: row.id,
    name: row.name,
    schema: structuredClone(row.schema ?? { type: 'object', properties: {} })
  }
}

async function saveEdit() {
  if (!editTarget.value) return
  saving.value = true
  try {
    await api.updateEntityType(editTarget.value.id, { schema: editTarget.value.schema })
    toast.add({ title: t('ontology.updated'), color: 'success' })
    editTarget.value = null
    await refresh()
  } catch (e: unknown) {
    const err = e as { data?: { message?: string }, message?: string }
    toast.add({
      title: t('ontology.updateFailed'),
      description: err.data?.message ?? err.message ?? String(e),
      color: 'error'
    })
  } finally {
    saving.value = false
  }
}

async function deleteEntityType() {
  if (!deleteTarget.value) return
  deleting.value = true
  try {
    await api.deleteEntityType(deleteTarget.value.id)
    toast.add({ title: t('ontology.deleted'), color: 'success' })
    deleteTarget.value = null
    await refresh()
  } catch (e: unknown) {
    const err = e as { data?: { message?: string }, message?: string }
    toast.add({
      title: t('ontology.deleteFailed'),
      description: err.data?.message ?? err.message ?? String(e),
      color: 'error'
    })
  } finally {
    deleting.value = false
  }
}

async function openRelations(row: { id: string, name: string }) {
  relationTarget.value = row
  relationForm.toEntityId = ''
  const res = await api.entityRelations(row.id) as { relations?: Array<Record<string, string>> }
  relations.value = res.relations ?? []
}

async function addRelation() {
  if (!relationTarget.value || !relationForm.toEntityId) return
  try {
    await api.createRelation({
      fromEntityId: relationTarget.value.id,
      toEntityId: relationForm.toEntityId,
      type: relationForm.type
    })
    toast.add({ title: t('ontology.relationAdded'), color: 'success' })
    await openRelations(relationTarget.value)
  } catch (e: unknown) {
    const err = e as { data?: { message?: string }, message?: string }
    toast.add({
      title: t('ontology.relationFailed'),
      description: err.data?.message ?? err.message ?? String(e),
      color: 'error'
    })
  }
}

async function removeRelation(id: string) {
  await api.deleteRelation(id)
  if (relationTarget.value) await openRelations(relationTarget.value)
}
</script>

<template>
  <div class="entity-types-panel">
    <div class="entity-types-panel__toolbar">
      <div class="entity-types-panel__actions">
        <UButton
          icon="i-lucide-plus"
          size="sm"
          :label="t('actions.create')"
          data-action="ontology.schemas.create"
          @click="showCreateModal = true"
        />
        <UButton
          icon="i-lucide-refresh-cw"
          size="sm"
          variant="outline"
          :loading="pending"
          :label="t('actions.refresh')"
          @click="refresh()"
        />
      </div>
    </div>

    <UAlert
      v-if="error"
      color="error"
      :title="t('errors.loadFailed')"
      :description="error.message"
    />

    <div
      v-else-if="pending && schemaTypes.length === 0"
      class="entity-types-panel__skeleton"
    >
      <USkeleton class="h-24 w-full" />
      <USkeleton class="h-24 w-full" />
    </div>

    <div
      v-else
      class="entity-types-panel__groups"
    >
      <UCard
        v-for="group in grouped"
        :key="group.kind"
      >
        <template #header>
          <div class="entity-types-panel__group-head">
            <span>{{ group.label }}</span>
            <UBadge
              size="xs"
              :label="String(group.items.length)"
            />
          </div>
        </template>
        <ul
          v-if="group.items.length"
          class="schema-list"
        >
          <li
            v-for="item in group.items"
            :key="item.id"
            class="schema-list__item"
          >
            <div class="schema-list__meta">
              <strong>{{ item.name }}</strong>
              <span class="schema-list__props">
                {{ Object.keys((item.schema as Record<string, unknown>)?.properties ?? {}).length }}
                {{ t('ontology.propertyCount') }}
              </span>
            </div>
            <div class="schema-list__buttons">
              <UButton
                size="xs"
                variant="ghost"
                icon="i-lucide-pencil"
                :label="t('ontology.editSchema')"
                data-action="ontology.schemas.edit"
                @click="openEdit(item)"
              />
              <UButton
                size="xs"
                variant="ghost"
                icon="i-lucide-git-branch"
                :label="t('ontology.relations')"
                @click="openRelations(item)"
              />
              <UButton
                v-if="!['Skill', 'Routine', 'Reflex'].includes(item.name)"
                size="xs"
                variant="ghost"
                color="error"
                icon="i-lucide-trash-2"
                data-action="ontology.schemas.delete"
                @click="deleteTarget = { id: item.id, name: item.name }"
              />
            </div>
          </li>
        </ul>
        <p
          v-else
          class="schema-list__empty"
        >
          {{ t('ontology.noTypesInGroup') }}
        </p>
      </UCard>
    </div>

    <!-- modals same as before -->
    <UModal
      :open="showCreateModal"
      :title="t('ontology.addTitle')"
      @update:open="(open) => { if (!open) showCreateModal = false }"
    >
      <template #body>
        <div class="form-grid">
          <UInput
            v-model="createForm.name"
            :placeholder="t('columns.name')"
          />
          <USelect
            v-model="createForm.kind"
            :items="entityTypeOptions"
          />
        </div>
        <FeaturesOntologySchemaEditor v-model="createForm.schema" />
      </template>
      <template #footer>
        <UButton
          variant="ghost"
          :label="t('actions.cancel')"
          @click="showCreateModal = false"
        />
        <UButton
          :label="t('actions.create')"
          :loading="saving"
          :disabled="!createForm.name.trim()"
          @click="createEntityType"
        />
      </template>
    </UModal>

    <UModal
      :open="Boolean(editTarget)"
      :title="t('ontology.editTitle', { name: editTarget?.name ?? '' })"
      @update:open="(open) => { if (!editTarget) return; if (!open) editTarget = null }"
    >
      <template #body>
        <FeaturesOntologySchemaEditor
          v-if="editTarget"
          v-model="editTarget.schema"
        />
      </template>
      <template #footer>
        <UButton
          variant="ghost"
          :label="t('actions.cancel')"
          @click="editTarget = null"
        />
        <UButton
          :label="t('actions.save')"
          :loading="saving"
          @click="saveEdit"
        />
      </template>
    </UModal>

    <UModal
      :open="Boolean(deleteTarget)"
      :title="t('ontology.deleteTitle')"
      @update:open="(open) => { if (!open) deleteTarget = null }"
    >
      <template #body>
        <p>{{ t('ontology.deleteBody', { name: deleteTarget?.name ?? '' }) }}</p>
      </template>
      <template #footer>
        <UButton
          variant="ghost"
          :label="t('actions.cancel')"
          @click="deleteTarget = null"
        />
        <UButton
          color="error"
          :label="t('actions.delete')"
          :loading="deleting"
          @click="deleteEntityType"
        />
      </template>
    </UModal>

    <UModal
      :open="Boolean(relationTarget)"
      :title="t('ontology.relationsTitle', { name: relationTarget?.name ?? '' })"
      @update:open="(open) => { if (!open) relationTarget = null }"
    >
      <template #body>
        <ul
          v-if="relations.length"
          class="relation-list"
        >
          <li
            v-for="r in relations"
            :key="r.id"
          >
            <span>{{ entityName(String(r.fromEntityId)) }} → {{ entityName(String(r.toEntityId)) }}</span>
            <UButton
              size="xs"
              variant="ghost"
              color="error"
              icon="i-lucide-trash-2"
              @click="removeRelation(String(r.id))"
            />
          </li>
        </ul>
        <p
          v-else
          class="muted"
        >
          {{ t('ontology.noRelations') }}
        </p>
        <div class="form-grid relation-add">
          <USelect
            v-model="relationForm.toEntityId"
            :items="schemaTypes.filter(e => String(e.id) !== relationTarget?.id).map(e => ({ label: String(e.name), value: String(e.id) }))"
            :placeholder="t('ontology.targetEntity')"
          />
          <USelect
            v-model="relationForm.type"
            :items="relationTypeOptions"
          />
          <UButton
            :label="t('actions.add')"
            :disabled="!relationForm.toEntityId"
            @click="addRelation"
          />
        </div>
      </template>
    </UModal>
  </div>
</template>

<style scoped>
.entity-types-panel {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.entity-types-panel__toolbar {
  display: flex;
  justify-content: flex-end;
}

.entity-types-panel__actions {
  display: flex;
  gap: 0.5rem;
}

.entity-types-panel__groups {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.entity-types-panel__group-head {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.schema-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.schema-list__item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.5rem 0;
  border-bottom: 1px solid var(--ui-border);
}

.schema-list__item:last-child {
  border-bottom: none;
}

.schema-list__meta {
  display: flex;
  flex-direction: column;
  gap: 0.125rem;
}

.schema-list__props {
  font-size: 0.75rem;
  color: var(--ui-text-muted);
}

.schema-list__buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem;
}

.schema-list__empty {
  font-size: 0.8125rem;
  color: var(--ui-text-muted);
}

.form-grid {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  margin-bottom: 0.75rem;
}

.relation-add {
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid var(--ui-border);
}

.relation-list {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 0.375rem;
}

.relation-list li {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 0.875rem;
}

.muted {
  font-size: 0.8125rem;
  color: var(--ui-text-muted);
}

.entity-types-panel__skeleton {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
</style>
