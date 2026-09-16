export type AdminRole = 'admin' | 'reviewer' | 'agent'

export type ProviderId = 'oidc' | 'local' | 'api_key'

export type AuthMode = 'disabled' | 'required' | 'optional'

export interface AuthSession {
  subject: string
  role: AdminRole
  provider: ProviderId
  idToken?: string
}

export interface AdminAuthInfo {
  subject: string
  role: AdminRole
}

export interface ProviderDescriptor {
  id: ProviderId
  labelKey: string
  showInLoginUi: boolean
  supportsBrowserLogin: boolean
}

export interface AuthProvider {
  id: ProviderId
  showInLoginUi: boolean
  supportsBrowserLogin: boolean
  authenticate(credential: string, event?: import('h3').H3Event): Promise<AuthSession | null>
}
