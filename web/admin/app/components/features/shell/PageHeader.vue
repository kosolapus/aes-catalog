<script setup lang="ts">
const props = defineProps<{
  title?: string
}>()

const routeTitle = useRoutePageTitle()
const { pageTitle, hidePageHeader } = usePageChrome()

const heading = computed(() => {
  const explicit = props.title || pageTitle.value
  if (explicit?.trim()) return explicit.trim()
  return routeTitle.value
})

const visible = computed(() => !hidePageHeader.value && Boolean(heading.value?.trim()))
</script>

<template>
  <header
    v-if="visible"
    class="page-header"
    data-section="page-header"
  >
    <h1 class="page-header__title">
      {{ heading }}
    </h1>
    <div
      v-if="$slots.default"
      class="page-header__extra"
    >
      <slot />
    </div>
  </header>
</template>

<style scoped>
.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  margin-bottom: 0.75rem;
}

.page-header__title {
  font-size: 1.25rem;
  font-weight: 650;
  line-height: 1.25;
  letter-spacing: -0.025em;
}

.page-header__extra {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  flex-shrink: 0;
}
</style>
