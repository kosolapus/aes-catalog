<script setup lang="ts">
import { refsToTaskContext, taskContextToRefs, type TaskContextFields } from '~/composables/useTaskContextRefs'

const { t } = useI18n()
const route = useRoute()
const api = useAesApi()
const toast = useToast()
const { formatEnum } = useFormatEnum()
const id = route.params.id as string
const pageTitle = ref(id)
usePageChrome(computed(() => pageTitle.value))

const tabs = computed(() => [
  { label: t('tabs.details'), value: 'details', action: 'artifact.tab.details' },
  { label: t('tabs.metrics'), value: 'metrics', action: 'artifact.tab.metrics' },
  { label: t('tabs.versions'), value: 'versions', action: 'artifact.tab.versions' },
  { label: t('tabs.provenance'), value: 'provenance', action: 'artifact.tab.provenance' }
])

const activeTab = ref('details')

const { data: artifact, error: artifactError, refresh: refreshArtifact } = await useAsyncData(
  `artifact-${id}`,
  () => api.artifact(id)
)
const { data: versions, error: versionsError } = await useAsyncData(
  `artifact-versions-${id}`,
  () => api.artifactVersions(id)
)
const { data: provenance, refresh: refreshProvenance } = await useAsyncData(
  `artifact-provenance-${id}`,
  () => api.artifactProvenance(id)
)

const art = computed(() => (artifact.value as { artifact?: Record<string, unknown> })?.artifact)
watch(art, (value) => {
  pageTitle.value = String(value?.name ?? id)
}, { immediate: true })
const loadError = computed(() => artifactError.value || versionsError.value)

const status = computed(() => {
  const raw = String(art.value?.status ?? '')
  return formatEnum(raw, 'ARTIFACT_STATUS_').toLowerCase()
})
const typeLabel = computed(() => formatEnum(String(art.value?.type ?? ''), 'ARTIFACT_TYPE_'))
const statusLabel = computed(() => formatEnum(String(art.value?.status ?? ''), 'ARTIFACT_STATUS_'))
const canPromote = computed(() => status.value === 'verified')
const canDeprecate = computed(() => status.value === 'approved' || status.value === 'experimental')

const showConfirmPromote = ref(false)
const showConfirmDeprecate = ref(false)

const metadata = reactive<TaskContextFields>({
  domain: '',
  stack: '',
  skillLevel: '',
  riskTolerance: '',
  responsibility: ''
})
const metadataReason = ref('')

watch(art, (a) => {
  const refs = (a?.ontology_refs ?? a?.ontologyRefs) as string[] | undefined
  const parsed = refsToTaskContext(refs ?? [])
  metadata.domain = parsed.domain
  metadata.stack = parsed.stack
  metadata.skillLevel = parsed.skillLevel
  metadata.riskTolerance = parsed.riskTolerance
  metadata.responsibility = parsed.responsibility
}, { immediate: true })

const transitionReason = ref('')
const busy = ref(false)

const skillLevelOptions = [
  { label: 'junior', value: 'junior' },
  { label: 'mid', value: 'mid' },
  { label: 'senior', value: 'senior' }
]

const riskOptions = [
  { label: 'low', value: 'low' },
  { label: 'medium', value: 'medium' },
  { label: 'high', value: 'high' }
]

const responsibilityOptions = [
  { label: 'read', value: 'read' },
  { label: 'write', value: 'write' },
  { label: 'read_write', value: 'read_write' }
]

async function transition(targetStatus: string) {
  busy.value = true
  try {
    await api.transitionArtifactStatus(id, {
      targetStatus,
      actor: 'admin-ui',
      reason: transitionReason.value || `admin transition to ${targetStatus}`
    })
    toast.add({ title: t('artifacts.transitionOk'), color: 'success' })
    await Promise.all([refreshArtifact(), refreshProvenance()])
  } catch (e) {
    toast.add({
      title: t('artifacts.transitionFailed'),
      description: e instanceof Error ? e.message : String(e),
      color: 'error'
    })
  } finally {
    busy.value = false
  }
}

