export default defineAppConfig({
  ui: {
    colors: {
      primary: 'emerald',
      neutral: 'zinc',
      success: 'emerald',
      warning: 'amber',
      error: 'rose',
      info: 'sky'
    },
    dashboardGroup: {
      base: 'fixed inset-0 flex overflow-hidden bg-zinc-100/90 dark:bg-zinc-950'
    },
    dashboardSidebar: {
      slots: {
        root: 'border-e border-zinc-200/80 dark:border-zinc-800 bg-white dark:bg-zinc-900',
        header: 'border-b border-zinc-200/70 dark:border-zinc-800',
        body: 'gap-3 py-3',
        footer: 'border-t border-zinc-200/70 dark:border-zinc-800'
      }
    },
    dashboardPanel: {
      slots: {
        root: 'flex-1 min-w-0 bg-transparent',
        body: 'gap-6'
      }
    },
    dashboardNavbar: {
      slots: {
        root: 'h-14 shrink-0 border-b border-zinc-200/80 dark:border-zinc-800 bg-white dark:bg-zinc-900 px-4 sm:px-6',
        title: 'text-base font-semibold tracking-tight text-highlighted'
      }
    },
    navigationMenu: {
      slots: {
        link: 'rounded-lg px-3 py-2 text-sm font-medium transition-colors',
        linkLeadingIcon: 'size-4 shrink-0 opacity-80',
        linkLabel: 'truncate'
      },
      variants: {
        active: {
          true: {
            link: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400'
          },
          false: {
            link: 'text-zinc-600 dark:text-zinc-400 hover:bg-zinc-100 dark:hover:bg-zinc-800/80 hover:text-zinc-900 dark:hover:text-zinc-100'
          }
        }
      }
    },
    card: {
      slots: {
        root: 'rounded-2xl ring-1 ring-zinc-200/80 dark:ring-zinc-800 bg-white dark:bg-zinc-900/80 shadow-sm',
        header: 'px-5 py-3.5 border-b border-zinc-200/70 dark:border-zinc-800 text-sm font-semibold text-zinc-800 dark:text-zinc-100',
        body: 'px-5 py-4',
        footer: 'px-5 py-3 border-t border-zinc-200/70 dark:border-zinc-800'
      }
    },
    table: {
      slots: {
        root: 'rounded-2xl ring-1 ring-zinc-200/80 dark:ring-zinc-800 overflow-hidden bg-white dark:bg-zinc-900/80',
        thead: 'bg-zinc-50 dark:bg-zinc-900',
        th: 'text-[0.6875rem] font-semibold uppercase tracking-[0.06em] text-zinc-500 dark:text-zinc-400',
        td: 'text-sm text-zinc-700 dark:text-zinc-300'
      }
    },
    badge: {
      slots: {
        base: 'rounded-full font-medium text-xs'
      }
    },
    button: {
      slots: {
        base: 'rounded-lg font-medium'
      }
    },
    alert: {
      slots: {
        root: 'rounded-xl ring-1 ring-zinc-200/80 dark:ring-zinc-800'
      }
    },
    input: {
      slots: {
        root: 'rounded-lg'
      }
    }
  }
})
