// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  modules: ['@nuxt/eslint', '@nuxt/ui', '@nuxtjs/i18n'],

  ssr: process.env.NUXT_E2E !== '1',

  devtools: { enabled: true },

  css: ['~/assets/css/main.css'],

  colorMode: {
    preference: 'light'
  },

  runtimeConfig: {
    aesOntologyUrl: process.env.AES_ONTOLOGY_URL || 'http://localhost:8181',
    aesRepositoryUrl: process.env.AES_REPOSITORY_URL || 'http://localhost:8182',
    aesValidationUrl: process.env.AES_VALIDATION_URL || 'http://localhost:8185',
    aesRegistryUrl: process.env.AES_REGISTRY_URL || 'http://localhost:8186',
    aesTelemetryUrl: process.env.AES_TELEMETRY_URL || 'http://localhost:8187',
    aesProjectionUrl: process.env.NUXT_AES_PROJECTION_URL || process.env.AES_PROJECTION_URL || 'http://localhost:8183',
    llmBaseUrl: process.env.AES_EXPERIMENT_LLM_BASE_URL || process.env.AES_GATEWAY_LLM_BASE_URL || '',
    llmModel: process.env.AES_EXPERIMENT_LLM_MODEL || process.env.AES_GATEWAY_LLM_MODEL || '',
    embedderKind: process.env.AES_PROJECTION_EMBEDDER || 'static',
    embedderApiUrl: process.env.AES_PROJECTION_EMBEDDER_API_URL || '',
    embedderModel: process.env.AES_PROJECTION_EMBEDDER_MODEL || '',
    authMode: process.env.NUXT_AES_AUTH_MODE || '',
    authProviders: process.env.NUXT_AES_AUTH_PROVIDERS || '',
    authLocalUsers: process.env.NUXT_AES_AUTH_LOCAL_USERS || '',
    authSessionSecret: process.env.NUXT_AES_AUTH_SESSION_SECRET || '',
    adminApiKeys: process.env.NUXT_AES_ADMIN_API_KEYS || process.env.AES_ADMIN_API_KEYS || '',
    adminOidcIssuer: process.env.NUXT_AES_ADMIN_OIDC_ISSUER || process.env.AES_ADMIN_OIDC_ISSUER || '',
    adminOidcAudience: process.env.NUXT_AES_ADMIN_OIDC_AUDIENCE || process.env.AES_ADMIN_OIDC_AUDIENCE || '',
    adminOidcClientId: process.env.NUXT_AES_ADMIN_OIDC_CLIENT_ID || process.env.AES_ADMIN_OIDC_CLIENT_ID || '',
    adminOidcClientSecret: process.env.NUXT_AES_ADMIN_OIDC_CLIENT_SECRET || process.env.AES_ADMIN_OIDC_CLIENT_SECRET || '',
    public: {
      appName: 'AES Admin',
      authEnabled: process.env.NUXT_PUBLIC_AUTH_ENABLED === 'true'
    }
  },

  compatibilityDate: '2026-06-30',

  eslint: {
    config: {
      stylistic: {
        commaDangle: 'never',
        braceStyle: '1tbs'
      }
    }
  },

  i18n: {
    locales: [
      { code: 'en', name: 'English', file: 'en.json' },
      { code: 'ru', name: 'Русский', file: 'ru.json' }
    ],
    defaultLocale: 'en',
    strategy: 'no_prefix',
    langDir: 'locales'
  }
})
