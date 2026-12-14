<script setup lang="ts">
import { pluginName } from '~/composables/packageExport'
import {
  PIN_ROLE_AGENTS_MD,
  AGENTS_MD_FILE,
  aliasValid,
  pinExportPath,
  serializePackagePins,
  type PackagePin
} from '~/composables/packagePins'

/**
 * Package wizard: identity → atoms → AGENTS.md → naming → review.
 * Produces one draft package whose pins carry alias (bundle file name) and,
 * for the root instructions prompt, role `agents-md`.
 */

type Kind = 'skill' | 'rule' | 'prompt' | 'tool'
type Atom = {
  id: string
  name: string
  kind: Kind
  version: string
  description: string
  delivery?: string
  status: string
}

const { t } = useI18n()
const api = useAesApi()
const toast = useToast()
const router = useRouter()

usePageChrome(computed(() => t('packageWizard.title')))

const STEPS = ['identity', 'atoms', 'agents', 'naming', 'review'] as const
type Step = typeof STEPS[number]
const step = ref(0)
const current = computed<Step>(() => STEPS[step.value] ?? 'identity')

const stepItems = computed(() => STEPS.map((s, i) => ({
  value: s,
  title: t(`packageWizard.steps.${s}`),
  // Steps ahead of the current one are reached with «Next» only.
  disabled: i > step.value,
  icon: {
    identity: 'i-lucide-package',
    atoms: 'i-lucide-boxes',
    agents: 'i-lucide-file-text',
    naming: 'i-lucide-tag',
    review: 'i-lucide-check-circle'
  }[s]
})))

// --- step 1: identity ---
const name = ref('')
const description = ref('')
const tagsRaw = ref('')
const normalizedName = computed(() => pluginName(name.value))
const nameValid = computed(() => name.value.trim() !== '' && normalizedName.value === name.value.trim())
const tags = computed(() => tagsRaw.value.split(/[,\s]+/).map(s => s.trim()).filter(Boolean))
const identityValid = computed(() => nameValid.value && description.value.trim() !== '')

// --- step 2: atoms ---
const KINDS: Kind[] = ['skill', 'rule', 'prompt', 'tool']
const TYPE_BY_KIND: Record<Kind, string> = {
  skill: 'ARTIFACT_TYPE_SKILL',
  rule: 'ARTIFACT_TYPE_RULE',
  prompt: 'ARTIFACT_TYPE_PROMPT',
  tool: 'ARTIFACT_TYPE_TOOL'
}
const activeKind = ref<Kind>('skill')
const catalog = ref<Record<Kind, Atom[]>>({ skill: [], rule: [], prompt: [], tool: [] })
const loading = ref<Record<Kind, boolean>>({ skill: false, rule: false, prompt: false, tool: false })
const atomQuery = ref('')
const selected = ref<Map<string, Atom>>(new Map())

async function loadKind(kind: Kind) {
  if (catalog.value[kind].length || loading.value[kind]) return
  loading.value[kind] = true
  try {
    const res = await api.artifacts({ page_size: 200, status: 'ARTIFACT_STATUS_PUBLISHED', type: TYPE_BY_KIND[kind] }) as { artifacts?: Array<Record<string, unknown>> }
    catalog.value[kind] = (res.artifacts ?? [])
      .filter(a => String((a.content as Record<string, unknown> | undefined)?.catalog_kind ?? kind) === kind)
      .map(a => ({
        id: String(a.id ?? ''),
        name: String(a.name ?? ''),
        kind,
        version: String(a.version ?? ''),
        description: String(a.description ?? ''),
        delivery: kind === 'prompt' ? String((a.content as Record<string, unknown> | undefined)?.delivery ?? 'command') : undefined,
        status: String(a.status ?? '')
      }))
      .sort((a, b) => a.name.localeCompare(b.name))
  } finally {
    loading.value[kind] = false
  }
}

watch(activeKind, kind => loadKind(kind), { immediate: true })

const atomsFiltered = computed(() => {
  const q = atomQuery.value.trim().toLowerCase()
  return catalog.value[activeKind.value].filter(a => !q || a.name.toLowerCase().includes(q) || a.description.toLowerCase().includes(q))
})

