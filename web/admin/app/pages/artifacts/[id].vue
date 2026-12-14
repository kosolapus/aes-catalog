<script setup lang="ts">
import { mergeTaskContextRefs, refsToTaskContext, type TaskContextFields } from '~/composables/useTaskContextRefs'
import {
  packageContentFromPins,
  parsePackagePins,
  type PackagePin
} from '~/composables/packagePins'
import { downloadBlob, packageZipName } from '~/composables/packageExport'
import { DEFAULT_EXPORT_TARGET, EXPORT_TARGETS, type ExportTarget } from '~/composables/useAesApi'

const { t } = useI18n()
const route = useRoute()
const api = useAesApi()
const toast = useToast()
const { formatEnum } = useFormatEnum()
const id = route.params.id as string
const pageTitle = ref(id)
const { hidePageHeader } = usePageChrome(computed(() => pageTitle.value))
hidePageHeader.value = true
onBeforeUnmount(() => {
  hidePageHeader.value = false
})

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
const isPackage = computed(() => {
  const raw = String(art.value?.type ?? '')
  return raw.includes('PACKAGE') || raw.toLowerCase() === 'package'
})
watch(art, (value) => {
  pageTitle.value = String(value?.name ?? id)
}, { immediate: true })
const loadError = computed(() => artifactError.value || versionsError.value)

const status = computed(() => {
  const raw = String(art.value?.status ?? '')
  return formatEnum(raw, 'ARTIFACT_STATUS_').toLowerCase()
})
/** Catalog kind of the atom for registry routes (rule, skill, prompt, tool…). */
const atomKind = computed(() => {
  const content = art.value?.content as Record<string, unknown> | undefined
  const kind = content?.catalog_kind
  if (typeof kind === 'string' && kind) return kind
  return formatEnum(String(art.value?.type ?? ''), 'ARTIFACT_TYPE_').toLowerCase()
})
const typeLabel = computed(() => formatEnum(String(art.value?.type ?? ''), 'ARTIFACT_TYPE_'))
const statusLabel = computed(() => formatEnum(String(art.value?.status ?? ''), 'ARTIFACT_STATUS_'))
/** Registry lifecycle: draft → published → deprecated (→ published again). */
const publishedHash = computed(() => String(art.value?.published_hash ?? art.value?.publishedHash ?? ''))
const currentHash = computed(() => String(art.value?.content_hash ?? art.value?.contentHash ?? ''))
const canPromote = computed(() => status.value === 'draft' || status.value === 'deprecated')
const canSubmitReview = computed(() => false)
const canDeprecate = computed(() => status.value === 'published' || status.value === 'draft')
const canArchive = computed(() => false)
const draftOverPublished = computed(() => status.value === 'draft' && publishedHash.value !== '' && publishedHash.value !== currentHash.value)

const showConfirmPromote = ref(false)
const showConfirmDeprecate = ref(false)
const showConfirmArchive = ref(false)

/** Semver component bumped on save when content changed (ADR-008). */
type Bump = 'patch' | 'minor' | 'major'
const bump = ref<Bump>('minor')
const bumpOptions: Array<{ label: string, value: Bump }> = [
  { label: 'patch', value: 'patch' },
  { label: 'minor', value: 'minor' },
  { label: 'major', value: 'major' }
]
const nextVersionPreview = computed(() => {
  const parts = String(art.value?.version ?? '0.0.0').split('.').map(Number)
  if (parts.length !== 3 || parts.some(Number.isNaN)) return ''
  const [maj = 0, min = 0, pat = 0] = parts
  if (bump.value === 'major') return `${maj + 1}.0.0`
  if (bump.value === 'minor') return `${maj}.${min + 1}.0`
  return `${maj}.${min}.${pat + 1}`
})

const exportTarget = ref<ExportTarget>(DEFAULT_EXPORT_TARGET)
const exportTargetOptions = EXPORT_TARGETS.map(value => ({
  value,
  label: t(`artifacts.package.target.${value}`)
}))
const provenanceOpen = ref(false)
const lifecycleOpen = ref(false)
const metaOpen = ref(true)

type PrimaryTab = 'set' | 'releases' | 'pins' | 'source' | 'raw'
const primaryTab = ref<PrimaryTab>('source')

watch(isPackage, (pkg) => {
  primaryTab.value = pkg ? 'set' : 'source'
}, { immediate: true })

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

