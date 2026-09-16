type PaletteItem = {
  label: string
  icon?: string
  to?: string
  onSelect?: () => void
}

type PaletteGroup = {
  id: string
  label: string
  items: PaletteItem[]
}

export function useAdminShortcuts() {
  const { t } = useI18n()
  const router = useRouter()
  const paletteOpen = useState('admin-palette-open', () => false)
  const refreshing = useState('admin-refreshing', () => false)

  const navItems = computed<PaletteItem[]>(() => [
    { label: t('nav.artifacts'), icon: 'i-lucide-box', to: '/artifacts' },
    { label: t('nav.rules'), icon: 'i-lucide-book-marked', to: '/rules' },
    { label: t('nav.skills'), icon: 'i-lucide-sparkles', to: '/skills' },
    { label: t('nav.prompts'), icon: 'i-lucide-message-square-text', to: '/prompts' },
    { label: t('nav.packages'), icon: 'i-lucide-package', to: '/packages' },
    { label: t('nav.openspec'), icon: 'i-lucide-file-stack', to: '/openspec' },
    { label: t('nav.ontology'), icon: 'i-lucide-network', to: '/ontology' },
    { label: t('nav.toolSources'), icon: 'i-lucide-plug', to: '/tool-sources' },
    { label: t('nav.audit'), icon: 'i-lucide-scroll-text', to: '/audit' },
    { label: t('nav.settings'), icon: 'i-lucide-settings', to: '/settings' }
  ])

  const paletteGroups = computed<PaletteGroup[]>(() => [
    {
      id: 'nav',
      label: t('shortcuts.navigation'),
      items: navItems.value
    }
  ])

  function go(path: string) {
    router.push(path)
  }

  defineShortcuts({
    'g-a': { handler: () => go('/artifacts') },
    'g-o': { handler: () => go('/ontology') },
    'g-t': { handler: () => go('/tool-sources') },
    'g-u': { handler: () => go('/audit') },
    'g-s': { handler: () => go('/settings') }
  })

  async function withRefresh<T>(fn: () => Promise<T>): Promise<T> {
    refreshing.value = true
    try {
      return await fn()
    } finally {
      refreshing.value = false
    }
  }

  return { paletteOpen, paletteGroups, refreshing, withRefresh }
}
