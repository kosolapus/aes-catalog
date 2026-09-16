<script setup lang="ts">
const { t } = useI18n()

const items = computed(() => [
  { label: t('nav.artifacts'), icon: 'i-lucide-box', to: '/artifacts' },
  { label: t('nav.rules'), icon: 'i-lucide-book-marked', to: '/rules' },
  { label: t('nav.skills'), icon: 'i-lucide-sparkles', to: '/skills' },
  { label: t('nav.prompts'), icon: 'i-lucide-message-square', to: '/prompts' },
  { label: t('nav.packages'), icon: 'i-lucide-package', to: '/packages' },
  { label: t('nav.openspec'), icon: 'i-lucide-file-stack', to: '/openspec' },
  { label: t('nav.ontology'), icon: 'i-lucide-network', to: '/ontology' },
  { label: t('nav.toolSources'), icon: 'i-lucide-plug', to: '/tool-sources' },
  { label: t('nav.audit'), icon: 'i-lucide-scroll-text', to: '/audit' },
  { label: t('nav.settings'), icon: 'i-lucide-settings', to: '/settings' }
])
</script>

<template>
  <nav
    class="sidebar-nav"
    :aria-label="t('nav.main')"
  >
    <UNavigationMenu
      :items="items"
      orientation="vertical"
    />
  </nav>
</template>