const contentText = ref('{}')
const contentDescription = ref('')
const packagePins = ref<PackagePin[]>([])
const packageChangelog = ref('')
let syncingPins = false

const contentParseError = computed(() => {
  try {
    JSON.parse(contentText.value || '{}')
    return ''
  } catch (e) {
    return e instanceof Error ? e.message : String(e)
  }
})

function syncContentFromArtifact(a: Record<string, unknown> | undefined) {
  if (!a) {
    contentText.value = '{}'
    contentDescription.value = ''
    packagePins.value = []
    packageChangelog.value = ''
    return
  }
  contentDescription.value = String(a.description ?? '')
  const content = (a.content ?? {}) as Record<string, unknown>
  contentText.value = JSON.stringify(content, null, 2)
  syncingPins = true
  packagePins.value = parsePackagePins(content.pins)
  packageChangelog.value = String(content.changelog ?? '')
  nextTick(() => {
    syncingPins = false
  })
}

watch(art, a => syncContentFromArtifact(a), { immediate: true })

function pushPinsToContent() {
  if (syncingPins || !isPackage.value) return
  try {
    const previous = JSON.parse(contentText.value || '{}') as Record<string, unknown>
    const next = packageContentFromPins(packagePins.value, packageChangelog.value, previous)
    contentText.value = JSON.stringify(next, null, 2)
  } catch {
    /* keep editor state; save will surface parse error */
  }
}

watch([packagePins, packageChangelog], () => {
  pushPinsToContent()
}, { deep: true })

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

const primaryTabs = computed(() => {
  if (isPackage.value) {
    return [
      { value: 'set' as const, label: t('artifacts.tabs.set'), action: 'artifact.tab.set' },
      { value: 'releases' as const, label: t('releases.title'), action: 'artifact.tab.releases' },
      { value: 'pins' as const, label: t('artifacts.tabs.pins'), action: 'artifact.tab.pins' },
      { value: 'raw' as const, label: t('artifacts.content.modeRaw'), action: 'artifact.content.mode.raw' }
    ]
  }
  return [
    { value: 'source' as const, label: t('artifacts.content.modeSource'), action: 'artifact.content.mode.files' },
    { value: 'raw' as const, label: t('artifacts.content.modeRaw'), action: 'artifact.content.mode.raw' }
  ]
})

const exporting = ref(false)

async function exportPackageZip() {
  if (!art.value) return
  exporting.value = true
  try {
    const blob = await api.packageExportZip(id, exportTarget.value) as Blob
    downloadBlob(blob, packageZipName(String(art.value.name ?? ''), String(art.value.version ?? ''), exportTarget.value))
  } catch (e) {
    toast.add({
      title: t('artifacts.package.exportFailed'),
      description: e instanceof Error ? e.message : String(e),
      color: 'error'
    })
  } finally {
    exporting.value = false
  }
}

async function transition(targetStatus: string) {
  busy.value = true
  lifecycleOpen.value = false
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
  const existing = (art.value?.ontology_refs ?? art.value?.ontologyRefs ?? []) as string[]
  const refs = mergeTaskContextRefs(existing, metadata)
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

async function saveContent() {
  if (!art.value) return
  if (isPackage.value) pushPinsToContent()
  if (contentParseError.value) {
    toast.add({
      title: t('artifacts.content.invalidJson'),
      description: contentParseError.value,
      color: 'error'
    })
    return
  }
  let parsed: Record<string, unknown>
  try {
    parsed = JSON.parse(contentText.value || '{}') as Record<string, unknown>
  } catch (e) {
    toast.add({
      title: t('artifacts.content.invalidJson'),
      description: e instanceof Error ? e.message : String(e),
      color: 'error'
    })
    return
  }
  if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) {
    toast.add({
      title: t('artifacts.content.invalidJson'),
      description: t('artifacts.content.mustBeObject'),
      color: 'error'
    })
    return
  }

  busy.value = true
  try {
    const current = art.value
    const ontologyRefs = (current.ontology_refs ?? current.ontologyRefs ?? []) as string[]
    await api.upsertArtifact({
      artifact: {
        id: current.id ?? id,
        name: current.name,
        type: current.type,
        status: current.status,
        riskLevel: current.riskLevel ?? current.risk_level,
        version: current.version,
        description: contentDescription.value,
        ontologyRefs,
        parametersSchema: current.parametersSchema ?? current.parameters_schema ?? {},
        content: parsed,
        provenance: current.provenance ?? { createdBy: 'admin-ui' }
      },
      refreshMetadata: true,
      bump: bump.value,
      // Optimistic concurrency: refuse to overwrite a row someone else changed.
      ifMatch: String(current.contentHash ?? current.content_hash ?? '')
    })
    toast.add({ title: t('artifacts.content.saved'), color: 'success' })
    await Promise.all([refreshArtifact(), refreshProvenance()])
  } catch (e) {
    const status = e as { statusCode?: number, response?: { status?: number } }
    const code = status.statusCode ?? status.response?.status
    if (code === 409) {
      toast.add({
        title: t('artifacts.content.conflict'),
        description: t('artifacts.content.conflictHint'),
        color: 'warning'
      })
    } else {
      toast.add({
        title: t('artifacts.content.saveFailed'),
        description: e instanceof Error ? e.message : String(e),
        color: 'error'
      })
    }
  } finally {
    busy.value = false
  }
}

