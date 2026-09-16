<script setup lang="ts">
const { t } = useI18n()
const route = useRoute()

type ProviderInfo = { id: string, labelKey: string }

const username = ref('')
const password = ref('')
const loading = ref(false)
const errorMsg = ref('')

const { data: authConfig } = await useFetch<{ enabled: boolean, providers: ProviderInfo[] }>('/api/auth/providers')

if (!authConfig.value?.enabled) {
  await navigateTo('/')
}

const providers = computed(() => authConfig.value?.providers ?? [])
const hasOidc = computed(() => providers.value.some(p => p.id === 'oidc'))
const hasLocal = computed(() => providers.value.some(p => p.id === 'local'))

async function loginLocal() {
  loading.value = true
  errorMsg.value = ''
  try {
    await $fetch('/api/auth/login', {
      method: 'POST',
      body: { provider: 'local', username: username.value, password: password.value }
    })
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    await navigateTo(redirect)
  } catch {
    errorMsg.value = t('auth.loginFailed')
  } finally {
    loading.value = false
  }
}

function loginOidc() {
  window.location.href = '/api/auth/oidc/start'
}
</script>

<template>
  <div class="login-page">
    <UCard class="login-page__card">
      <template #header>
        <h1 class="login-page__title">
          {{ t('auth.login') }}
        </h1>
      </template>

      <UAlert
        v-if="errorMsg"
        color="error"
        :title="errorMsg"
        class="login-page__error"
      />

      <div class="login-page__providers">
        <UButton
          v-if="hasOidc"
          block
          size="lg"
          icon="i-lucide-building-2"
          :label="t('auth.providers.oidc')"
          data-action="login.sso"
          @click="loginOidc"
        />

        <form
          v-if="hasLocal"
          class="login-page__form"
          data-action="login.form"
          @submit.prevent="loginLocal"
        >
          <UInput
            v-model="username"
            :placeholder="t('auth.username')"
            autocomplete="username"
            data-action="login.username"
          />
          <UInput
            v-model="password"
            type="password"
            :placeholder="t('auth.password')"
            autocomplete="current-password"
            data-action="login.password"
          />
          <UButton
            type="submit"
            block
            :loading="loading"
            :label="t('auth.providers.local')"
            data-action="login.submit"
          />
        </form>
      </div>
    </UCard>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 1.5rem;
  background: var(--ui-bg-muted);
}

.login-page__card {
  width: 100%;
  max-width: 24rem;
}

.login-page__title {
  font-size: 1.25rem;
  font-weight: 600;
}

.login-page__error {
  margin-bottom: 1rem;
}

.login-page__providers {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.login-page__form {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}
</style>
