import { describe, expect, it } from 'vitest'
import { runCli } from './cli.js'
import type { RuntimeDispatchClient, SubmitIngressResponse, QueryIngressResponse } from './dispatch/dispatch_client.js'

describe('runCli', () => {
  it('submits ingress payload through the runtime client', async () => {
    const calls: Array<Record<string, unknown>> = []
    const output: string[] = []

    const client: RuntimeDispatchClient = {
      async submitIngress(input: Record<string, unknown>): Promise<SubmitIngressResponse> {
        calls.push({ type: 'submit', input })
        return { task_id: 'task-1', status: 'accepted' }
      },
      async queryIngressResult(): Promise<QueryIngressResponse> {
        throw new Error('unexpected query')
      },
      async submitSupplementalInput(): Promise<SubmitIngressResponse> {
        throw new Error('unexpected supplemental')
      },
      async cancelIngress(): Promise<SubmitIngressResponse> {
        throw new Error('unexpected cancel')
      },
    }

    const exitCode = await runCli(
      ['submit', '{"text":"hello"}'],
      client,
      (line) => output.push(line),
    )

    expect(exitCode).toBe(0)
    expect(calls).toEqual([{ type: 'submit', input: { text: 'hello' } }])
    expect(output).toEqual(['{"task_id":"task-1","status":"accepted"}'])
  })

  it('queries ingress result through the runtime client', async () => {
    const calls: Array<Record<string, unknown>> = []
    const output: string[] = []

    const client: RuntimeDispatchClient = {
      async submitIngress(): Promise<SubmitIngressResponse> {
        throw new Error('unexpected submit')
      },
      async queryIngressResult(ingressId: string): Promise<QueryIngressResponse> {
        calls.push({ type: 'query', ingressId })
        return { task_id: ingressId, status: 'created' }
      },
      async submitSupplementalInput(): Promise<SubmitIngressResponse> {
        throw new Error('unexpected supplemental')
      },
      async cancelIngress(): Promise<SubmitIngressResponse> {
        throw new Error('unexpected cancel')
      },
    }

    const exitCode = await runCli(
      ['query', 'task-1'],
      client,
      (line) => output.push(line),
    )

    expect(exitCode).toBe(0)
    expect(calls).toEqual([{ type: 'query', ingressId: 'task-1' }])
    expect(output).toEqual(['{"task_id":"task-1","status":"created"}'])
  })

  it('submits supplemental input through the runtime client', async () => {
    const calls: Array<Record<string, unknown>> = []
    const output: string[] = []

    const client: RuntimeDispatchClient = {
      async submitIngress(): Promise<SubmitIngressResponse> {
        throw new Error('unexpected submit')
      },
      async queryIngressResult(): Promise<QueryIngressResponse> {
        throw new Error('unexpected query')
      },
      async submitSupplementalInput(ingressId: string, payload: Record<string, unknown>): Promise<SubmitIngressResponse> {
        calls.push({ type: 'supplemental', ingressId, payload })
        return { task_id: ingressId, status: 'input-required' }
      },
      async cancelIngress(): Promise<SubmitIngressResponse> {
        throw new Error('unexpected cancel')
      },
    }

    const exitCode = await runCli(
      ['supplemental', 'task-1', '{"clarification":"more detail"}'],
      client,
      (line) => output.push(line),
    )

    expect(exitCode).toBe(0)
    expect(calls).toEqual([{ type: 'supplemental', ingressId: 'task-1', payload: { clarification: 'more detail' } }])
    expect(output).toEqual(['{"task_id":"task-1","status":"input-required"}'])
  })

  it('cancels ingress through the runtime client', async () => {
    const calls: Array<Record<string, unknown>> = []
    const output: string[] = []

    const client: RuntimeDispatchClient = {
      async submitIngress(): Promise<SubmitIngressResponse> {
        throw new Error('unexpected submit')
      },
      async queryIngressResult(): Promise<QueryIngressResponse> {
        throw new Error('unexpected query')
      },
      async submitSupplementalInput(): Promise<SubmitIngressResponse> {
        throw new Error('unexpected supplemental')
      },
      async cancelIngress(ingressId: string): Promise<SubmitIngressResponse> {
        calls.push({ type: 'cancel', ingressId })
        return { task_id: ingressId, status: 'cancelled' }
      },
    }

    const exitCode = await runCli(
      ['cancel', 'task-1'],
      client,
      (line) => output.push(line),
    )

    expect(exitCode).toBe(0)
    expect(calls).toEqual([{ type: 'cancel', ingressId: 'task-1' }])
    expect(output).toEqual(['{"task_id":"task-1","status":"cancelled"}'])
  })

  it('rejects invalid JSON for submit', async () => {
    const output: string[] = []

    const client: RuntimeDispatchClient = {
      async submitIngress(): Promise<SubmitIngressResponse> {
        throw new Error('unexpected submit')
      },
      async queryIngressResult(): Promise<QueryIngressResponse> {
        throw new Error('unexpected query')
      },
      async submitSupplementalInput(): Promise<SubmitIngressResponse> {
        throw new Error('unexpected supplemental')
      },
      async cancelIngress(): Promise<SubmitIngressResponse> {
        throw new Error('unexpected cancel')
      },
    }

    const exitCode = await runCli(['submit', 'not-json'], client, (line) => output.push(line))
    expect(exitCode).toBe(1)
    expect(output).toEqual(['Error: invalid JSON input'])
  })

  it('rejects invalid JSON for supplemental', async () => {
    const output: string[] = []

    const client: RuntimeDispatchClient = {
      async submitIngress(): Promise<SubmitIngressResponse> {
        throw new Error('unexpected submit')
      },
      async queryIngressResult(): Promise<QueryIngressResponse> {
        throw new Error('unexpected query')
      },
      async submitSupplementalInput(): Promise<SubmitIngressResponse> {
        throw new Error('unexpected supplemental')
      },
      async cancelIngress(): Promise<SubmitIngressResponse> {
        throw new Error('unexpected cancel')
      },
    }

    const exitCode = await runCli(['supplemental', 'task-1', 'not-json'], client, (line) => output.push(line))
    expect(exitCode).toBe(1)
    expect(output).toEqual(['Error: invalid JSON payload for supplemental input'])
  })
})
