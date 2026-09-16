<script setup lang="ts">
const { t } = useI18n()
const api = useAesApi()
const toast = useToast()

const showCreateModal = ref(false)
const editTarget = ref<{ id: string, name: string, label: string, parentId: string } | null>(null)
const deleteTarget = ref<{ id: string, name: string } | null>(null)
const selectedId = ref<string>()
const saving = ref(false)
const deleting = ref(false)

const NO_PARENT = '__none__'

const createForm = reactive({
  name: '',
  label: '',
  parentId: NO_PARENT
})

const { data, error, refresh, pending } = await useAsyncData('taxonomy-domains', () => api.taxonomyDomains())

const domains = computed(() =>
  ((data.value as { domains?: Array<Record<string, unknown>> })?.domains ?? [])
    .map(d => ({
      id: String(d.id),
      name: String(d.name ?? ''),
      label: String(d.label ?? ''),
      parentId: String(d.parentId ?? d.parent_id ?? '')
    }))
)

const parentOptions = computed(() => [
  { label: t('ontology.noParent'), value: NO_PARENT },
  ...domains.value.map(d => ({ label: d.label || d.name, value: d.id }))
])

async function createDomain() {
  if (!createForm.name.trim()) return
  saving.value = true
  try {
    await api.createTaxonomyDomain({
      name: createForm.name.trim(),
      label: createForm.label.trim() || createForm.name.trim(),
      ...(createForm.parentId !== NO_PARENT ? { parentId: createForm.parentId } : {})
    })
    toast.add({ title: t('ontology.domainCreated'), color: 'success' })
    createForm.name = ''
    createForm.label = ''
    createForm.parentId = NO_PARENT
    showCreateModal.value = false
    await refresh()
  } catch (e: unknown) {
    const err = e as { data?: { message?: string }, message?: string }
    toast.add({
      title: t('ontology.domainFailed'),
      description: err.data?.message ?? err.message ?? String(e),
      color: 'error'
    })
  } finally {
    saving.value = false
  }
}

function openEdit(row: { id: string, name: string, label: string, parentId: string }) {
  editTarget.value = {
    ...row,
    parentId: row.parentId || NO_PARENT
  }
}

async function saveEdit() {
  if (!editTarget.value) return
  saving.value = true
  try {
    await api.updateTaxonomyDomain(editTarget.value.id, {
      label: editTarget.value.label.trim(),
      ...(editTarget.value.parentId !== NO_PARENT
        ? { parentId: editTarget.value.parentId }
        : { parentId: '' })
    })
    toast.add({ title: t('ontology.domainUpdated'), color: 'success' })
    editTarget.value = null
    await refresh()
  } catch (e: unknown) {
    const err = e as { data?: { message?: string }, message?: string }
    toast.add({
      title: t('ontology.domainFailed'),
      description: err.data?.message ?? err.message ?? String(e),
      color: 'error'
    })
  } finally {
    saving.value = false
  }
}

async function deleteDomain() {
  if (!deleteTarget.value) return
  deleting.value = true
  try {
    await api.deleteTaxonomyDomain(deleteTarget.value.id)
    toast.add({ title: t('ontology.domainDeleted'), color: 'success' })
    deleteTarget.value = null
    await refresh()
  } catch (e: unknown) {
    const err = e as { data?: { message?: string }, message?: string }
    toast.add({
      title: t('ontology.domainFailed'),
      description: err.data?.message ?? err.message ?? String(e),
      color: 'error'
    })
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <div class="taxonomy-panel">
    <div class="taxonomy-panel__toolbar">
      <div class="taxonomy-panel__actions">
        <UButton
          icon="i-lucide-plus"
          :label="t('actions.create')"
          size="sm"
          data-action="ontology.domains.create"
          @click="showCreateModal = true"
        />
        <UButton
          icon="i-lucide-refresh-cw"
          :label="t('actions.refresh')"
          size="sm"
          variant="outline"
          :loading="pending"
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

    <UCard v-else>
      <FeaturesOntologyTaxonomyTree
        :domains="domains"
        :selected-id="selectedId"
        @select="(node) => { selectedId = node.id }"
        @edit="openEdit"
        @delete="(node) => { deleteTarget = node }"
      />
    </UCard>

    <UModal
      :open="showCreateModal"
      :title="t('ontology.addDomainTitle')"
      @update:open="(open) => { if (!open) showCreateModal = false }"
    >
      <template #body>
        <div class="form-grid">
          <UInput
            v-model="createForm.name"
            :placeholder="t('ontology.domainNamePlaceholder')"
          />
          <UInput
            v-model="createForm.label"
            :placeholder="t('ontology.domainLabelPlaceholder')"
          />
          <USelect
            v-model="createForm.parentId"
            :items="parentOptions"
            :placeholder="t('ontology.parentDomain')"
          />
        </div>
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
          @click="createDomain"
        />
      </template>
    </UModal>

    <UModal
      :open="Boolean(editTarget)"
      :title="t('ontology.editDomainTitle', { name: editTarget?.name ?? '' })"
      @update:open="(open) => { if (!open) editTarget = null }"
    >
      <template #body>
        <div
          v-if="editTarget"
          class="form-grid"
        >
          <UInput
            v-model="editTarget.label"
            :placeholder="t('ontology.domainLabelPlaceholder')"
          />
          <USelect
            v-model="editTarget.parentId"
            :items="parentOptions.filter(o => o.value !== editTarget?.id)"
            :placeholder="t('ontology.parentDomain')"
          />
        </div>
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
      :title="t('ontology.deleteDomainTitle')"
      @update:open="(open) => { if (!open) deleteTarget = null }"
    >
      <template #body>
        <p>{{ t('ontology.deleteDomainBody', { name: deleteTarget?.name ?? '' }) }}</p>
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
          @click="deleteDomain"
        />
      </template>
    </UModal>
  </div>
</template>

<style scoped>
.taxonomy-panel {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.taxonomy-panel__toolbar {
  display: flex;
  justify-content: flex-end;
}

.taxonomy-panel__actions {
  display: flex;
  gap: 0.5rem;
}

.form-grid {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
</style>
