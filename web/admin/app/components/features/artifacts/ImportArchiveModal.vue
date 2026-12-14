<script setup lang="ts">
type ImportItem = { name: string, kind: string, action: string, version?: string, source_path?: string }
type ImportPackage = { name: string, action: string, version?: string, id?: string, pins: string[], items: ImportItem[] }
type ImportReport = { format: string, dry_run: boolean, packages: ImportPackage[], warnings?: string[] }

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{
  'update:open': [open: boolean]
  'imported': [report: ImportReport]
}>()

const { t } = useI18n()
const api = useAesApi()
const toast = useToast()

const file = ref<File | null>(null)
const prefix = ref('')
const packageName = ref('')
const refs = ref('')
const busy = ref(false)
const report = ref<ImportReport | null>(null)
const failure = ref('')

watch(() => props.open, (open) => {
  if (!open) return
  file.value = null
  report.value = null
  failure.value = ''
})

function onFile(event: Event) {
  const input = event.target as HTMLInputElement
  file.value = input.files?.[0] ?? null
  report.value = null
  failure.value = ''
}

async function run(dryRun: boolean) {
  if (!file.value) {
    failure.value = t('packagesPage.import.empty')
    return
  }
  busy.value = true
  failure.value = ''
  try {
    const query: Record<string, string | boolean> = { dry_run: dryRun, actor: 'admin-ui' }
    if (prefix.value.trim()) query.prefix = prefix.value.trim()
    if (packageName.value.trim()) query.package = packageName.value.trim()
    if (refs.value.trim()) query.refs = refs.value.trim()
    const res = await api.importArchive(file.value, query) as ImportReport
    report.value = res
    if (!dryRun) {
      toast.add({ title: t('packagesPage.import.done'), color: 'success' })
      emit('imported', res)
    }
  } catch (e) {
    const err = e as { data?: { detail?: string, message?: string }, message?: string }
    failure.value = err.data?.detail || err.data?.message || err.message || String(e)
  } finally {
    busy.value = false
  }
}

const actionColor: Record<string, 'success' | 'warning' | 'neutral'> = {
  create: 'success',
  update: 'warning',
  unchanged: 'neutral'
}
</script>

<template>
  <UModal
    :open="open"
    :title="t('packagesPage.import.title')"
    :ui="{ content: 'max-w-2xl' }"
    @update:open="emit('update:open', $event)"
  >
    <template #body>
      <div
        class="import-form"
        data-action="packages.import.form"
      >
        <UFormField
          :label="t('packagesPage.import.file')"
          :hint="t('packagesPage.import.fileHint')"
          required
        >
          <input
            type="file"
            accept=".zip,application/zip"
            class="import-form__file"
            data-action="packages.import.file"
            @change="onFile"
          >
        </UFormField>
        <div class="import-form__grid">
          <UFormField
            :label="t('packagesPage.import.prefix')"
            :hint="t('packagesPage.import.prefixHint')"
          >
            <UInput
              v-model="prefix"
              size="sm"
              placeholder="dsc-"
              class="w-full"
              data-action="packages.import.prefix"
            />
          </UFormField>
          <UFormField
            :label="t('packagesPage.import.packageName')"
            :hint="t('packagesPage.import.packageNameHint')"
          >
            <UInput
              v-model="packageName"
              size="sm"
              class="w-full"
              data-action="packages.import.package"
            />
          </UFormField>
        </div>
        <UFormField
          :label="t('packagesPage.import.refs')"
          :hint="t('packagesPage.import.refsHint')"
        >
          <UInput
            v-model="refs"
            size="sm"
            placeholder="role.ai-sdlc, source.dsc"
            class="w-full"
            data-action="packages.import.refs"
          />
        </UFormField>

        <UAlert
          v-if="failure"
          color="error"
          :title="t('packagesPage.import.failed')"
          :description="failure"
          data-action="packages.import.error"
        />

        <section
          v-if="report"
          class="import-report"
          data-action="packages.import.report"
          :data-dry-run="report.dry_run"
        >
          <header class="import-report__head">
            <span>{{ t('packagesPage.import.reportTitle') }}</span>
            <UBadge
              :label="report.format"
              color="neutral"
              variant="subtle"
              size="sm"
            />
            <UBadge
              v-if="report.dry_run"
              :label="t('packagesPage.import.dryRun')"
              color="warning"
              variant="subtle"
              size="sm"
            />
          </header>
          <div
            v-for="pkg in report.packages"
            :key="pkg.name"
            class="import-report__pkg"
          >
            <div class="import-report__pkg-head">
              <span class="import-report__mono">{{ pkg.name }}<template v-if="pkg.version">@{{ pkg.version }}</template></span>
              <UBadge
                :label="pkg.action"
                :color="actionColor[pkg.action] ?? 'neutral'"
                variant="subtle"
                size="sm"
              />
              <UButton
                v-if="pkg.id && !report.dry_run"
                :to="`/artifacts/${pkg.id}`"
                size="xs"
                variant="link"
                :label="t('actions.open')"
                data-action="packages.import.open"
              />
            </div>
            <ul class="import-report__items">
              <li
                v-for="item in pkg.items"
                :key="item.name"
                class="import-report__item"
              >
                <UBadge
                  :label="item.kind"
                  color="neutral"
                  variant="outline"
                  size="sm"
                />
                <span class="import-report__mono">{{ item.name }}<template v-if="item.version">@{{ item.version }}</template></span>
                <UBadge
                  :label="item.action"
                  :color="actionColor[item.action] ?? 'neutral'"
                  variant="subtle"
                  size="sm"
                />
              </li>
            </ul>
          </div>
          <UAlert
            v-if="report.warnings?.length"
            color="warning"
            variant="subtle"
            :title="t('packagesPage.import.warnings')"
            :description="report.warnings.join('\n')"
          />
        </section>
      </div>
    </template>
    <template #footer>
      <UButton
        variant="ghost"
        :label="t('actions.cancel')"
        @click="emit('update:open', false)"
      />
      <UButton
        variant="outline"
        color="neutral"
        :label="t('packagesPage.import.preview')"
        :loading="busy"
        :disabled="!file"
        data-action="packages.import.dryRun"
        @click="run(true)"
      />
      <UButton
        :label="t('packagesPage.import.run')"
        :loading="busy"
        :disabled="!file"
        data-action="packages.import.submit"
        @click="run(false)"
      />
    </template>
  </UModal>
</template>

<style scoped>
.import-form {
  display: flex;
  flex-direction: column;
  gap: 0.875rem;
}

.import-form__grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.75rem;
}

.import-form__file {
  font-size: 0.8125rem;
}

.import-report {
  display: flex;
  flex-direction: column;
  gap: 0.625rem;
  padding: 0.75rem;
  border: 1px solid var(--ui-border);
  border-radius: 0.5rem;
  background: color-mix(in oklab, var(--ui-bg-muted) 35%, var(--ui-bg));
}

.import-report__head {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.8125rem;
  font-weight: 600;
}

.import-report__pkg-head {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.8125rem;
}

.import-report__items {
  list-style: none;
  margin: 0.375rem 0 0;
  padding: 0 0 0 0.75rem;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.import-report__item {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.75rem;
}

.import-report__mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}

@media (max-width: 640px) {
  .import-form__grid {
    grid-template-columns: 1fr;
  }
}
</style>
