<script setup lang="ts">
import { PIN_ROLE_AGENTS_MD, aliasValid, type PackagePin } from '~/composables/packagePins'

export type { PackagePin }

const props = defineProps<{
  pins: PackagePin[]
  busy?: boolean
  hideActions?: boolean
}>()

const emit = defineEmits<{
  'update:pins': [pins: PackagePin[]]
  'save': []
  'reset': []
}>()

const { t } = useI18n()

const query = ref('')
const draftKind = ref('skill')
const draftId = ref('')
const draftVersion = ref('')

const kindOptions = [
  { label: 'skill', value: 'skill' },
  { label: 'rule', value: 'rule' },
  { label: 'prompt', value: 'prompt' },
  { label: 'tool', value: 'tool' },
  { label: 'openspec_change', value: 'openspec_change' }
]

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return props.pins
  return props.pins.filter(p =>
    p.id.toLowerCase().includes(q)
    || p.kind.toLowerCase().includes(q)
    || p.version.toLowerCase().includes(q)
    || (p.alias ?? '').toLowerCase().includes(q)
  )
})

function removeAt(indexInFiltered: number) {
  const target = filtered.value[indexInFiltered]
  if (!target) return
  emit('update:pins', props.pins.filter(p => !(p.kind === target.kind && p.id === target.id && p.version === target.version)))
}

function addPin() {
  const kind = draftKind.value.trim()
  const id = draftId.value.trim()
  const version = draftVersion.value.trim()
  if (!kind || !id) return
  const next = [...props.pins]
  const existing = next.findIndex(p => p.kind === kind && p.id === id)
  if (existing >= 0) {
    next[existing] = { kind, id, version }
  } else {
    next.push({ kind, id, version })
  }
  emit('update:pins', next)
  draftId.value = ''
  draftVersion.value = ''
}

function updatePin(indexInAll: number, patch: Partial<PackagePin>) {
  const next = props.pins.map((p, i) => (i === indexInAll ? { ...p, ...patch } : p))
  emit('update:pins', next)
}

/** AGENTS.md is a single slot: switching it on moves the role to this pin. */
function setAgentsMd(indexInAll: number, on: boolean) {
  const next = props.pins.map((p, i) => {
    if (i === indexInAll) return { ...p, role: on ? PIN_ROLE_AGENTS_MD : undefined }
    if (on && p.role === PIN_ROLE_AGENTS_MD) return { ...p, role: undefined }
    return p
  })
  emit('update:pins', next)
}

function indexInAll(pin: PackagePin): number {
  return props.pins.findIndex(p => p.kind === pin.kind && p.id === pin.id && p.version === pin.version)
}

/** Catalog picker: approved atoms of the draft kind, pinned at their current version. */
const api = useAesApi()
const pickerOpen = ref(false)
const pickerQuery = ref('')
const pickerLoading = ref(false)
const pickerItems = ref<Array<{ id: string, name: string, version: string, description: string }>>([])

const TYPE_BY_KIND: Record<string, string> = {
  skill: 'ARTIFACT_TYPE_SKILL',
  rule: 'ARTIFACT_TYPE_RULE',
  prompt: 'ARTIFACT_TYPE_PROMPT',
  tool: 'ARTIFACT_TYPE_TOOL',
  openspec_change: 'ARTIFACT_TYPE_PROMPT'
}

async function loadPicker() {
  pickerLoading.value = true
  try {
    const query: Record<string, string | number> = { page_size: 200, status: 'ARTIFACT_STATUS_PUBLISHED' }
    if (draftKind.value === 'openspec_change') query.catalog_kind = 'openspec_change'
    else if (draftKind.value === 'tool') query.type = TYPE_BY_KIND.tool!
    else query.type = TYPE_BY_KIND[draftKind.value] ?? ''
    const res = await api.artifacts(query) as { artifacts?: Array<Record<string, unknown>> }
    pickerItems.value = (res.artifacts ?? []).map(a => ({
      id: String(a.id ?? ''),
      name: String(a.name ?? ''),
      version: String(a.version ?? ''),
      description: String(a.description ?? '')
    })).sort((a, b) => a.name.localeCompare(b.name))
  } catch {
    pickerItems.value = []
  } finally {
    pickerLoading.value = false
  }
}

watch([pickerOpen, draftKind], ([open]) => {
  if (open) loadPicker()
})

const pinnedIds = computed(() => new Set(props.pins.filter(p => p.kind === draftKind.value).map(p => p.id)))

const pickerFiltered = computed(() => {
  const q = pickerQuery.value.trim().toLowerCase()
  return pickerItems.value.filter(i => !q || i.name.toLowerCase().includes(q) || i.description.toLowerCase().includes(q))
})

