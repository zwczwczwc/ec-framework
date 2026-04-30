export interface SubmitIngressResponse {
  task_id: string
  status: string
  trace_id?: string
}

export interface QueryIngressResponse {
  task_id: string
  status: string
  result?: Record<string, unknown>
  events?: Record<string, unknown>[]
}

export interface RuntimeDispatchClient {
  submitIngress(input: Record<string, unknown>): Promise<SubmitIngressResponse>
  queryIngressResult(ingressId: string): Promise<QueryIngressResponse>
  submitSupplementalInput(ingressId: string, payload: Record<string, unknown>): Promise<SubmitIngressResponse>
  cancelIngress(ingressId: string): Promise<SubmitIngressResponse>
}