function toggleAtom(atom: Atom) {
  const next = new Map(selected.value)
  if (next.has(atom.name)) next.delete(atom.name)
  else next.set(atom.name, atom)
  selected.value = next
}

const selectedList = computed(() => [...selected.value.values()])
const selectedByKind = computed(() => KINDS.map(k => ({ kind: k, n: selectedList.value.filter(a => a.kind === k).length })).filter(x => x.n > 0))
const agentCount = computed(() => selectedList.value.filter(a => a.kind === 'prompt' && a.delivery === 'agent').length)

// --- step 3: AGENTS.md ---
type AgentsMode = 'none' | 'existing' | 'inline'
const agentsMode = ref<AgentsMode>('none')
const agentsPrompt = ref<Atom | null>(null)
const agentsBody = ref('')
const agentsQuery = ref('')

const promptCandidates = computed(() => {
  const q = agentsQuery.value.trim().toLowerCase()
  return catalog.value.prompt.filter(p => !q || p.name.toLowerCase().includes(q) || p.description.toLowerCase().includes(q))
})
watch(agentsMode, (m) => {
  if (m === 'existing') loadKind('prompt')
  if (m === 'inline' && !agentsBody.value) agentsBody.value = `# ${normalizedName.value || 'package'}\n\n`
})
const inlineAgentsName = computed(() => `${normalizedName.value}-agents-md`)
const agentsValid = computed(() => {
  if (agentsMode.value === 'existing') return agentsPrompt.value !== null
  if (agentsMode.value === 'inline') return agentsBody.value.trim() !== ''
  return true
})

// --- step 4: naming ---
const aliases = ref<Record<string, string>>({})
function aliasOf(atom: Atom) {
  return aliases.value[atom.name] ?? ''
}
function setAlias(atom: Atom, value: string) {
  aliases.value = { ...aliases.value, [atom.name]: value.trim() }
}
const aliasErrors = computed(() => selectedList.value.filter(a => !aliasValid(aliasOf(a))).map(a => a.name))
const aliasDuplicates = computed(() => {
  const seen = new Map<string, number>()
  for (const a of selectedList.value) {
    const key = `${a.kind}:${aliasOf(a) || a.name}`
    seen.set(key, (seen.get(key) ?? 0) + 1)
  }
  return [...seen.entries()].filter(([, n]) => n > 1).map(([k]) => k)
})
const namingValid = computed(() => aliasErrors.value.length === 0 && aliasDuplicates.value.length === 0)

// --- pins & review ---
const pins = computed<PackagePin[]>(() => {
  const out: PackagePin[] = selectedList.value.map(a => ({
    kind: a.kind, id: a.name, version: a.version, alias: aliasOf(a) || undefined
  }))
  if (agentsMode.value === 'existing' && agentsPrompt.value) {
    const p = agentsPrompt.value
    out.push({ kind: 'prompt', id: p.name, version: p.version, role: PIN_ROLE_AGENTS_MD })
  }
  if (agentsMode.value === 'inline') {
    out.push({ kind: 'prompt', id: inlineAgentsName.value, version: '0.1.0', role: PIN_ROLE_AGENTS_MD })
  }
  return out
})

const bundlePaths = computed(() => {
  const deliveryOf = (id: string) => selected.value.get(id)?.delivery
  return pins.value.map(p => pinExportPath(p, deliveryOf(p.id))).filter((v, i, arr) => arr.indexOf(v) === i).sort()
})

const stepValid = computed(() => ({
  identity: identityValid.value,
  atoms: pins.value.length > 0 || agentsMode.value !== 'none',
  agents: agentsValid.value,
  naming: namingValid.value,
  review: true
}[current.value]))

const canNext = computed(() => step.value < STEPS.length - 1 && stepValid.value)
function next() {
  if (canNext.value) step.value++
}
function back() {
  if (step.value > 0) step.value--
}
function goTo(i: number) {
  // Only completed steps are reachable by clicking the stepper.
  if (i <= step.value) step.value = i
}

// --- create ---
const busy = ref(false)
const created = ref<{ id: string, name: string } | null>(null)

