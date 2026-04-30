import { describe, expect, it } from 'vitest'
import type { IngressRequest } from './ingress_normalizer.js'

describe('IngressRequest shape', () => {
  it('accepts the minimum normalized ingress request shape', () => {
    const request: IngressRequest = {
      request_id: 'req-1',
      trace_id: 'trace-1',
      source_type: 'human',
      source_identity: 'user-1',
      submitted_at: new Date().toISOString(),
      payload: { text: 'hello' },
      intent_kind: 'task'
    }

    expect(request.request_id).toBe('req-1')
    expect(request.intent_kind).toBe('task')
  })
})
