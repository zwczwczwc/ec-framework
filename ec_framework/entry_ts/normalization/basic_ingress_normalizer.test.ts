import { describe, expect, it } from 'vitest'
import { BasicIngressNormalizer } from './basic_ingress_normalizer.js'

describe('BasicIngressNormalizer', () => {
  it('generates non-hardcoded request and trace identifiers', () => {
    const normalizer = new BasicIngressNormalizer()
    const first = normalizer.normalize({ text: 'hello' })
    const second = normalizer.normalize({ text: 'hello again' })
    expect(first.request_id).not.toBe('req-1')
    expect(first.trace_id).not.toBe('trace-1')
    expect(first.request_id).not.toBe(second.request_id)
    expect(first.trace_id).not.toBe(second.trace_id)
  })

  describe('input sanitization (CR-05)', () => {
    it('strips sensitive keys from payload', () => {
      const normalizer = new BasicIngressNormalizer()
      const result = normalizer.normalize({
        text: 'hello',
        password: 'secret123',
        token: 'abc.def.ghi',
        secret: 'my-secret',
        api_key: 'sk-12345',
        authorization: 'Bearer tok',
        safe_key: 'visible',
      })
      expect(result.payload).not.toHaveProperty('password')
      expect(result.payload).not.toHaveProperty('token')
      expect(result.payload).not.toHaveProperty('secret')
      expect(result.payload).not.toHaveProperty('api_key')
      expect(result.payload).not.toHaveProperty('authorization')
      expect(result.payload).toHaveProperty('safe_key', 'visible')
    })

    it('limits nesting depth to 3 levels', () => {
      const normalizer = new BasicIngressNormalizer()
      const deep = { level1: { level2: { level3: { level4: 'too deep' } } } }
      const result = normalizer.normalize({ data: deep })
      const payload = result.payload.data as Record<string, unknown>
      const l1 = payload.level1 as Record<string, unknown>
      const l2 = l1.level2 as Record<string, unknown>
      // level3 is at depth 3 (maxDepth), so its object value is replaced
      expect(l2.level3).toBe('[depth limit exceeded]')
    })

    it('rejects input exceeding maximum key count', () => {
      const normalizer = new BasicIngressNormalizer()
      const tooManyKeys: Record<string, unknown> = {}
      for (let i = 0; i < 51; i++) { tooManyKeys['key_' + i] = 'val' }
      expect(() => normalizer.normalize(tooManyKeys)).toThrow('Input exceeds maximum key count')
    })

    it('truncates strings exceeding maximum length', () => {
      const normalizer = new BasicIngressNormalizer()
      const longText = 'a'.repeat(60000)
      const result = normalizer.normalize({ text: longText })
      const truncated = (result.payload.text as string)
      expect(truncated.length).toBeLessThan(60000)
      expect(truncated).toContain('[truncated]')
    })

    it('strips sensitive keys case-insensitively', () => {
      const normalizer = new BasicIngressNormalizer()
      const result = normalizer.normalize({
        text: 'hello',
        Password: 'secret',
        TOKEN: 'abc',
        Secret: 'val',
      })
      expect(result.payload).not.toHaveProperty('Password')
      expect(result.payload).not.toHaveProperty('TOKEN')
      expect(result.payload).not.toHaveProperty('Secret')
    })
  })
})