<script setup lang="ts">
import {
  filesToTreeItems,
  languageForPath,
  type VirtualFiles
} from '~/composables/catalogVirtualFs'
import { atomForPath, parseLockAtoms } from '~/composables/packageExport'
import { DEFAULT_EXPORT_TARGET } from '~/composables/useAesApi'

const props = withDefaults(defineProps<{
  artifactId: string
  target?: string
}>(), {
  target: DEFAULT_EXPORT_TARGET
})

const { t } = useI18n()
const api = useAesApi()

const { data, error, pending } = await useAsyncData(
  () => `package-export-${props.artifactId}-${props.target}`,
  () => api.packageExport(props.artifactId, { target: props.target, drafts: '1' }) as Promise<{
    package?: string
    version?: string
    digest?: string
    target?: string
    files?: Record<string, string>
  }>,
  { watch: [() => props.artifactId, () => props.target] }
)

const files = computed<VirtualFiles>(() => data.value?.files ?? {})
const treeItems = computed(() => filesToTreeItems(files.value))
const fileCount = computed(() => Object.keys(files.value).length)
const paths = computed(() => Object.keys(files.value).sort())
const activePath = ref('')
const lockAtoms = computed(() => parseLockAtoms(files.value['harness.lock']))
const activeAtom = computed(() => atomForPath(lockAtoms.value, activePath.value))

/** Problem+json detail from the export endpoint (validation, unsupported target). */
const errorDetail = computed(() => {
  const e = error.value as { data?: { detail?: string, message?: string }, message?: string } | null
  return e?.data?.detail || e?.data?.message || e?.message || ''
})

watch(paths, (list) => {
  if (!list.length) {
    activePath.value = ''
    return
  }
  if (!list.includes(activePath.value)) {
    activePath.value = list.find(p => p.endsWith('SKILL.md'))
      || list.find(p => p.endsWith('.mdc'))
      || list.find(p => p.endsWith('plugin.json'))
      || list.find(p => p === 'harness.lock')
      || list[0]
      || ''
  }
}, { immediate: true })

const activeText = computed(() => files.value[activePath.value] ?? '')
const activeLanguage = computed(() => languageForPath(activePath.value))
</script>

<template>
  <div
    class="package-bundle"
    data-action="artifact.package.set"
    :data-export-target="target"
  >
    <UAlert
      v-if="error"
      color="error"
      :title="t('artifacts.package.setUnavailable')"
      :description="errorDetail"
      data-action="artifact.package.set.error"
    />
    <div
      v-else
      class="package-bundle__split"
    >
      <FeaturesArtifactsContentCatalogFileTree
        :items="treeItems"
        :selected-path="activePath"
        :kind-label="pending ? '…' : String(fileCount)"
        @select="activePath = $event"
      />
      <div class="package-bundle__pane">
        <div class="package-bundle__pathbar">
          <span class="package-bundle__path">{{ activePath }}</span>
          <template v-if="activeAtom">
            <UBadge
              :label="activeAtom.kind"
              color="neutral"
              variant="subtle"
              size="sm"
            />
            <UButton
              v-if="activeAtom.id"
              :to="`/artifacts/${activeAtom.id}`"
              size="xs"
              variant="link"
              color="neutral"
              trailing-icon="i-lucide-arrow-up-right"
              :label="`${activeAtom.name}@${activeAtom.version}`"
              data-action="artifact.package.set.openAtom"
            />
            <span
              v-else
              class="package-bundle__atom"
            >{{ activeAtom.name }}@{{ activeAtom.version }}</span>
          </template>
        </div>
        <FeaturesArtifactsContentCatalogEditorPane
          v-if="activePath"
          :model-value="activeText"
          :language="activeLanguage"
          :path="activePath"
        />
      </div>
    </div>
  </div>
</template>

<style scoped>
.package-bundle {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
}

.package-bundle__split {
  display: grid;
  grid-template-columns: 16rem minmax(0, 1fr);
  flex: 1;
  min-height: 0;
}

.package-bundle__pane {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.package-bundle__pathbar {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  min-height: 2rem;
  padding: 0 0.875rem;
  border-bottom: 1px solid var(--ui-border);
  font-size: 0.75rem;
}

.package-bundle__path {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  color: var(--ui-text-muted);
}

.package-bundle__atom {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  color: var(--ui-text-dimmed);
}

@media (max-width: 768px) {
  .package-bundle__split {
    grid-template-columns: 1fr;
  }
}
</style>
