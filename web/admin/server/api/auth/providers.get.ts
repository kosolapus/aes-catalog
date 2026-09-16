import { listProviderDescriptors } from '../../auth/registry'
import { isAuthEnabled } from '../../utils/auth'

export default defineEventHandler((event) => {
  return {
    enabled: isAuthEnabled(event),
    providers: listProviderDescriptors(event)
  }
})
