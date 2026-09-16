export function useAuth() {
  const user = useState<{ enabled: boolean, subject: string, role: string, provider?: string } | null>(
    'auth-user',
    () => null
  )

  async function refresh() {
    try {
      user.value = await $fetch('/api/auth/me')
    } catch {
      user.value = { enabled: true, subject: '', role: '' }
    }
  }

  async function logout() {
    await $fetch('/api/auth/logout', { method: 'POST' })
    user.value = null
    await navigateTo('/login')
  }

  const isAuthenticated = computed(() =>
    !user.value?.enabled || Boolean(user.value?.subject)
  )

  return { user, refresh, logout, isAuthenticated }
}