function resetContent() {
  syncContentFromArtifact(art.value)
}
</script>

<template>
  <div class="artifact-page">
    <UAlert
      v-if="loadError"
      color="error"
      :title="t('errors.loadFailed')"
      :description="loadError.message"
    />

    <template v-else>
      <div
        class="artifact-shell"
        :class="{ 'artifact-shell--meta-open': metaOpen }"
      >
        <div class="artifact-shell__titlebar">
          <div class="artifact-shell__identity">
            <h1 class="artifact-shell__title">
              {{ pageTitle }}
            </h1>
            <UBadge
              v-if="typeLabel"
              :label="typeLabel"
              color="neutral"
              variant="subtle"
              size="sm"
            />
            <UBadge
              v-if="statusLabel"
              :label="statusLabel"
              :color="status === 'published' ? 'success' : status === 'deprecated' ? 'warning' : 'neutral'"
              variant="subtle"
              size="sm"
              data-test="artifact.status"
            />
            <UBadge
              v-if="draftOverPublished"
              :label="t('artifacts.draftOverPublished', { hash: publishedHash.slice(0, 12) })"
              color="info"
              variant="outline"
              size="sm"
            />
          </div>
          <UPopover v-model:open="lifecycleOpen">
            <UButton
              size="xs"
              variant="ghost"
              color="neutral"
              icon="i-lucide-ellipsis"
              data-action="artifact.lifecycle.menu"
              :aria-label="t('artifacts.lifecycleMenu')"
            />
            <template #content>
              <div class="artifact-lifecycle">
                <UInput
                  v-model="transitionReason"
                  size="sm"
                  :placeholder="t('artifacts.transitionReason')"
                  data-action="artifact.lifecycle.reason"
                />
                <UButton
                  v-if="canSubmitReview"
                  size="sm"
                  color="primary"
                  block
                  :label="t('artifacts.submitReview')"
                  :loading="busy"
                  data-action="artifact.submitReview"
                  @click="transition('in_review')"
                />
                <UButton
                  v-if="canPromote"
                  size="sm"
                  color="success"
                  block
                  :label="t('artifacts.promote')"
                  :loading="busy"
                  data-action="artifact.promote"
                  @click="showConfirmPromote = true; lifecycleOpen = false"
                />
                <UButton
                  v-if="canDeprecate"
                  size="sm"
                  color="warning"
                  block
                  :label="t('artifacts.deprecate')"
                  :loading="busy"
                  data-action="artifact.deprecate"
                  @click="showConfirmDeprecate = true; lifecycleOpen = false"
                />
                <UButton
                  v-if="canArchive"
                  size="sm"
                  color="neutral"
                  variant="soft"
                  block
                  :label="t('artifacts.archive')"
                  :loading="busy"
                  data-action="artifact.archive"
                  @click="showConfirmArchive = true; lifecycleOpen = false"
                />
              </div>
            </template>
          </UPopover>
        </div>

        <header class="artifact-shell__chrome">
          <div
            class="artifact-shell__tabs"
            role="tablist"
          >
            <button
              v-for="tab in primaryTabs"
              :key="tab.value"
              type="button"
              class="artifact-shell__tab"
              :class="{ 'artifact-shell__tab--active': primaryTab === tab.value }"
              :data-action="tab.action"
              role="tab"
              :aria-selected="primaryTab === tab.value"
              @click="primaryTab = tab.value"
            >
              {{ tab.label }}
            </button>
          </div>
          <div class="artifact-shell__actions">
            <USelect
              v-if="isPackage"
              v-model="exportTarget"
              :items="exportTargetOptions"
              size="xs"
              class="artifact-shell__target"
              :aria-label="t('artifacts.package.targetLabel')"
              data-action="artifact.package.exportTarget"
            />
            <UButton
              v-if="isPackage"
              size="xs"
              icon="i-lucide-download"
              :label="t('artifacts.package.export')"
              :loading="exporting"
              data-action="artifact.package.export"
              @click="exportPackageZip"
            />
            <USelect
              v-if="primaryTab !== 'set'"
              v-model="bump"
              :items="bumpOptions"
              size="xs"
              class="artifact-shell__bump"
              :aria-label="t('artifacts.content.bumpLabel')"
              :title="nextVersionPreview ? t('artifacts.content.nextVersion', { v: nextVersionPreview }) : undefined"
              data-action="artifact.content.bump"
            />
            <UButton
              v-if="primaryTab !== 'set'"
              size="xs"
              variant="ghost"
              color="neutral"
              :label="t('artifacts.content.reset')"
              :disabled="busy"
              data-action="artifact.content.reset"
              @click="resetContent"
            />
            <UButton
              v-if="primaryTab !== 'set'"
              size="xs"
              :label="t('actions.save')"
              :loading="busy"
              :disabled="Boolean(contentParseError)"
              data-action="artifact.content.save"
              @click="saveContent"
            />
            <UButton
              size="xs"
              :variant="metaOpen ? 'soft' : 'ghost'"
              color="neutral"
              icon="i-lucide-panel-right"
              :aria-label="t('artifacts.metaToggle')"
              :aria-pressed="metaOpen"
              data-action="artifact.meta.toggle"
              @click="metaOpen = !metaOpen"
            />
          </div>
        </header>

        <div class="artifact-shell__body">
          <section
            class="artifact-shell__main"
            data-action="artifact.tab.content"
          >
            <FeaturesArtifactsPackageBundlePane
              v-if="isPackage && primaryTab === 'set'"
              :artifact-id="id"
              :target="exportTarget"
            />
            <FeaturesArtifactsPackageReleasesPane
              v-else-if="isPackage && primaryTab === 'releases'"
              :package-name="String(art?.name ?? '')"
              @published="() => refreshArtifact()"
            />
            <FeaturesArtifactsPackagePinsEditor
              v-else-if="isPackage && primaryTab === 'pins'"
              v-model:pins="packagePins"
              :busy="busy"
              hide-actions
              @save="saveContent"
              @reset="resetContent"
            />
            <FeaturesArtifactsArtifactContentEditor
              v-else
              v-model:content-text="contentText"
              v-model:description="contentDescription"
              :parse-error="contentParseError"
              :busy="busy"
              :artifact-type="String(art?.type ?? '')"
              :embedded-surface="primaryTab === 'raw' ? 'raw' : 'source'"
              :show-surface-toggle="false"
              hide-actions
              @save="saveContent"
              @reset="resetContent"
            />
          </section>

          <aside
            v-show="metaOpen"
            class="artifact-shell__meta"
          >
            <div class="artifact-meta__header">
              <span>{{ t('artifacts.properties') }}</span>
            </div>

            <section class="artifact-meta">
              <label class="artifact-prop">
                <span class="artifact-prop__key">{{ t('artifacts.content.description') }}</span>
                <UTextarea
                  v-model="contentDescription"
                  :rows="2"
                  autoresize
                  class="artifact-prop__control"
                  data-action="artifact.content.description"
                />
              </label>
            </section>

            <section
              v-if="isPackage"
              class="artifact-meta"
            >
              <label class="artifact-prop">
                <span class="artifact-prop__key">{{ t('artifacts.package.changelog') }}</span>
                <UTextarea
                  v-model="packageChangelog"
                  :rows="3"
                  autoresize
                  class="artifact-prop__control"
                  data-action="artifact.package.changelog"
                />
              </label>
            </section>

            <section class="artifact-meta">
              <div class="artifact-meta__row-head">
                <span class="artifact-meta__section">{{ t('artifacts.tagsTitle') }}</span>
                <UButton
                  size="xs"
                  variant="ghost"
                  color="neutral"
                  :label="t('artifacts.saveTags')"
                  :loading="busy"
                  data-action="artifact.metadata.save"
                  @click="saveMetadata"
                />
              </div>
              <label class="artifact-prop artifact-prop--inline">
                <span class="artifact-prop__key">{{ t('artifacts.metadata.domain') }}</span>
                <UInput
                  v-model="metadata.domain"
                  size="xs"
                  class="artifact-prop__control"
                  data-action="artifact.tags.domain"
                />
              </label>
              <label class="artifact-prop artifact-prop--inline">
                <span class="artifact-prop__key">{{ t('artifacts.metadata.stack') }}</span>
                <UInput
                  v-model="metadata.stack"
                  size="xs"
                  class="artifact-prop__control"
                  data-action="artifact.tags.stack"
                />
              </label>
              <label class="artifact-prop artifact-prop--inline">
                <span class="artifact-prop__key">{{ t('artifacts.metadata.skillLevel') }}</span>
                <USelect
                  v-model="metadata.skillLevel"
                  size="xs"
                  :items="skillLevelOptions"
                  class="artifact-prop__control"
                  data-action="artifact.tags.skillLevel"
                />
              </label>
              <label class="artifact-prop artifact-prop--inline">
                <span class="artifact-prop__key">{{ t('artifacts.metadata.riskTolerance') }}</span>
                <USelect
                  v-model="metadata.riskTolerance"
                  size="xs"
                  :items="riskOptions"
                  class="artifact-prop__control"
                  data-action="artifact.tags.risk"
                />
              </label>
              <label class="artifact-prop artifact-prop--inline">
                <span class="artifact-prop__key">{{ t('artifacts.metadata.responsibility') }}</span>
                <USelect
                  v-model="metadata.responsibility"
                  size="xs"
                  :items="responsibilityOptions"
                  class="artifact-prop__control"
                  data-action="artifact.tags.responsibility"
                />
              </label>
              <label class="artifact-prop artifact-prop--inline">
                <span class="artifact-prop__key">{{ t('artifacts.refsReasonShort') }}</span>
                <UInput
                  v-model="metadataReason"
                  size="xs"
                  class="artifact-prop__control"
                  data-action="artifact.tags.reason"
                />
              </label>
            </section>

            <section class="artifact-meta">
              <span class="artifact-meta__section">{{ t('feedback.title') }}</span>
              <FeaturesArtifactsFeedbackPanel :artifact-id="id" />
            </section>

            <section
              v-if="!isPackage && art?.name"
              class="artifact-meta"
            >
              <span class="artifact-meta__section">{{ t('contract.title') }}</span>
              <FeaturesArtifactsAtomRegistryPanel
                :kind="atomKind"
                :name="String(art?.name)"
              />
            </section>

            <section class="artifact-meta">
              <span class="artifact-meta__section">{{ t('tabs.versions') }}</span>
              <FeaturesArtifactsVersionTable
                compact
                :versions="((versions as { versions?: Array<Record<string, unknown>> })?.versions) ?? []"
              />
            </section>

            <section class="artifact-meta artifact-meta--flush">
              <button
                type="button"
                class="artifact-meta__disclosure"
                data-action="artifact.tab.provenance"
                :aria-expanded="provenanceOpen"
                @click="provenanceOpen = !provenanceOpen"
              >
                <span>{{ t('tabs.provenance') }}</span>
                <UIcon :name="provenanceOpen ? 'i-lucide-chevron-up' : 'i-lucide-chevron-down'" />
              </button>
              <div
                v-show="provenanceOpen"
                class="artifact-meta__body"
              >
                <FeaturesArtifactsProvenancePanel :data="provenance as Record<string, unknown>" />
              </div>
            </section>
          </aside>
        </div>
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
            @click="showConfirmPromote = false; transition('published')"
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

      <UModal
        :open="showConfirmArchive"
        :title="t('artifacts.confirmArchive')"
        :description="t('artifacts.confirmArchiveHint')"
        @update:open="(open) => { if (!open) showConfirmArchive = false }"
      >
        <template #footer>
          <UButton
            variant="ghost"
            :label="t('actions.cancel')"
            @click="showConfirmArchive = false"
          />
          <UButton
            color="neutral"
            :label="t('artifacts.archive')"
            :loading="busy"
            data-action="artifact.archive.confirm"
            @click="showConfirmArchive = false; transition('archived')"
          />
        </template>
      </UModal>
    </template>
  </div>
