import { beforeEach, describe, expect, it, vi } from 'vitest'
import { HttpRuntimeDispatchClient } from './http_dispatch_client.js'

function okResponse(jsonValue: unknown) {
  return {
    ok: true,
    json: vi.fn().mockResolvedValue(jsonValue),
    text: vi.fn().mockResolvedValue(''),
  }
}

function failResponse(status: number, statusText: string, body: string) {
  return {
    ok: false,
    status,
    statusText,
    text: vi.fn().mockResolvedValue(body),
  }
}

describe('HttpRuntimeDispatchClient', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
  })

  it('posts ingress payload to runtime ingress endpoint', async () => {
    const json = vi.fn().mockResolvedValue({ task_id: 'task-1', status: 'accepted' })
    const fetchMock = vi.fn().mockResolvedValue(okResponse({ task_id: 'task-1', status: 'accepted' }))
    vi.stubGlobal('fetch', fetchMock)

    const client = new HttpRuntimeDispatchClient('http://runtime:8080')
    const result = await client.submitIngress({ text: 'hello' })

    expect(fetchMock).toHaveBeenCalledWith('http://runtime:8080/ingress', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ text: 'hello' }),
    })
    expect(result).toEqual({ task_id: 'task-1', status: 'accepted' })
  })

  it('queries ingress result from runtime', async () => {
    const fetchMock = vi.fn().mockResolvedValue(okResponse({ task_id: 'task-1', status: 'completed' }))
    vi.stubGlobal('fetch', fetchMock)

    const client = new HttpRuntimeDispatchClient('http://runtime:8080')
    const result = await client.queryIngressResult('task-1')

    expect(fetchMock).toHaveBeenCalledWith('http://runtime:8080/ingress/task-1')
    expect(result).toEqual({ task_id: 'task-1', status: 'completed' })
  })

  it('posts supplemental input to runtime', async () => {
    const fetchMock = vi.fn().mockResolvedValue(okResponse({ task_id: 'task-1', status: 'accepted' }))
    vi.stubGlobal('fetch', fetchMock)

    const client = new HttpRuntimeDispatchClient('http://runtime:8080')
    const result = await client.submitSupplementalInput('task-1', { clarification: 'more detail' })

    expect(fetchMock).toHaveBeenCalledWith('http://runtime:8080/ingress/task-1/supplemental', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ clarification: 'more detail' }),
    })
    expect(result).toEqual({ task_id: 'task-1', status: 'accepted' })
  })

  it('posts cancel request to runtime', async () => {
    const fetchMock = vi.fn().mockResolvedValue(okResponse({ task_id: 'task-1', status: 'cancelled' }))
    vi.stubGlobal('fetch', fetchMock)

    const client = new HttpRuntimeDispatchClient('http://runtime:8080')
    const result = await client.cancelIngress('task-1')

    expect(fetchMock).toHaveBeenCalledWith('http://runtime:8080/ingress/task-1/cancel', {
      method: 'POST',
    })
    expect(result).toEqual({ task_id: 'task-1', status: 'cancelled' })
  })

  it('throws on non-2xx response', async () => {
    const fetchMock = vi.fn().mockResolvedValue(failResponse(500, 'Internal Server Error', '{"error":"oops"}'))
    vi.stubGlobal('fetch', fetchMock)

    const client = new HttpRuntimeDispatchClient('http://runtime:8080')
    await expect(client.submitIngress({ text: 'hello' })).rejects.toThrow(
      'Runtime request failed: 500 Internal Server Error - {"error":"oops"}',
    )
  })
})
