import { setTimeout as sleep } from 'node:timers/promises'

const transient = new Set(['ETIMEDOUT', 'EAI_AGAIN', 'ECONNRESET', 'UND_ERR_SOCKET', 'UND_ERR_CONNECT_TIMEOUT'])

// Retry only transient transport errors. Content validation stays outside.
export async function download(url, limitBytes, request = fetch, wait = sleep) {
  for (let attempt = 0; ; attempt++) {
    try {
      const response = await request(url, { signal: AbortSignal.timeout(60000) })
      if (!response.ok) {
        await response.body?.cancel()
        throw Object.assign(Error(`Download failed ${response.status}: ${url}`), { status: response.status })
      }
      const bytes = Buffer.from(await response.arrayBuffer())
      if (bytes.length > limitBytes) throw Error(`Resource size limit exceeded: ${url}`)
      return bytes
    } catch (error) {
      const retry = error.name === 'TimeoutError' || transient.has(error.cause?.code)
        || [408, 429, 500, 502, 503, 504].includes(error.status)
      if (!retry || attempt >= 2) throw error
      await wait(1000 * 2 ** attempt)
    }
  }
}
