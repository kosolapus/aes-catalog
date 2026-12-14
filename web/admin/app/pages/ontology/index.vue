<script setup lang="ts">
const { t } = useI18n()

usePageChrome(computed(() => t('pages.ontology')))

const activeTab = ref('graph')

const hubTabs = computed(() => [
  { label: t('ontology.tabs.graph'), value: 'graph', action: 'ontology.tab.graph' },
  { label: t('ontology.tabs.schemas'), value: 'entity-types', action: 'ontology.tab.schemas' },
  { label: t('ontology.tabs.domains'), value: 'domains', action: 'ontology.tab.domains' }
])
</script>

<template>
  <div class="ontology-page">
    <div
      class="ontology-page__tabs"
      role="tablist"
    >
      <UButton
        v-for="tab in hubTabs"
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

    <FeaturesOntologyGraphPanel v-if="activeTab === 'graph'" />
    <FeaturesOntologyEntityTypesPanel v-else-if="activeTab === 'entity-types'" />
    <FeaturesOntologyTaxonomyPanel v-else-if="activeTab === 'domains'" />
  </div>
</template>

<style scoped>
.ontology-page {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.ontology-page__tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 0.375rem;
}
</style>
