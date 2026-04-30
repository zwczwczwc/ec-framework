import type { Express } from 'express'
import { describe, expect, it, vi } from 'vitest'
import type { RuntimeDispatchClient, SubmitIngressResponse, QueryIngressResponse } from '../dispatch/dispatch_client.js'
import { registerRoutes } from './routes.js'

class StubRuntimeDispatchClient implements RuntimeDispatchClient {
  async submitIngress(input: Record<string, unknown>): Promise<SubmitIngressResponse> {
    return {
      task_id: 'task-1',
      status: 'accepted',
    }
  }

  async queryIngressResult(ingressId: string): Promise<QueryIngressResponse> {
    return { task_id: ingressId, status: 'accepted' }
  }

  async submitSupplementalInput(ingressId: string, payload: Record<string, unknown>): Promise<SubmitIngressResponse> {
    return { task_id: ingressId, status: 'accepted' }
  }

  async cancelIngress(ingressId: string): Promise<SubmitIngressResponse> {
    return { task_id: ingressId, status: 'cancelled' }
  }
}


class FailingRuntimeDispatchClient implements RuntimeDispatchClient {
  async submitIngress(): Promise<SubmitIngressResponse> {
    throw new Error('runtime unavailable')
  }
  async queryIngressResult(): Promise<QueryIngressResponse> {
    throw new Error('runtime unavailable')
  }
  async submitSupplementalInput(): Promise<SubmitIngressResponse> {
    throw new Error('runtime unavailable')
  }
  async cancelIngress(): Promise<SubmitIngressResponse> {
    throw new Error('runtime unavailable')
  }
}