</template>

<style scoped>
.artifact-page {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.artifact-lifecycle {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  padding: 0.75rem;
  min-width: 14rem;
}

.artifact-shell {
  border: 1px solid var(--ui-border);
  border-radius: 0.5rem;
  background: var(--ui-bg);
  overflow: hidden;
  display: flex;
  flex-direction: column;
  min-height: min(84vh, 54rem);
}

.artifact-shell__titlebar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  min-height: 2.75rem;
  padding: 0.5rem 0.75rem 0.375rem 1rem;
  border-bottom: 1px solid var(--ui-border);
}

.artifact-shell__identity {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
  min-width: 0;
}

.artifact-shell__title {
  margin: 0;
  font-size: 1.0625rem;
  font-weight: 650;
  letter-spacing: -0.025em;
  line-height: 1.25;
  color: var(--ui-text-highlighted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.artifact-shell__chrome {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  min-height: 2.375rem;
  padding: 0 0.5rem 0 0.375rem;
  border-bottom: 1px solid var(--ui-border);
  background: var(--ui-bg);
}

.artifact-shell__tabs {
  display: inline-flex;
  align-items: stretch;
  gap: 0;
  height: 2.5rem;
}

.artifact-shell__tab {
  appearance: none;
  border: 0;
  border-bottom: 2px solid transparent;
  background: transparent;
  color: var(--ui-text-muted);
  font: inherit;
  font-size: 0.8125rem;
  font-weight: 500;
  padding: 0 0.75rem;
  margin-bottom: -1px;
  cursor: pointer;
  transition: color 140ms ease, border-color 140ms ease;
}

.artifact-shell__tab:hover {
  color: var(--ui-text);
}

.artifact-shell__tab--active {
  color: var(--ui-text-highlighted);
  border-bottom-color: var(--ui-primary);
}

.artifact-shell__tab:focus-visible {
  outline: 2px solid var(--ui-primary);
  outline-offset: -2px;
}

.artifact-shell__actions {
  display: flex;
  align-items: center;
  gap: 0.25rem;
  padding-inline-end: 0.25rem;
}

.artifact-shell__target {
  min-width: 9.5rem;
}

.artifact-shell__bump {
  min-width: 5.5rem;
}

.artifact-shell__body {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  align-items: stretch;
  flex: 1;
  min-height: 0;
}

.artifact-shell--meta-open .artifact-shell__body {
  grid-template-columns: minmax(0, 1fr) 17.5rem;
}

@media (max-width: 1024px) {
  .artifact-shell--meta-open .artifact-shell__body {
    grid-template-columns: 1fr;
  }
}

.artifact-shell__main {
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  background: var(--ui-bg);
}

.artifact-shell__meta {
  display: flex;
  flex-direction: column;
  border-inline-start: 1px solid var(--ui-border);
  background: color-mix(in oklab, var(--ui-bg-muted) 40%, var(--ui-bg));
  overflow: auto;
}

@media (max-width: 1024px) {
  .artifact-shell__meta {
    border-inline-start: 0;
    border-top: 1px solid var(--ui-border);
    max-height: 22rem;
  }
}

.artifact-meta__header {
  display: flex;
  align-items: center;
  min-height: 2.25rem;
  padding: 0 0.875rem;
  border-bottom: 1px solid var(--ui-border);
  font-size: 0.6875rem;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: var(--ui-text-dimmed);
}

.artifact-meta {
  display: flex;
  flex-direction: column;
  gap: 0.375rem;
  padding: 0.75rem 0.875rem;
  border-bottom: 1px solid color-mix(in oklab, var(--ui-border) 80%, transparent);
}

.artifact-meta--flush {
  padding-top: 0.25rem;
  padding-bottom: 0.5rem;
  border-bottom: 0;
}

.artifact-meta__section {
  font-size: 0.6875rem;
  font-weight: 600;
  color: var(--ui-text-muted);
}

.artifact-meta__row-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  margin-bottom: 0.125rem;
}

.artifact-prop {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.artifact-prop--inline {
  display: grid;
  grid-template-columns: 5.25rem minmax(0, 1fr);
  align-items: center;
  gap: 0.5rem;
}

.artifact-prop__key {
  font-size: 0.75rem;
  color: var(--ui-text-muted);
  line-height: 1.2;
}

.artifact-prop__control {
  min-width: 0;
  width: 100%;
}

.artifact-meta__disclosure {
  appearance: none;
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  border: 0;
  background: transparent;
  color: var(--ui-text-muted);
  font: inherit;
  font-size: 0.6875rem;
  font-weight: 600;
  padding: 0.375rem 0;
  cursor: pointer;
}

.artifact-meta__disclosure:hover {
  color: var(--ui-text);
}

.artifact-meta__body {
  padding: 0.25rem 0 0.5rem;
}
</style>
