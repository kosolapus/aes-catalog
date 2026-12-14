/** Cursor pagination with page_token history for prev/next navigation. */
export function useCursorPager(pageSize = 50) {
  const pageToken = ref('')
  const tokenStack = ref<string[]>([])

  const canPrev = computed(() => tokenStack.value.length > 0)

  const queryParams = computed(() => ({
    page_size: pageSize,
    ...(pageToken.value ? { page_token: pageToken.value } : {})
  }))

  function extractNextToken(data: unknown): string {
    if (!data || typeof data !== 'object') return ''
    const d = data as Record<string, unknown>
    return String(d.nextPageToken ?? d.next_page_token ?? '')
  }

  function goNext(nextToken: string | undefined) {
    if (!nextToken) return
    tokenStack.value.push(pageToken.value)
    pageToken.value = nextToken
  }

  function goPrev() {
    if (tokenStack.value.length === 0) return
    pageToken.value = tokenStack.value.pop() ?? ''
  }

  function reset() {
    pageToken.value = ''
    tokenStack.value = []
  }

  return {
    pageToken,
    tokenStack,
    canPrev,
    queryParams,
    pageSize,
    extractNextToken,
    goNext,
    goPrev,
    reset
  }
}
