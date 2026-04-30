import { randomUUID } from 'node:crypto'
import type { IngressNormalizer, IngressRequest } from './ingress_normalizer.js'

const MAX_KEYS = 50
const MAX_STRING_LENGTH = 50000
const SENSITIVE_KEYS = new Set(['password', 'token', 'secret', 'api_key', 'authorization'])

function limitDepth(val: unknown, maxDepth: number, currentDepth: number = 0): unknown {
  if (currentDepth >= maxDepth) {
    return '[depth limit exceeded]'
  }
  if (typeof val === 'string') {
    return val.length > MAX_STRING_LENGTH ? val.slice(0, MAX_STRING_LENGTH) + '...[truncated]' : val
  }
  if (Array.isArray(val)) {
    return val.map((item) => limitDepth(item, maxDepth, currentDepth + 1))
  }
  if (val !== null && typeof val === 'object') {
    const result: Record<string, unknown> = {}
    for (const [k, v] of Object.entries(val as object)) {
      result[k] = limitDepth(v, maxDepth, currentDepth + 1)
    }
    return result
  }
  return val
}

function sanitizeInput(input: Record<string, unknown>): Record<string, unknown> {
  const sanitized: Record<string, unknown> = {}
  const keys = Object.keys(input)

  if (keys.length > MAX_KEYS) {
    throw new Error(`Input exceeds maximum key count of ${MAX_KEYS}`)
  }

  for (const key of keys) {
    if (SENSITIVE_KEYS.has(key.toLowerCase())) continue
    sanitized[key] = limitDepth(input[key], 3)
  }

  return sanitized
}

export class BasicIngressNormalizer implements IngressNormalizer {
  normalize(input: Record<string, unknown>): IngressRequest {
    const sourceType: IngressRequest['source_type'] = 'human'
    const sourceIdentity = 'anonymous'
    const payload = sanitizeInput(input)
    const text = typeof input.text === 'string' ? input.text : ''

    return {
      request_id: `req-${randomUUID()}`,
      trace_id: `trace-${randomUUID()}`,
      source_type: sourceType,
      source_identity: sourceIdentity,
      submitted_at: new Date().toISOString(),
      payload,
      intent_kind: 'task',
      context: {
        goal: 'handle task ingress',
        source_summary: 'human source',
        normalized_input_payload: {
          text,
          original_payload: payload,
        },
      },
    }
  }
}
