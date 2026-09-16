import type { H3Event } from 'h3'
import type { AuthProvider, ProviderDescriptor, ProviderId } from './types'
import { enabledProviderIds } from './config'
import { apiKeyProvider } from './providers/api-key'
import { localProvider } from './providers/local'
import { oidcProvider } from './providers/oidc'

const all: Record<ProviderId, AuthProvider> = {
  oidc: oidcProvider,
  local: localProvider,
  api_key: apiKeyProvider
}

export function getProviders(event: H3Event): AuthProvider[] {
  return enabledProviderIds(event)
    .map(id => all[id as ProviderId])
    .filter(Boolean)
}

export function getProvider(event: H3Event, id: ProviderId): AuthProvider | undefined {
  if (!enabledProviderIds(event).includes(id)) return undefined
  return all[id]
}

export function listProviderDescriptors(event: H3Event): ProviderDescriptor[] {
  const labelKeys: Record<ProviderId, string> = {
    oidc: 'auth.providers.oidc',
    local: 'auth.providers.local',
    api_key: 'auth.providers.apiKey'
  }
  return getProviders(event)
    .filter(p => p.showInLoginUi)
    .map(p => ({
      id: p.id,
      labelKey: labelKeys[p.id],
      showInLoginUi: p.showInLoginUi,
      supportsBrowserLogin: p.supportsBrowserLogin
    }))
}

export async function authenticateWithProviders(
  event: H3Event,
  credential: string
): Promise<import('./types').AuthSession | null> {
  for (const provider of getProviders(event)) {
    const session = await provider.authenticate(credential, event)
    if (session) return session
  }
  return null
}
