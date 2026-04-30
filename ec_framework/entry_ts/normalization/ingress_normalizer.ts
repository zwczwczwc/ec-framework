export interface IngressRequest {
  request_id: string
  trace_id: string
  source_type: 'human' | 'agent' | 'system'
  source_identity: string
  submitted_at: string
  payload: Record<string, unknown>
  context?: Record<string, unknown>
  constraints?: Record<string, string>
  intent_kind: 'task' | 'handoff' | 'event'
  governance_context?: Record<string, unknown>
}

export interface IngressNormalizer {
  normalize(input: Record<string, unknown>): IngressRequest
}
