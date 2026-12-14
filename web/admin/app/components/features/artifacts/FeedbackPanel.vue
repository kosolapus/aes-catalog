<script setup lang="ts">
/**
 * Rating (1..5 stars, one per operator) and comments for an atom.
 * Reads /api/artifacts/{id}/feedback; writes PUT rating, POST comments.
 */
export type Feedback = {
  artifact_id: string
  rating: { average: number, count: number, mine?: { score: number, note?: string } | null }
  comments: Array<{ id: string, version: string, revision?: string, actor: string, body: string, created_at: string }>
}

const props = defineProps<{
  artifactId: string
}>()

const { t } = useI18n()
const api = useAesApi()
const toast = useToast()

const feedback = ref<Feedback | null>(null)
const loading = ref(false)
const saving = ref(false)
const hover = ref(0)
const draft = ref('')

async function load() {
  if (!props.artifactId) return
  loading.value = true
  try {
    feedback.value = await api.artifactFeedback(props.artifactId) as Feedback
  } catch {
    feedback.value = null
  } finally {
    loading.value = false
  }
}

watch(() => props.artifactId, load, { immediate: true })

const mine = computed(() => feedback.value?.rating.mine?.score ?? 0)
const average = computed(() => feedback.value?.rating.average ?? 0)
const count = computed(() => feedback.value?.rating.count ?? 0)
const comments = computed(() => feedback.value?.comments ?? [])

async function rate(score: number) {
  if (saving.value) return
  saving.value = true
  try {
    const summary = await api.rateArtifact(props.artifactId, { score }) as Feedback['rating']
    if (feedback.value) feedback.value = { ...feedback.value, rating: summary }
    else await load()
  } catch (e) {
    toast.add({ title: t('feedback.failed'), description: e instanceof Error ? e.message : String(e), color: 'error' })
  } finally {
    saving.value = false
  }
}

async function comment() {
  const body = draft.value.trim()
  if (!body || saving.value) return
  saving.value = true
  try {
    const created = await api.commentArtifact(props.artifactId, { body }) as Feedback['comments'][number]
    draft.value = ''
    if (feedback.value) feedback.value = { ...feedback.value, comments: [...feedback.value.comments, created] }
    else await load()
  } catch (e) {
    toast.add({ title: t('feedback.failed'), description: e instanceof Error ? e.message : String(e), color: 'error' })
  } finally {
    saving.value = false
  }
}

function shortDate(iso: string) {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? '' : d.toLocaleDateString(undefined, { day: '2-digit', month: 'short' })
}
</script>

<template>
  <div
    class="feedback"
    data-action="artifact.feedback"
  >
    <div class="feedback__rating">
      <div
        class="stars"
        role="radiogroup"
        :aria-label="t('feedback.rate')"
        data-action="artifact.feedback.stars"
        @mouseleave="hover = 0"
      >
        <button
          v-for="n in 5"
          :key="n"
          type="button"
          role="radio"
          class="star"
          :class="{ 'star--on': n <= (hover || mine), 'star--avg': !hover && !mine && n <= Math.round(average) }"
          :aria-checked="n === mine"
          :aria-label="String(n)"
          :disabled="saving"
          :data-score="n"
          data-action="artifact.feedback.star"
          @mouseenter="hover = n"
          @click="rate(n)"
        >
          <UIcon name="i-lucide-star" />
        </button>
      </div>
      <span
        class="feedback__summary"
        data-action="artifact.feedback.summary"
      >
        <template v-if="count">{{ average.toFixed(1) }} · {{ t('feedback.votes', { n: count }) }}</template>
        <template v-else>{{ t('feedback.noVotes') }}</template>
      </span>
    </div>

    <ul
      v-if="comments.length"
      class="comments"
      data-action="artifact.feedback.comments"
    >
      <li
        v-for="c in comments"
        :key="c.id"
        class="comment"
      >
        <div class="comment__head">
          <span class="comment__actor">{{ c.actor }}</span>
          <span
            class="comment__meta"
            :title="c.revision || c.version"
          >{{ c.revision ? `@${c.revision.slice(0, 7)}` : c.version }} · {{ shortDate(c.created_at) }}</span>
        </div>
        <p class="comment__body">
          {{ c.body }}
        </p>
      </li>
    </ul>

    <form
      class="comment-form"
      @submit.prevent="comment"
    >
      <UTextarea
        v-model="draft"
        :rows="2"
        autoresize
        size="sm"
        :placeholder="t('feedback.commentPlaceholder')"
        class="comment-form__input"
        data-action="artifact.feedback.comment"
      />
      <UButton
        type="submit"
        size="xs"
        variant="soft"
        icon="i-lucide-send"
        :label="t('feedback.send')"
        :loading="saving"
        :disabled="!draft.trim()"
        data-action="artifact.feedback.send"
      />
    </form>
  </div>
</template>

<style scoped>
.feedback {
  display: flex;
  flex-direction: column;
  gap: 0.625rem;
}

.feedback__rating {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.stars {
  display: inline-flex;
  gap: 0.125rem;
}

.star {
  appearance: none;
  border: 0;
  background: transparent;
  padding: 0;
  cursor: pointer;
  color: var(--ui-text-dimmed);
  font-size: 1rem;
  line-height: 1;
  transition: color 100ms ease, transform 100ms ease;
}

.star:hover {
  transform: scale(1.1);
}

.star--avg {
  color: color-mix(in oklab, var(--ui-warning) 55%, var(--ui-text-dimmed));
}

.star--on {
  color: var(--ui-warning);
}

.feedback__summary {
  font-size: 0.75rem;
  color: var(--ui-text-muted);
}

.comments {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  max-height: 16rem;
  overflow: auto;
}

.comment {
  display: flex;
  flex-direction: column;
  gap: 0.125rem;
  padding: 0.375rem 0.5rem;
  border-radius: 0.375rem;
  background: color-mix(in oklab, var(--ui-bg-muted) 40%, transparent);
  font-size: 0.75rem;
}

.comment__head {
  display: flex;
  justify-content: space-between;
  gap: 0.5rem;
}

.comment__actor {
  font-weight: 600;
}

.comment__meta {
  color: var(--ui-text-dimmed);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}

.comment__body {
  margin: 0;
  white-space: pre-wrap;
}

.comment-form {
  display: flex;
  flex-direction: column;
  gap: 0.375rem;
  align-items: flex-end;
}

.comment-form__input {
  width: 100%;
}
</style>