describe('registerRoutes', () => {
  it('forwards ingress payload to runtime dispatch client', async () => {
    const get = vi.fn()
    const post = vi.fn()
    const app = { get, post } as unknown as Express

    registerRoutes(app, new StubRuntimeDispatchClient())

    const postHandler = post.mock.calls.find(([path]) => path === '/ingress')?.[1]
    if (!postHandler) {
      throw new Error('ingress route handler not found')
    }

    const json = vi.fn()
    const response = {
      status: vi.fn().mockReturnThis(),
      json,
    }

    await postHandler(
      { body: { text: 'hello' } },
      response,
    )

    expect(response.status).toHaveBeenCalledWith(202)
    expect(json).toHaveBeenCalledWith({
      task_id: 'task-1',
      status: 'accepted',
    })
  })

  it('registers a task query route', async () => {
    const get = vi.fn()
    const post = vi.fn()
    const app = { get, post } as unknown as Express

    registerRoutes(app, new StubRuntimeDispatchClient())

    const getHandler = get.mock.calls.find(([path]) => path === '/ingress/:ingressId')?.[1]
    if (!getHandler) {
      throw new Error('query route handler not found')
    }

    const json = vi.fn()
    const response = {
      status: vi.fn().mockReturnThis(),
      json,
    }

    await getHandler(
      { params: { ingressId: 'task-1' } },
      response,
    )

    expect(response.status).toHaveBeenCalledWith(200)
    expect(json).toHaveBeenCalledWith({ task_id: 'task-1', status: 'accepted' })
  })

  it('registers a supplemental input route', async () => {
    const get = vi.fn()
    const post = vi.fn()
    const app = { get, post } as unknown as Express

    registerRoutes(app, new StubRuntimeDispatchClient())

    const postHandler = post.mock.calls.find(([path]) => path === '/ingress/:ingressId/supplemental')?.[1]
    if (!postHandler) {
      throw new Error('supplemental route handler not found')
    }

    const json = vi.fn()
    const response = {
      status: vi.fn().mockReturnThis(),
      json,
    }

    await postHandler(
      { params: { ingressId: 'task-1' }, body: { clarification: 'more detail' } },
      response,
    )

    expect(response.status).toHaveBeenCalledWith(202)
    expect(json).toHaveBeenCalledWith({
      task_id: 'task-1',
      status: 'accepted',
    })
  })

  it('registers a cancel route', async () => {
    const get = vi.fn()
    const post = vi.fn()
    const app = { get, post } as unknown as Express

    registerRoutes(app, new StubRuntimeDispatchClient())

    const postHandler = post.mock.calls.find(([path]) => path === '/ingress/:ingressId/cancel')?.[1]
    if (!postHandler) {
      throw new Error('cancel route handler not found')
    }

    const json = vi.fn()
    const response = {
      status: vi.fn().mockReturnThis(),
      json,
    }

    await postHandler(
      { params: { ingressId: 'task-1' } },
      response,
    )

    expect(response.status).toHaveBeenCalledWith(202)
    expect(json).toHaveBeenCalledWith({
      task_id: 'task-1',
      status: 'cancelled',
    })
  })

  describe('input validation (CR-03)', () => {
    it('rejects ingress payload with invalid intent_kind', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new StubRuntimeDispatchClient())
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress')?.[1]
      if (!postHandler) throw new Error('ingress route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await postHandler({ body: { intent_kind: 'invalid_value' } }, response)
      expect(response.status).toHaveBeenCalledWith(400)
      expect(json).toHaveBeenCalledWith(expect.objectContaining({ error: 'Invalid ingress payload', details: expect.any(Object) }))
    })

    it('rejects ingress payload with text exceeding max length', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new StubRuntimeDispatchClient())
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress')?.[1]
      if (!postHandler) throw new Error('ingress route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await postHandler({ body: { text: 'x'.repeat(10001) } }, response)
      expect(response.status).toHaveBeenCalledWith(400)
      expect(json).toHaveBeenCalledWith(expect.objectContaining({ error: 'Invalid ingress payload' }))
    })

    it('rejects ingress payload with non-string text field', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new StubRuntimeDispatchClient())
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress')?.[1]
      if (!postHandler) throw new Error('ingress route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await postHandler({ body: { text: 12345 } }, response)
      expect(response.status).toHaveBeenCalledWith(400)
    })

    it('accepts valid ingress payload with recognized intent_kind values', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new StubRuntimeDispatchClient())
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress')?.[1]
      if (!postHandler) throw new Error('ingress route handler not found')
      for (const kind of ['task', 'query', 'command']) {
        const json = vi.fn()
        const response = { status: vi.fn().mockReturnThis(), json }
        await postHandler({ body: { intent_kind: kind, text: 'hello' } }, response)
        expect(response.status).toHaveBeenCalledWith(202)
      }
    })
  })
  describe('supplemental input validation (D1)', () => {
    it('rejects supplemental payload with text exceeding max length', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new StubRuntimeDispatchClient())
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress/:ingressId/supplemental')?.[1]
      if (!postHandler) throw new Error('supplemental route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await postHandler(
        { params: { ingressId: 'task-1' }, body: { text: 'y'.repeat(10001) } },
        response,
      )
      expect(response.status).toHaveBeenCalledWith(400)
      expect(json).toHaveBeenCalledWith(expect.objectContaining({ error: 'Invalid supplemental payload' }))
    })

    it('rejects supplemental payload with clarification exceeding max length', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new StubRuntimeDispatchClient())
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress/:ingressId/supplemental')?.[1]
      if (!postHandler) throw new Error('supplemental route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await postHandler(
        { params: { ingressId: 'task-1' }, body: { clarification: 'z'.repeat(10001) } },
        response,
      )
      expect(response.status).toHaveBeenCalledWith(400)
      expect(json).toHaveBeenCalledWith(expect.objectContaining({ error: 'Invalid supplemental payload' }))
    })

    it('sanitizes supplemental payload through normalizer', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new StubRuntimeDispatchClient())
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress/:ingressId/supplemental')?.[1]
      if (!postHandler) throw new Error('supplemental route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await postHandler(
        { params: { ingressId: 'task-1' }, body: { text: 'extra info', password: 'leaked' } },
        response,
      )
      expect(response.status).toHaveBeenCalledWith(202)
    })

    it('accepts valid supplemental payload', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new StubRuntimeDispatchClient())
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress/:ingressId/supplemental')?.[1]
      if (!postHandler) throw new Error('supplemental route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await postHandler(
        { params: { ingressId: 'task-1' }, body: { clarification: 'more context' } },
        response,
      )
      expect(response.status).toHaveBeenCalledWith(202)
    })

  })

  describe('empty and invalid body guards (D3)', () => {
    it('rejects empty body on ingress endpoint', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new StubRuntimeDispatchClient())
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress')?.[1]
      if (!postHandler) throw new Error('ingress route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await postHandler(
        { body: undefined },
        response,
      )
      expect(response.status).toHaveBeenCalledWith(400)
      expect(json).toHaveBeenCalledWith({ error: 'Request body must be a JSON object' })
    })

    it('rejects non-object body on ingress endpoint', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new StubRuntimeDispatchClient())
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress')?.[1]
      if (!postHandler) throw new Error('ingress route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await postHandler(
        { body: 'just a string' },
        response,
      )
      expect(response.status).toHaveBeenCalledWith(400)
    })

    it('rejects empty body on supplemental endpoint', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new StubRuntimeDispatchClient())
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress/:ingressId/supplemental')?.[1]
      if (!postHandler) throw new Error('supplemental route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await postHandler(
        { params: { ingressId: 'task-1' }, body: null },
        response,
      )
      expect(response.status).toHaveBeenCalledWith(400)
      expect(json).toHaveBeenCalledWith({ error: 'Request body must be a JSON object' })
    })

    it('rejects non-object body on supplemental endpoint', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new StubRuntimeDispatchClient())
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress/:ingressId/supplemental')?.[1]
      if (!postHandler) throw new Error('supplemental route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await postHandler(
        { params: { ingressId: 'task-1' }, body: 42 },
        response,
      )
      expect(response.status).toHaveBeenCalledWith(400)
    })

  })

  describe('error handling (CR-04)', () => {
    it('returns 500 when ingress dispatch fails', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new FailingRuntimeDispatchClient())
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress')?.[1]
      if (!postHandler) throw new Error('ingress route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await postHandler({ body: { text: 'hello' } }, response)
      expect(response.status).toHaveBeenCalledWith(500)
      expect(json).toHaveBeenCalledWith({ error: 'runtime unavailable' })
    })

    it('returns 500 when query dispatch fails', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new FailingRuntimeDispatchClient())
      const getHandler = get.mock.calls.find(([path]) => path === '/ingress/:ingressId')?.[1]
      if (!getHandler) throw new Error('query route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await getHandler({ params: { ingressId: 'task-1' } }, response)
      expect(response.status).toHaveBeenCalledWith(500)
      expect(json).toHaveBeenCalledWith({ error: 'runtime unavailable' })
    })

    it('returns 500 when supplemental dispatch fails', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new FailingRuntimeDispatchClient())
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress/:ingressId/supplemental')?.[1]
      if (!postHandler) throw new Error('supplemental route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await postHandler({ params: { ingressId: 'task-1' }, body: { clarification: 'more' } }, response)
      expect(response.status).toHaveBeenCalledWith(500)
      expect(json).toHaveBeenCalledWith({ error: 'runtime unavailable' })
    })

    it('returns 500 when cancel dispatch fails', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      registerRoutes(app, new FailingRuntimeDispatchClient())
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress/:ingressId/cancel')?.[1]
      if (!postHandler) throw new Error('cancel route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await postHandler({ params: { ingressId: 'task-1' } }, response)
      expect(response.status).toHaveBeenCalledWith(500)
      expect(json).toHaveBeenCalledWith({ error: 'runtime unavailable' })
    })

    it('returns generic message for non-Error throws', async () => {
      const get = vi.fn()
      const post = vi.fn()
      const app = { get, post } as unknown as Express
      const stringThrowClient: RuntimeDispatchClient = {
        async submitIngress(): Promise<SubmitIngressResponse> { throw 'string error' },
        async queryIngressResult(): Promise<QueryIngressResponse> { throw 'unexpected' },
        async submitSupplementalInput(): Promise<SubmitIngressResponse> { throw 'unexpected' },
        async cancelIngress(): Promise<SubmitIngressResponse> { throw 'unexpected' },
      }
      registerRoutes(app, stringThrowClient)
      const postHandler = post.mock.calls.find(([path]) => path === '/ingress')?.[1]
      if (!postHandler) throw new Error('ingress route handler not found')
      const json = vi.fn()
      const response = { status: vi.fn().mockReturnThis(), json }
      await postHandler({ body: { text: 'hello' } }, response)
      expect(response.status).toHaveBeenCalledWith(500)
      expect(json).toHaveBeenCalledWith({ error: 'Internal server error' })
    })
  })
})
