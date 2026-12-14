<script setup lang="ts">
const { t, locale, locales, setLocale } = useI18n()
const { user, refresh: refreshAuth, logout } = useAuth()
const { paletteOpen, paletteGroups, refreshing } = useAdminShortcuts()

onMounted(() => {
  refreshAuth()
})

const localeItems = computed(() =>
  locales.value.map(l => ({ label: l.name, value: l.code }))
)

const authLabel = computed(() => {
  if (!user.value?.enabled) return t('auth.guest')
  if (!user.value.subject) return t('auth.anonymous')
  return user.value.subject
})

const authRole = computed(() => user.value?.role ?? '')

function onLocaleChange(value: string | { value: string }) {
  const code = typeof value === 'string' ? value : value.value
  setLocale(code as 'en' | 'ru')
}
</script>

<template>
  <UDashboardGroup>
    <UDashboardSidebar
      collapsible
      :ui="{ body: 'px-3' }"
    >
      <template #header="{ collapsed }">
        <FeaturesShellBrandMark :collapsed="collapsed" />
      </template>

      <FeaturesShellAppSidebar />

      <template #footer="{ collapsed }">
        <div
          v-if="!collapsed"
          class="shell-footer"
        >
          <USelectMenu
            :model-value="locale"
            :items="localeItems"
            value-key="value"
            size="sm"
            @update:model-value="onLocaleChange"
          />
        </div>
      </template>
    </UDashboardSidebar>

    <UDashboardPanel>
      <template #header>
        <UDashboardNavbar :toggle="false">
          <template #left>
            <UDashboardSidebarToggle side="left" />
          </template>

          <template #right>
            <UIcon
              v-if="refreshing"
              name="i-lucide-loader-circle"
              class="shell-navbar__refresh animate-spin"
            />
            <UDashboardSearchButton @click="paletteOpen = true" />
            <UChip
              v-if="user?.enabled !== false"
              size="sm"
              color="neutral"
              variant="subtle"
            >
              <span class="shell-navbar__auth">
                <span class="shell-navbar__auth-subject">{{ authLabel }}</span>
                <span
                  v-if="authRole"
                  class="shell-navbar__auth-role"
                >{{ authRole }}</span>
              </span>
            </UChip>
            <UButton
              v-if="user?.enabled && user?.subject"
              size="xs"
              variant="ghost"
              icon="i-lucide-log-out"
              :aria-label="t('auth.logout')"
              @click="logout()"
            />
            <UColorModeButton />
          </template>
        </UDashboardNavbar>
      </template>

      <template #body>
        <main class="shell-main">
          <FeaturesShellPageHeader />
          <slot />
        </main>
      </template>
    </UDashboardPanel>

    <UDashboardSearch
      v-model:open="paletteOpen"
      :groups="paletteGroups"
    />
  </UDashboardGroup>
</template>

<style scoped>
.shell-main {
  width: 100%;
  max-width: 90rem;
  margin-inline: auto;
}

.shell-footer {
  width: 100%;
}

.shell-navbar__refresh {
  width: 1rem;
  height: 1rem;
  color: var(--ui-color-primary-500);
}

.shell-navbar__auth {
  display: flex;
  flex-direction: column;
  line-height: 1.15;
  max-width: 10rem;
}

.shell-navbar__auth-subject {
  font-size: 0.75rem;
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.shell-navbar__auth-role {
  font-size: 0.625rem;
  color: var(--ui-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
</style>