async function saveMetadata() {
  busy.value = true
  const refs = taskContextToRefs(metadata)
  try {
    await api.updateArtifactOntologyRefs(id, {
      ontologyRefs: refs,
      actor: 'admin-ui',
      reason: metadataReason.value || 'admin metadata update'
    })
    toast.add({ title: t('artifacts.metadataSaved'), color: 'success' })
    await refreshArtifact()
  } catch (e) {
    toast.add({
      title: t('artifacts.metadataFailed'),
      description: e instanceof Error ? e.message : String(e),
      color: 'error'
    })
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="space-y-4">
    <FeaturesShellPageToolbar>
      <template #actions>
        <UBadge
          v-if="typeLabel"
          :label="typeLabel"
          color="neutral"
        />
        <UBadge
          v-if="statusLabel"
          :label="statusLabel"
          :color="status === 'approved' ? 'success' : status === 'rejected' ? 'error' : 'neutral'"
        />
      </template>
    </FeaturesShellPageToolbar>

    <UAlert
      v-if="loadError"
      color="error"
      :title="t('errors.loadFailed')"
      :description="loadError.message"
    />

    <template v-else>
      <div class="artifact-actions">
        <UInput
          v-model="transitionReason"
          :placeholder="t('artifacts.transitionReason')"
          class="artifact-actions__reason"
        />
        <UButton
          v-if="canPromote"
          color="success"
          :label="t('artifacts.promote')"
          :loading="busy"
          data-action="artifact.promote"
          @click="showConfirmPromote = true"
        />
        <UButton
          v-if="canDeprecate"
          color="warning"
          :label="t('artifacts.deprecate')"
          :loading="busy"
          data-action="artifact.deprecate"
          @click="showConfirmDeprecate = true"
        />
      </div>

      <div
        class="artifact-tabs"
        role="tablist"
      >
        <UButton
          v-for="tab in tabs"
          :key="tab.value"
          size="sm"
          :variant="activeTab === tab.value ? 'solid' : 'ghost'"
          :label="tab.label"
          :data-action="tab.action"
          role="tab"
          :aria-selected="activeTab === tab.value"
          @click="activeTab = tab.value"
        />
      </div>

      <div v-show="activeTab === 'details'">
        <div class="artifact-metadata">
          <div class="artifact-metadata__grid">
            <UInput
              v-model="metadata.domain"
              :placeholder="t('artifacts.metadata.domain')"
            />
            <UInput
              v-model="metadata.stack"
              :placeholder="t('artifacts.metadata.stack')"
            />
            <USelect
              v-model="metadata.skillLevel"
              :items="skillLevelOptions"
              :placeholder="t('artifacts.metadata.skillLevel')"
            />
            <USelect
              v-model="metadata.riskTolerance"
              :items="riskOptions"
              :placeholder="t('artifacts.metadata.riskTolerance')"
            />
            <USelect
              v-model="metadata.responsibility"
              :items="responsibilityOptions"
              :placeholder="t('artifacts.metadata.responsibility')"
            />
          </div>
          <UInput
            v-model="metadataReason"
            :placeholder="t('artifacts.refsReason')"
            class="artifact-metadata__reason"
          />
          <UButton
            :label="t('actions.save')"
            :loading="busy"
            data-action="artifact.metadata.save"
            @click="saveMetadata"
          />
        </div>
      </div>

      <div v-show="activeTab === 'metrics'">
        <FeaturesArtifactsArtifactMetricsPanel :metrics="art?.metrics as Record<string, unknown>" />
      </div>

      <div v-show="activeTab === 'versions'">
        <FeaturesArtifactsVersionTable
          :versions="((versions as { versions?: Array<Record<string, unknown>> })?.versions) ?? []"
        />
      </div>

      <div v-show="activeTab === 'provenance'">
        <FeaturesArtifactsProvenancePanel :data="provenance as Record<string, unknown>" />
      </div>

      <UModal
        :open="showConfirmPromote"
        :title="t('artifacts.confirmPromote')"
        @update:open="(open) => { if (!open) showConfirmPromote = false }"
      >
        <template #footer>
          <UButton
            variant="ghost"
            :label="t('actions.cancel')"
            @click="showConfirmPromote = false"
          />
          <UButton
            color="success"
            :label="t('artifacts.promote')"
            :loading="busy"
            @click="showConfirmPromote = false; transition('approved')"
          />
        </template>
      </UModal>

      <UModal
        :open="showConfirmDeprecate"
        :title="t('artifacts.confirmDeprecate')"
        @update:open="(open) => { if (!open) showConfirmDeprecate = false }"
      >
        <template #footer>
          <UButton
            variant="ghost"
            :label="t('actions.cancel')"
            @click="showConfirmDeprecate = false"
          />
          <UButton
            color="warning"
            :label="t('artifacts.deprecate')"
            :loading="busy"
            @click="showConfirmDeprecate = false; transition('deprecated')"
          />
        </template>
      </UModal>
    </template>
  </div>
</template>

<style scoped>
.artifact-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
}

.artifact-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 0.375rem;
  margin-bottom: 0.75rem;
}

.artifact-actions__reason {
  min-width: 14rem;
  flex: 1;
}

.artifact-metadata {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.artifact-metadata__grid {
  display: grid;
  grid-template-columns: 1fr;
  gap: 0.5rem;
}

@media (min-width: 768px) {
  .artifact-metadata__grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

.artifact-metadata__reason {
  max-width: 24rem;
}
</style>
