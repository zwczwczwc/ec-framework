import type { Express } from 'express'
import type { RuntimeDispatchClient } from '../dispatch/dispatch_client.js'
import { HttpRuntimeDispatchClient } from '../dispatch/http_dispatch_client.js'
import { BasicIngressNormalizer } from '../normalization/basic_ingress_normalizer.js'
import { z } from 'zod'
import * as fs from 'fs'
import * as path from 'path'

const ingressSchema = z.object({
  text: z.string().max(10000).optional(),
  intent_kind: z.enum(['task', 'query', 'command']).optional(),
  source_type: z.string().max(100).optional(),
}).passthrough()

const supplementalSchema = z.object({
  text: z.string().max(10000).optional(),
  clarification: z.string().max(10000).optional(),
}).passthrough()

export function registerRoutes(
  app: Express,
  client: RuntimeDispatchClient = new HttpRuntimeDispatchClient(process.env.RUNTIME_BASE_URL ?? 'http://localhost:8080'),
) {
  const normalizer = new BasicIngressNormalizer()

  app.get('/health', (_req, res) => {
    res.status(200).send('ok')
  })

  app.post('/ingress', async (req, res) => {
    try {
      if (!req.body || typeof req.body !== 'object') {
        return res.status(400).json({ error: 'Request body must be a JSON object' })
      }
      const validated = ingressSchema.safeParse(req.body)
      if (!validated.success) {
        return res.status(400).json({ error: 'Invalid ingress payload', details: validated.error.flatten() })
      }
      const normalized = normalizer.normalize(validated.data as Record<string, unknown>)
      const result = await client.submitIngress({
        goal: normalized.context?.goal,
        input_payload: normalized.context?.normalized_input_payload,
        source_summary: normalized.context?.source_summary,
        trace_id: normalized.trace_id,
        request_id: normalized.request_id,
        intent_kind: normalized.intent_kind,
        source_type: normalized.source_type,
        source_identity: normalized.source_identity,
        constraints: normalized.constraints,
      })
      res.status(202).json(result)
    } catch (error: unknown) {
      const message = error instanceof Error ? error.message : 'Internal server error'
      res.status(500).json({ error: message })
    }
  })

  app.get('/ingress/:ingressId', async (req, res) => {
    try {
      const result = await client.queryIngressResult(req.params.ingressId)
      res.status(200).json(result)
    } catch (error: unknown) {
      const message = error instanceof Error ? error.message : 'Internal server error'
      res.status(500).json({ error: message })
    }
  })

  app.post('/ingress/:ingressId/supplemental', async (req, res) => {
    try {
      if (!req.body || typeof req.body !== 'object') {
        return res.status(400).json({ error: 'Request body must be a JSON object' })
      }
      const validated = supplementalSchema.safeParse(req.body)
      if (!validated.success) {
        return res.status(400).json({ error: 'Invalid supplemental payload', details: validated.error.flatten() })
      }
      const sanitized = normalizer.normalize(validated.data as Record<string, unknown>)
      const result = await client.submitSupplementalInput(
        req.params.ingressId,
        sanitized.payload,
      )
      res.status(202).json(result)
    } catch (error: unknown) {
      const message = error instanceof Error ? error.message : 'Internal server error'
      res.status(500).json({ error: message })
    }
  })

  app.post('/ingress/:ingressId/cancel', async (req, res) => {
    try {
      const result = await client.cancelIngress(req.params.ingressId)
      res.status(202).json(result)
    } catch (error: unknown) {
      const message = error instanceof Error ? error.message : 'Internal server error'
      res.status(500).json({ error: message })
    }
  })

  // GET /dashboard — minimal control plane UI
  app.get('/dashboard', (_req, res) => {
    try {
      const dashboardPath = path.resolve(__dirname, '..', 'public', 'dashboard.html')
      let html = fs.readFileSync(dashboardPath, 'utf-8')
      const runtimeUrl = process.env.RUNTIME_BASE_URL ?? 'http://localhost:8080'
      html = html.replace('__RUNTIME_URL__', runtimeUrl)
      res.type('text/html').send(html)
    } catch {
      res.status(500).send('Dashboard template not found')
    }
  })
}