async function create() {
  if (busy.value) return
  busy.value = true
  const slug = normalizedName.value
  try {
    if (agentsMode.value === 'inline') {
      await api.upsertArtifact({
        artifact: {
          name: inlineAgentsName.value,
          type: 'ARTIFACT_TYPE_PROMPT',
          status: 'ARTIFACT_STATUS_DRAFT',
          riskLevel: 'RISK_LEVEL_LOW',
          version: '0.1.0',
          description: t('packageWizard.agents.inlineDescription', { name: slug }),
          ontologyRefs: ['kind.prompt', ...tags.value],
          content: { catalog_kind: 'prompt', delivery: 'command', body: agentsBody.value.trim() + '\n', variables: [] },
          provenance: { createdBy: 'admin-ui' }
        },
        refreshMetadata: true
      })
    }
    const res = await api.upsertArtifact({
      artifact: {
        name: slug,
        type: 'ARTIFACT_TYPE_PACKAGE',
        status: 'ARTIFACT_STATUS_DRAFT',
        riskLevel: 'RISK_LEVEL_LOW',
        version: '0.1.0',
        description: description.value.trim(),
        ontologyRefs: ['kind.package', ...tags.value],
        content: { catalog_kind: 'package', pins: serializePackagePins(pins.value), changelog: '' },
        provenance: { createdBy: 'admin-ui' }
      },
      refreshMetadata: true
    }) as { artifact?: { id?: string, name?: string } }
    created.value = { id: String(res.artifact?.id ?? ''), name: String(res.artifact?.name ?? slug) }
    toast.add({ title: t('artifacts.create.created'), description: slug, color: 'success' })
    if (created.value.id) router.push(`/artifacts/${created.value.id}`)
  } catch (e) {
    const err = e as { data?: { detail?: string, message?: string }, message?: string }
    toast.add({
      title: t('artifacts.create.failed'),
      description: err.data?.detail || err.data?.message || err.message || String(e),
      color: 'error'
    })
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div
    class="wizard"
    data-action="packages.wizard"
  >
    <UStepper
      :model-value="step"
      :items="stepItems"
      size="sm"
      class="wizard__stepper"
      @update:model-value="goTo(Number($event))"
    />

    <UCard :ui="{ body: 'wizard__body' }">
      <!-- 1 · Identity -->
      <form
        v-if="current === 'identity'"
        class="wizard__form"
        data-action="packages.wizard.identity"
        @submit.prevent="next"
      >
        <UFormField
          :label="t('artifacts.create.name')"
          :hint="t('artifacts.create.nameHint')"
          :error="name && !nameValid ? normalizedName : undefined"
          required
        >
          <UInput
            v-model="name"
            autofocus
            placeholder="frontend-harness"
            class="w-full"
            data-action="packages.wizard.name"
          />
        </UFormField>
        <UFormField
          :label="t('artifacts.create.description')"
          required
        >
          <UTextarea
            v-model="description"
            :rows="3"
            autoresize
            class="w-full"
            data-action="packages.wizard.description"
          />
        </UFormField>
        <UFormField
          :label="t('packageWizard.tags')"
          :hint="t('packageWizard.tagsHint')"
        >
          <UInput
            v-model="tagsRaw"
            placeholder="domain.frontend, role.frontend-dev"
            class="w-full"
            data-action="packages.wizard.tags"
          />
        </UFormField>
      </form>

      <!-- 2 · Atoms -->
      <div
        v-else-if="current === 'atoms'"
        class="atoms"
        data-action="packages.wizard.atoms"
      >
        <div class="atoms__browser">
          <div class="atoms__tabs">
            <UButton
              v-for="k in KINDS"
              :key="k"
              size="xs"
              :variant="activeKind === k ? 'solid' : 'ghost'"
              :color="activeKind === k ? 'primary' : 'neutral'"
              :label="k"
              :data-action="`packages.wizard.kind.${k}`"
              @click="activeKind = k"
            />
            <UInput
              v-model="atomQuery"
              size="xs"
              icon="i-lucide-search"
              :placeholder="t('artifacts.package.pickerSearch')"
              class="atoms__search"
              data-action="packages.wizard.atoms.search"
            />
          </div>
          <div class="atoms__list">
            <div
              v-if="loading[activeKind]"
              class="atoms__empty"
            >
              …
            </div>
            <div
              v-else-if="!atomsFiltered.length"
              class="atoms__empty"
            >
              {{ t('artifacts.package.pickerEmpty') }}
            </div>
            <label
              v-for="atom in atomsFiltered"
              v-else
              :key="atom.id"
              class="atom"
              :class="{ 'atom--on': selected.has(atom.name) }"
              :data-atom="atom.name"
              data-action="packages.wizard.atom"
            >
              <UCheckbox
                :model-value="selected.has(atom.name)"
                @update:model-value="toggleAtom(atom)"
              />
              <span class="atom__name">{{ atom.name }}</span>
              <UBadge
                v-if="atom.delivery"
                :label="atom.delivery"
                size="sm"
                variant="subtle"
                color="neutral"
              />
              <span class="atom__ver">@{{ atom.version }}</span>
              <span class="atom__desc">{{ atom.description }}</span>
            </label>
          </div>
        </div>
        <aside
          class="atoms__cart"
          data-action="packages.wizard.selected"
        >
          <div class="atoms__cart-head">
            {{ t('artifacts.package.pinCount', { n: selectedList.length }) }}
            <span
              v-if="agentCount"
              class="atoms__cart-hint"
            >· {{ t('packageWizard.agentsCount', { n: agentCount }) }}</span>
          </div>
          <div
            v-for="group in selectedByKind"
            :key="group.kind"
            class="atoms__cart-group"
          >
            <span class="atoms__cart-kind">{{ group.kind }} · {{ group.n }}</span>
            <button
              v-for="atom in selectedList.filter(a => a.kind === group.kind)"
              :key="atom.name"
              type="button"
              class="atoms__cart-item"
              :title="t('actions.remove')"
              data-action="packages.wizard.unselect"
              @click="toggleAtom(atom)"
            >
              <span class="atom__name">{{ atom.name }}</span>
              <UIcon name="i-lucide-x" />
            </button>
          </div>
          <div
            v-if="!selectedList.length"
            class="atoms__empty"
          >
            {{ t('artifacts.package.noPins') }}
          </div>
        </aside>
      </div>

      <!-- 3 · AGENTS.md -->
      <div
        v-else-if="current === 'agents'"
        class="agents"
        data-action="packages.wizard.agents"
      >
        <URadioGroup
          v-model="agentsMode"
          :items="[
            { value: 'none', label: t('packageWizard.agents.none') },
            { value: 'existing', label: t('packageWizard.agents.existing') },
            { value: 'inline', label: t('packageWizard.agents.inline') }
          ]"
          orientation="horizontal"
          data-action="packages.wizard.agents.mode"
        />
        <div
          v-if="agentsMode === 'existing'"
          class="agents__pick"
        >
          <UInput
            v-model="agentsQuery"
            size="sm"
            icon="i-lucide-search"
            :placeholder="t('artifacts.package.pickerSearch')"
            data-action="packages.wizard.agents.search"
          />
          <div class="atoms__list agents__list">
            <div
              v-if="loading.prompt"
              class="atoms__empty"
            >
              …
            </div>
            <label
              v-for="p in promptCandidates"
              v-else
              :key="p.id"
              class="atom"
              :class="{ 'atom--on': agentsPrompt?.name === p.name }"
              :data-atom="p.name"
              data-action="packages.wizard.agents.prompt"
            >
              <input
                type="radio"
                name="agents-prompt"
                :checked="agentsPrompt?.name === p.name"
                @change="agentsPrompt = p"
              >
              <span class="atom__name">{{ p.name }}</span>
              <span class="atom__ver">@{{ p.version }}</span>
              <span class="atom__desc">{{ p.description }}</span>
            </label>
          </div>
        </div>
        <UFormField
          v-else-if="agentsMode === 'inline'"
          :label="inlineAgentsName"
          :hint="t('packageWizard.agents.inlineHint')"
        >
          <UTextarea
            v-model="agentsBody"
            :rows="14"
            class="w-full agents__editor"
            data-action="packages.wizard.agents.body"
          />
        </UFormField>
      </div>

      <!-- 4 · Naming -->
      <div
        v-else-if="current === 'naming'"
        class="naming"
        data-action="packages.wizard.naming"
      >
        <table class="naming__table">
          <thead>
            <tr>
              <th>{{ t('artifacts.package.colKind') }}</th>
              <th>{{ t('artifacts.package.colId') }}</th>
              <th>{{ t('artifacts.package.colAlias') }}</th>
              <th>{{ t('packageWizard.path') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="atom in selectedList"
              :key="atom.name"
              :data-atom="atom.name"
            >
              <td>
                <UBadge
                  :label="atom.kind"
                  color="neutral"
                  variant="subtle"
                  size="sm"
                />
              </td>
              <td class="mono">
                {{ atom.name }}
              </td>
              <td>
                <UInput
                  v-if="atom.kind !== 'tool'"
                  size="xs"
                  :model-value="aliasOf(atom)"
                  :placeholder="atom.name"
                  :color="aliasValid(aliasOf(atom)) ? undefined : 'error'"
                  data-action="packages.wizard.alias"
                  @update:model-value="setAlias(atom, String($event ?? ''))"
                />
              </td>
              <td class="mono naming__path">
                {{ pinExportPath({ kind: atom.kind, id: atom.name, version: atom.version, alias: aliasOf(atom) }, atom.delivery) }}
              </td>
            </tr>
            <tr
              v-if="agentsMode !== 'none'"
              class="naming__agents"
            >
              <td>
                <UBadge
                  label="prompt"
                  color="neutral"
                  variant="subtle"
                  size="sm"
                />
              </td>
              <td class="mono">
                {{ agentsMode === 'inline' ? inlineAgentsName : agentsPrompt?.name }}
              </td>
              <td />
              <td class="mono naming__path">
                {{ AGENTS_MD_FILE }}
              </td>
            </tr>
          </tbody>
        </table>
        <UAlert
          v-if="aliasDuplicates.length"
          color="warning"
          variant="subtle"
          icon="i-lucide-triangle-alert"
          :title="t('packageWizard.duplicatePaths')"
          :description="aliasDuplicates.join(', ')"
        />
      </div>

      <!-- 5 · Review -->
      <div
        v-else
        class="review"
        data-action="packages.wizard.review"
      >
        <dl class="review__meta">
          <dt>{{ t('artifacts.create.name') }}</dt>
          <dd class="mono">
            {{ normalizedName }}
          </dd>
          <dt>{{ t('artifacts.create.description') }}</dt>
          <dd>{{ description }}</dd>
          <dt>{{ t('packageWizard.tags') }}</dt>
          <dd>
            <UBadge
              v-for="tag in tags"
              :key="tag"
              :label="tag"
              size="sm"
              variant="subtle"
              color="neutral"
              class="mr-1"
            />
            <span
              v-if="!tags.length"
              class="review__none"
            >—</span>
          </dd>
          <dt>{{ t('artifacts.package.pinCount', { n: pins.length }) }}</dt>
          <dd>
            <ul
              class="review__tree mono"
              data-action="packages.wizard.review.tree"
            >
              <li
                v-for="p in bundlePaths"
                :key="p"
              >
                {{ p }}
              </li>
            </ul>
          </dd>
        </dl>
        <UAlert
          v-if="agentsMode === 'inline'"
          color="info"
          variant="subtle"
          icon="i-lucide-info"
          :title="t('packageWizard.review.inlineDraft', { name: inlineAgentsName })"
        />
      </div>

      <template #footer>
        <div class="wizard__nav">
          <UButton
            variant="ghost"
            color="neutral"
            :label="t('actions.back')"
            :disabled="step === 0 || busy"
            data-action="packages.wizard.back"
            @click="back"
          />
          <UButton
            v-if="current !== 'review'"
            :label="t('actions.next')"
            :disabled="!canNext"
            data-action="packages.wizard.next"
            @click="next"
          />
          <UButton
            v-else
            :label="t('artifacts.create.submit')"
            :loading="busy"
            icon="i-lucide-check"
            data-action="packages.wizard.create"
            @click="create"
          />
        </div>
      </template>
    </UCard>
  </div>
</template>

<style scoped>
.wizard {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  max-width: 68rem;
}

.wizard__nav {
  display: flex;
  justify-content: space-between;
}

.wizard__form {
  display: flex;
  flex-direction: column;
  gap: 0.875rem;
  max-width: 34rem;
}

.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 0.8125rem;
}

/* atoms */
.atoms {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 16rem;
  gap: 1rem;
  min-height: 24rem;
}

.atoms__tabs {
  display: flex;
  align-items: center;
  gap: 0.25rem;
  margin-bottom: 0.5rem;
}

.atoms__search {
  margin-left: auto;
  width: 14rem;
}

.atoms__list {
  display: flex;
  flex-direction: column;
  max-height: 24rem;
  overflow: auto;
  border: 1px solid var(--ui-border);
  border-radius: 0.5rem;
}

.atom {
  display: grid;
  grid-template-columns: auto minmax(8rem, auto) auto auto minmax(0, 1fr);
  align-items: center;
  gap: 0.5rem;
  padding: 0.375rem 0.625rem;
  border-bottom: 1px solid color-mix(in oklab, var(--ui-border) 85%, transparent);
  cursor: pointer;
  font-size: 0.8125rem;
}

.atom:last-child {
  border-bottom: 0;
}

.atom:hover {
  background: color-mix(in oklab, var(--ui-bg-muted) 45%, transparent);
}

.atom--on {
  background: color-mix(in oklab, var(--ui-primary) 8%, transparent);
}

.atom__name {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  white-space: nowrap;
}

.atom__ver {
  color: var(--ui-text-dimmed);
  font-size: 0.75rem;
}

.atom__desc {
  color: var(--ui-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.atoms__empty {
  padding: 1.5rem;
  text-align: center;
  color: var(--ui-text-muted);
  font-size: 0.8125rem;
}

.atoms__cart {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  padding: 0.75rem;
  border: 1px solid var(--ui-border);
  border-radius: 0.5rem;
  background: color-mix(in oklab, var(--ui-bg-muted) 30%, var(--ui-bg));
  font-size: 0.8125rem;
}

.atoms__cart-head {
  font-weight: 600;
}

.atoms__cart-hint {
  color: var(--ui-text-muted);
  font-weight: 400;
}

.atoms__cart-group {
  display: flex;
  flex-direction: column;
  gap: 0.125rem;
}

.atoms__cart-kind {
  font-size: 0.6875rem;
  text-transform: uppercase;
  letter-spacing: 0.03em;
  color: var(--ui-text-dimmed);
}

.atoms__cart-item {
  appearance: none;
  border: 0;
  background: transparent;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.375rem;
  padding: 0.125rem 0.25rem;
  border-radius: 0.25rem;
  cursor: pointer;
  text-align: left;
}

.atoms__cart-item:hover {
  background: color-mix(in oklab, var(--ui-bg-muted) 60%, transparent);
}

/* agents */
.agents {
  display: flex;
  flex-direction: column;
  gap: 0.875rem;
}

.agents__pick {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.agents__list {
  max-height: 20rem;
}

.agents__editor {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}

/* naming */
.naming {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.naming__table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.8125rem;
}

.naming__table th,
.naming__table td {
  padding: 0.5rem 0.625rem;
  text-align: left;
  border-bottom: 1px solid color-mix(in oklab, var(--ui-border) 85%, transparent);
}

.naming__table th {
  color: var(--ui-text-dimmed);
  font-weight: 600;
  font-size: 0.6875rem;
  letter-spacing: 0.03em;
  text-transform: uppercase;
}

.naming__path {
  color: var(--ui-text-muted);
}

.naming__agents td {
  background: color-mix(in oklab, var(--ui-primary) 6%, transparent);
}

/* review */
.review {
  display: flex;
  flex-direction: column;
  gap: 0.875rem;
}

.review__meta {
  display: grid;
  grid-template-columns: 10rem minmax(0, 1fr);
  gap: 0.5rem 1rem;
  font-size: 0.8125rem;
}

.review__meta dt {
  color: var(--ui-text-muted);
}

.review__none {
  color: var(--ui-text-dimmed);
}

.review__tree {
  margin: 0;
  padding: 0.5rem 0.75rem;
  list-style: none;
  border: 1px solid var(--ui-border);
  border-radius: 0.5rem;
  background: color-mix(in oklab, var(--ui-bg-muted) 30%, var(--ui-bg));
}
</style>
