export function usePageChrome(title?: MaybeRef<string | undefined>) {
  const pageTitle = useState<string>('admin-page-title', () => '')
  const hidePageHeader = useState<boolean>('admin-hide-page-header', () => false)

  if (title) {
    watch(
      () => toValue(title),
      (value) => {
        pageTitle.value = value ?? ''
      },
      { immediate: true }
    )
  }

  return { pageTitle, hidePageHeader }
}

export function useRoutePageTitle() {
  const { t } = useI18n()
  const route = useRoute()

  return computed(() => {
    const path = route.path
    if (path.startsWith('/artifacts/')) return t('pages.artifactDetail')
    if (path === '/artifacts') return t('pages.artifacts')
    if (path === '/rules') return t('pages.rules')
    if (path === '/skills') return t('pages.skills')
    if (path === '/prompts') return t('pages.prompts')
    if (path === '/packages') return t('pages.packages')
    if (path === '/openspec') return t('pages.openspec')
    if (path === '/ontology') return t('pages.ontology')
    if (path === '/tool-sources') return t('pages.toolSources')
    if (path.startsWith('/tool-sources/')) return t('pages.cachedTools')
    if (path === '/audit') return t('pages.audit')
    if (path === '/settings') return t('pages.settings')
    return t('pages.artifacts')
  })
}