function pickAtom(item: { name: string, version: string }) {
  const next = [...props.pins]
  const existing = next.findIndex(p => p.kind === draftKind.value && p.id === item.name)
  const pin = { kind: draftKind.value, id: item.name, version: item.version }
  if (existing >= 0) next[existing] = pin
  else next.push(pin)
  emit('update:pins', next)
}
</script>

<template>
  <div
    class="pins-editor"
    data-action="artifact.package.pins"
  >
    <div class="pins-editor__toolbar">
      <div class="pins-editor__title">
        {{ t('artifacts.package.pinCount', { n: pins.length }) }}
      </div>
      <div
        v-if="!hideActions"
        class="pins-editor__actions"
      >
        <UButton
          size="sm"
          :label="t('actions.save')"
          :loading="busy"
          data-action="artifact.content.save"
          @click="emit('save')"
        />
        <UButton
          size="sm"
          variant="ghost"
          :label="t('artifacts.content.reset')"
          :disabled="busy"
          data-action="artifact.content.reset"
          @click="emit('reset')"
        />
      </div>
    </div>

    <UInput
      v-model="query"
      size="sm"
      icon="i-lucide-search"
      :placeholder="t('artifacts.package.searchPins')"
      data-action="artifact.package.pins.search"
      class="pins-editor__search"
    />

    <div class="pins-editor__table-wrap">
      <table class="pins-editor__table">
        <thead>
          <tr>
            <th>{{ t('artifacts.package.colKind') }}</th>
            <th>{{ t('artifacts.package.colId') }}</th>
            <th>{{ t('artifacts.package.colVersion') }}</th>
            <th>{{ t('artifacts.package.colAlias') }}</th>
            <th>AGENTS.md</th>
            <th />
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="(pin, i) in filtered"
            :key="`${pin.kind}:${pin.id}@${pin.version}-${i}`"
          >
            <td>
              <UBadge
                :label="pin.kind"
                color="neutral"
                variant="subtle"
                size="sm"
              />
            </td>
            <td class="pins-editor__mono">
              {{ pin.id }}
            </td>
            <td>
              <UInput
                size="xs"
                :model-value="pin.version"
                class="pins-editor__ver"
                data-action="artifact.package.pin.version"
                @update:model-value="updatePin(indexInAll(pin), { version: String($event ?? '') })"
              />
            </td>
            <td>
              <UInput
                v-if="pin.kind !== 'tool'"
                size="xs"
                :model-value="pin.alias ?? ''"
                :placeholder="pin.id"
                :color="aliasValid(pin.alias ?? '') ? undefined : 'error'"
                class="pins-editor__alias"
                data-action="artifact.package.pin.alias"
                @update:model-value="updatePin(indexInAll(pin), { alias: String($event ?? '').trim() || undefined })"
              />
            </td>
            <td>
              <UCheckbox
                v-if="pin.kind === 'prompt'"
                :model-value="pin.role === PIN_ROLE_AGENTS_MD"
                :title="t('artifacts.package.agentsMdHint')"
                data-action="artifact.package.pin.agentsMd"
                @update:model-value="setAgentsMd(indexInAll(pin), $event === true)"
              />
            </td>
            <td>
              <UButton
                size="xs"
                variant="ghost"
                color="error"
                icon="i-lucide-trash-2"
                data-action="artifact.package.pin.remove"
                @click="removeAt(i)"
              />
            </td>
          </tr>
          <tr v-if="!filtered.length">
            <td
              colspan="6"
              class="pins-editor__empty"
            >
              {{ t('artifacts.package.noPins') }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="pins-editor__add">
      <USelect
        v-model="draftKind"
        :items="kindOptions"
        size="sm"
        data-action="artifact.package.pin.kind"
      />
      <UInput
        v-model="draftId"
        size="sm"
        :placeholder="t('artifacts.package.pinId')"
        data-action="artifact.package.pin.id"
      />
      <UInput
        v-model="draftVersion"
        size="sm"
        placeholder="0.1.0"
        class="pins-editor__ver"
        data-action="artifact.package.pin.versionDraft"
      />
      <UButton
        size="sm"
        variant="soft"
        icon="i-lucide-plus"
        :label="t('artifacts.package.addPin')"
        data-action="artifact.package.pin.add"
        @click="addPin"
      />
      <UPopover v-model:open="pickerOpen">
        <UButton
          size="sm"
          variant="outline"
          color="neutral"
          icon="i-lucide-library"
          :label="t('artifacts.package.pickAtom')"
          data-action="artifact.package.pin.pick"
        />
        <template #content>
          <div
            class="pins-picker"
            data-action="artifact.package.picker"
          >
            <UInput
              v-model="pickerQuery"
              size="sm"
              icon="i-lucide-search"
              :placeholder="t('artifacts.package.pickerSearch')"
              data-action="artifact.package.picker.search"
            />
            <div class="pins-picker__list">
              <div
                v-if="pickerLoading"
                class="pins-picker__empty"
              >
                …
              </div>
              <div
                v-else-if="!pickerFiltered.length"
                class="pins-picker__empty"
              >
                {{ t('artifacts.package.pickerEmpty') }}
              </div>
              <button
                v-for="item in pickerFiltered"
                v-else
                :key="item.id"
                type="button"
                class="pins-picker__item"
                :class="{ 'pins-picker__item--pinned': pinnedIds.has(item.name) }"
                :data-atom="item.name"
                data-action="artifact.package.picker.item"
                @click="pickAtom(item)"
              >
                <span class="pins-picker__name">{{ item.name }}</span>
                <span class="pins-picker__ver">@{{ item.version }}</span>
                <UIcon
                  v-if="pinnedIds.has(item.name)"
                  name="i-lucide-check"
                  class="pins-picker__check"
                />
              </button>
            </div>
          </div>
        </template>
      </UPopover>
    </div>
  </div>
</template>

<style scoped>
.pins-editor {
  display: flex;
  flex-direction: column;
  gap: 0;
  min-width: 0;
  min-height: 28rem;
  height: 100%;
}

.pins-editor__toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  min-height: 2.25rem;
  padding: 0 1rem;
  border-bottom: 1px solid var(--ui-border);
}

