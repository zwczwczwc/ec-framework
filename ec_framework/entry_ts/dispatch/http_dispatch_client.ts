import type { RuntimeDispatchClient } from './dispatch_client.js'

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

async function checkResponse(response: Response): Promise<void> {
  if (!response.ok) {
    const errorBody = await response.text()
    throw new Error(`Runtime request failed: ${response.status} ${response.statusText} - ${errorBody}`)
  }
}

export class HttpRuntimeDispatchClient implements RuntimeDispatchClient {
  constructor(private readonly runtimeBaseUrl: string) {}

  async submitIngress(input: Record<string, unknown>): Promise<SubmitIngressResponse> {
    const response = await fetch(`${this.runtimeBaseUrl}/ingress`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(input)
    })

    await checkResponse(response)
    return await response.json() as SubmitIngressResponse
  }

  async queryIngressResult(ingressId: string): Promise<QueryIngressResponse> {
    const response = await fetch(`${this.runtimeBaseUrl}/ingress/${ingressId}`)
    await checkResponse(response)
    return await response.json() as QueryIngressResponse
  }

  async submitSupplementalInput(ingressId: string, payload: Record<string, unknown>): Promise<SubmitIngressResponse> {
    const response = await fetch(`${this.runtimeBaseUrl}/ingress/${ingressId}/supplemental`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    })

    await checkResponse(response)
    return await response.json() as SubmitIngressResponse
  }

  async cancelIngress(ingressId: string): Promise<SubmitIngressResponse> {
    const response = await fetch(`${this.runtimeBaseUrl}/ingress/${ingressId}/cancel`, {
      method: 'POST',
    })

    await checkResponse(response)
    return await response.json() as SubmitIngressResponse
  }
}
