<script setup lang="ts">
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const api = useAesApi()
const toast = useToast()
const id = route.params.id as string

usePageChrome(computed(() => t('pages.cachedTools')))

const showSkillModal = ref(false)
const creatingSkill = ref(false)
const skillForm = reactive({
  skillName: '',
  description: '',
  domainRefs: ''
})

const { data, error, refresh, pending } = await useAsyncData(`tools-${id}`, () => api.cachedTools(id))

type CachedToolRow = {
  name?: string
  namespacedName?: string
  namespaced_name?: string
  description?: string
  catalogLinked?: boolean
}

const rows = computed(() => {
  const list = (data.value as { tools?: CachedToolRow[] })?.tools ?? []
  return list.map(tool => ({
    ...tool,
    namespaced: tool.namespacedName ?? tool.namespaced_name ?? '—'
  }))
})

const columns = computed(() => [
  { accessorKey: 'name', header: t('columns.name') },
  { accessorKey: 'namespaced', header: t('toolSources.namespacedName') },
  { accessorKey: 'description', header: t('columns.description') },
  { accessorKey: 'catalogLinked', header: t('toolSources.catalogStatus') }
])

async function createIntegrationSkill() {
  if (!skillForm.skillName.trim()) return
  creatingSkill.value = true
  try {
    const res = await api.createIntegrationSkill(id, {
      skillName: skillForm.skillName.trim(),
      description: skillForm.description.trim(),
      ...(skillForm.domainRefs.trim()
        ? { domainRefs: skillForm.domainRefs.split(',').map(s => s.trim()).filter(Boolean) }
        : {})
    }) as { artifactId?: string, artifact_id?: string }
    toast.add({ title: t('toolSources.integrationSkillCreated'), color: 'success' })
    showSkillModal.value = false
    const artifactId = res.artifactId ?? res.artifact_id
    if (artifactId) {
      await router.push(`/artifacts/${artifactId}`)
    }
  } catch (e: unknown) {
    const err = e as { data?: { message?: string }, message?: string }
    toast.add({
      title: t('toolSources.integrationSkillFailed'),
      description: err.data?.message ?? err.message ?? String(e),
      color: 'error'
    })
  } finally {
    creatingSkill.value = false
  }
}
</script>

<template>
  <div class="space-y-6">
    <FeaturesShellPageToolbar>
      <template #actions>
        <span data-action="cachedTools.back">
          <UButton
            to="/tool-sources"
            icon="i-lucide-arrow-left"
            variant="ghost"
            :label="t('actions.back')"
          />
        </span>
        <UButton
          icon="i-lucide-wand-sparkles"
          :label="t('toolSources.createIntegrationSkill')"
          :disabled="!rows.length"
          data-action="cachedTools.integrationSkill"
          @click="showSkillModal = true"
        />
        <UButton
          icon="i-lucide-refresh-cw"
          :label="t('actions.refresh')"
          :loading="pending"
          data-action="cachedTools.refresh"
          @click="refresh()"
        />
      </template>
    </FeaturesShellPageToolbar>

    <UAlert
      v-if="error"
      color="error"
      :title="t('errors.loadFailed')"
      :description="error.message"
    />

    <UCard
      v-else
      :ui="{ body: 'p-0 sm:p-0' }"
    >
      <UTable
        :data="rows"
        :columns="columns"
      >
        <template #catalogLinked-cell="{ row }">
          <UBadge
            :color="row.original.catalogLinked ? 'success' : 'warning'"
            :label="row.original.catalogLinked ? t('toolSources.inCatalog') : t('toolSources.notInCatalog')"
          />
        </template>
        <template #description-cell="{ row }">
          <span class="tool-desc">{{ row.original.description || '—' }}</span>
        </template>
      </UTable>
      <FeaturesSharedEmptyState v-if="!rows.length" />
    </UCard>

    <UModal v-model:open="showSkillModal">
      <template #content>
        <UCard>
          <template #header>
            {{ t('toolSources.integrationSkillTitle') }}
          </template>
          <form
            class="space-y-4"
            @submit.prevent="createIntegrationSkill"
          >
            <UFormField :label="t('columns.name')">
              <UInput
                v-model="skillForm.skillName"
                required
              />
            </UFormField>
            <UFormField :label="t('columns.description')">
              <UTextarea v-model="skillForm.description" />
            </UFormField>
            <UFormField :label="t('toolSources.domainRefs')">
              <UInput
                v-model="skillForm.domainRefs"
                :placeholder="t('toolSources.domainRefsPlaceholder')"
              />
            </UFormField>
            <div class="flex justify-end gap-2">
              <UButton
                variant="ghost"
                :label="t('actions.cancel')"
                @click="showSkillModal = false"
              />
              <UButton
                type="submit"
                :loading="creatingSkill"
                :label="t('toolSources.createIntegrationSkill')"
                data-action="cachedTools.skill.submit"
              />
            </div>
          </form>
        </UCard>
      </template>
    </UModal>
  </div>
</template>

<style scoped>
.tool-desc {
  font-size: 0.8125rem;
  color: var(--ui-text-muted);
  max-width: 20rem;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