.pins-editor__title {
  font-size: 0.8125rem;
  font-weight: 600;
  letter-spacing: -0.01em;
  color: var(--ui-text-muted);
}

.pins-editor__actions {
  display: flex;
  gap: 0.375rem;
}

.pins-editor__search {
  margin: 0.75rem 1rem 0;
  max-width: 16rem;
}

.pins-editor__table-wrap {
  margin: 0.75rem 0 0;
  overflow: auto;
  max-height: min(56vh, 34rem);
  flex: 1;
  border-top: 1px solid var(--ui-border);
  border-bottom: 1px solid var(--ui-border);
}

.pins-editor__table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.8125rem;
}

.pins-editor__table th,
.pins-editor__table td {
  padding: 0.5rem 1rem;
  text-align: left;
  border-bottom: 1px solid color-mix(in oklab, var(--ui-border) 85%, transparent);
  vertical-align: middle;
}

.pins-editor__table tbody tr:last-child td {
  border-bottom: 0;
}

.pins-editor__table th {
  color: var(--ui-text-dimmed);
  font-weight: 600;
  font-size: 0.6875rem;
  letter-spacing: 0.03em;
  text-transform: uppercase;
  background: color-mix(in oklab, var(--ui-bg-muted) 40%, var(--ui-bg));
  position: sticky;
  top: 0;
}

.pins-editor__table tbody tr {
  transition: background-color 120ms ease;
}

.pins-editor__table tbody tr:hover {
  background: color-mix(in oklab, var(--ui-bg-muted) 45%, transparent);
}

.pins-editor__mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}

.pins-editor__ver {
  max-width: 7rem;
}

.pins-editor__alias {
  max-width: 11rem;
}

.pins-editor__empty {
  color: var(--ui-text-muted);
  text-align: center;
  padding: 1.5rem !important;
}

.pins-editor__add {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
  padding: 0.75rem 1rem;
  background: color-mix(in oklab, var(--ui-bg-muted) 30%, var(--ui-bg));
}

.pins-picker {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  width: 22rem;
  padding: 0.625rem;
}

.pins-picker__list {
  max-height: 18rem;
  overflow: auto;
  display: flex;
  flex-direction: column;
}

.pins-picker__item {
  appearance: none;
  border: 0;
  background: transparent;
  display: flex;
  align-items: center;
  gap: 0.375rem;
  padding: 0.375rem 0.5rem;
  border-radius: 0.375rem;
  font-size: 0.8125rem;
  text-align: left;
  cursor: pointer;
}

.pins-picker__item:hover {
  background: color-mix(in oklab, var(--ui-bg-muted) 60%, transparent);
}

.pins-picker__item--pinned {
  color: var(--ui-text-muted);
}

.pins-picker__name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}

.pins-picker__ver {
  color: var(--ui-text-dimmed);
  font-size: 0.75rem;
}

.pins-picker__check {
  color: var(--ui-success);
}

.pins-picker__empty {
  padding: 1rem;
  text-align: center;
  color: var(--ui-text-muted);
  font-size: 0.8125rem;
}
</style>
