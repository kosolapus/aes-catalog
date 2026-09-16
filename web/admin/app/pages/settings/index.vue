<script setup lang="ts">
const { t } = useI18n()
const api = useAesApi()
const toast = useToast()

usePageChrome(computed(() => t('pages.settings')))

const reindexing = ref(false)

async function reindexEmbeddings() {
  reindexing.value = true
  try {
    const res = await api.reindexArtifacts() as { reindexed?: number }
    toast.add({
      title: `${t('settings.reindexOk')} · ${res.reindexed ?? 0}`,
      color: 'success'
    })
  } catch (e: unknown) {
    const err = e as { data?: { message?: string }, message?: string }
    toast.add({
      title: t('settings.reindexFailed'),
      description: err.data?.message ?? err.message ?? String(e),
      color: 'error'
    })
  } finally {
    reindexing.value = false
  }
}
</script>

<template>
  <div class="settings-page space-y-6">
    <UCard>
      <template #header>
        <h2 class="text-base font-semibold">
          {{ t('settings.ops') }}
        </h2>
      </template>
      <div class="flex flex-wrap gap-3">
        <UButton
          data-action="settings.reindex"
          :loading="reindexing"
          @click="reindexEmbeddings"
        >
          {{ t('settings.reindex') }}
        </UButton>
      </div>
    </UCard>
  </div>
</template>
