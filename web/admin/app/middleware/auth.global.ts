export default defineNuxtRouteMiddleware(async (to) => {
  if (to.path === '/login') return

  const config = await $fetch<{ enabled: boolean }>('/api/auth/providers').catch(() => ({ enabled: false }))
  if (!config.enabled) return

  try {
    await $fetch('/api/auth/me')
  } catch {
    return navigateTo(`/login?redirect=${encodeURIComponent(to.fullPath)}`)
  }
})
